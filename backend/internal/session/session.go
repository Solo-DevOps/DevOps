// Package session keeps the logged-in user and one-time flash messages in
// signed cookies.
//
// Cookies are signed with HMAC-SHA256 using SECRET_KEY, so the browser can
// read them but cannot change them without the signature failing. Nothing is
// stored on the server; the trade-off is that a cookie stays valid until it
// expires, even after logout on another device.
package session

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	userCookie  = "session"
	flashCookie = "flash"

	// DefaultMaxAge is how long a login lasts.
	DefaultMaxAge = 7 * 24 * time.Hour
	flashMaxAge   = 5 * time.Minute
)

// Manager signs and verifies session cookies.
type Manager struct {
	key    []byte
	maxAge time.Duration
	// Secure forces the Secure flag on cookies. Requests over TLS always get
	// it; set this when TLS is terminated by a reverse proxy in front.
	Secure bool
	now    func() time.Time
}

// NewManager creates a Manager that signs cookies with secret.
func NewManager(secret string) (*Manager, error) {
	if secret == "" {
		return nil, errors.New("session secret must not be empty")
	}
	return &Manager{key: []byte(secret), maxAge: DefaultMaxAge, now: time.Now}, nil
}

// Login stores userID in the session cookie.
func (m *Manager) Login(w http.ResponseWriter, r *http.Request, userID int64) {
	m.set(w, r, userCookie, strconv.FormatInt(userID, 10), m.maxAge)
}

// Logout removes the session cookie.
func (m *Manager) Logout(w http.ResponseWriter, r *http.Request) {
	m.clear(w, r, userCookie)
}

// UserID returns the logged-in user's id, or false if there is no valid
// session.
func (m *Manager) UserID(r *http.Request) (int64, bool) {
	value, ok := m.get(r, userCookie)
	if !ok {
		return 0, false
	}
	id, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return 0, false
	}
	return id, true
}

// SetFlash stores a message to show on the next page the user sees.
func (m *Manager) SetFlash(w http.ResponseWriter, r *http.Request, message string) {
	m.set(w, r, flashCookie, message, flashMaxAge)
}

// PopFlash returns the pending flash message, if any, and removes it so it is
// shown only once.
func (m *Manager) PopFlash(w http.ResponseWriter, r *http.Request) (string, bool) {
	message, ok := m.get(r, flashCookie)
	if _, err := r.Cookie(flashCookie); err == nil {
		m.clear(w, r, flashCookie)
	}
	return message, ok
}

// set writes a signed cookie. The value is "<expiry>|<data>", base64 encoded,
// followed by "." and the signature.
func (m *Manager) set(w http.ResponseWriter, r *http.Request, name, data string, maxAge time.Duration) {
	expires := m.now().Add(maxAge)
	payload := strconv.FormatInt(expires.Unix(), 10) + "|" + data
	value := base64.RawURLEncoding.EncodeToString([]byte(payload)) + "." +
		base64.RawURLEncoding.EncodeToString(m.sign(name, payload))

	http.SetCookie(w, m.cookie(r, name, value, int(maxAge.Seconds()), expires))
}

// get returns the data in a cookie if the signature matches and it has not
// expired.
func (m *Manager) get(r *http.Request, name string) (string, bool) {
	c, err := r.Cookie(name)
	if err != nil {
		return "", false
	}
	encodedPayload, encodedSignature, found := strings.Cut(c.Value, ".")
	if !found {
		return "", false
	}
	payloadBytes, err := base64.RawURLEncoding.DecodeString(encodedPayload)
	if err != nil {
		return "", false
	}
	signature, err := base64.RawURLEncoding.DecodeString(encodedSignature)
	if err != nil {
		return "", false
	}
	payload := string(payloadBytes)
	// hmac.Equal compares in constant time, so the response time does not
	// reveal how much of a forged signature was correct.
	if !hmac.Equal(signature, m.sign(name, payload)) {
		return "", false
	}

	expiry, data, found := strings.Cut(payload, "|")
	if !found {
		return "", false
	}
	unix, err := strconv.ParseInt(expiry, 10, 64)
	if err != nil || !m.now().Before(time.Unix(unix, 0)) {
		return "", false
	}
	return data, true
}

func (m *Manager) clear(w http.ResponseWriter, r *http.Request, name string) {
	http.SetCookie(w, m.cookie(r, name, "", -1, time.Unix(0, 0)))
}

// sign includes the cookie name, so a flash cookie can never be reused as a
// session cookie.
func (m *Manager) sign(name, payload string) []byte {
	mac := hmac.New(sha256.New, m.key)
	mac.Write([]byte(name))
	mac.Write([]byte{0})
	mac.Write([]byte(payload))
	return mac.Sum(nil)
}

func (m *Manager) cookie(r *http.Request, name, value string, maxAge int, expires time.Time) *http.Cookie {
	// Secure cannot always be true: the server is reached over plain HTTP
	// until TLS is set up, and browsers drop Secure cookies sent over HTTP.
	//nolint:gosec // G124: Secure is true over HTTPS or when Manager.Secure is set.
	return &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     "/",
		MaxAge:   maxAge,
		Expires:  expires,
		HttpOnly: true, // not readable from JavaScript
		Secure:   m.Secure || r.TLS != nil,
		SameSite: http.SameSiteLaxMode, // not sent on cross-site POSTs (CSRF)
	}
}
