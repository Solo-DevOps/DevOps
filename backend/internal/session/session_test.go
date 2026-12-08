package session

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func newTestManager(t *testing.T) *Manager {
	t.Helper()
	m, err := NewManager("test-secret-that-is-long-enough-123")
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// cookies parses the Set-Cookie headers on rec. It avoids rec.Result(),
// whose body the bodyclose linter would require us to close.
func cookies(rec *httptest.ResponseRecorder) []*http.Cookie {
	var out []*http.Cookie
	for _, line := range rec.Header().Values("Set-Cookie") {
		if c, err := http.ParseSetCookie(line); err == nil {
			out = append(out, c)
		}
	}
	return out
}

// roundTrip returns a request carrying the cookies set on rec.
func roundTrip(rec *httptest.ResponseRecorder) *http.Request {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	for _, c := range cookies(rec) {
		req.AddCookie(c)
	}
	return req
}

func TestNewManagerRequiresSecret(t *testing.T) {
	if _, err := NewManager(""); err == nil {
		t.Fatal("expected an error for an empty secret")
	}
}

func TestLoginAndUserID(t *testing.T) {
	m := newTestManager(t)
	rec := httptest.NewRecorder()
	m.Login(rec, httptest.NewRequest(http.MethodPost, "/", nil), 42)

	id, ok := m.UserID(roundTrip(rec))
	if !ok || id != 42 {
		t.Fatalf("expected user 42, got %d (ok=%v)", id, ok)
	}
}

func TestCookieFlags(t *testing.T) {
	m := newTestManager(t)
	rec := httptest.NewRecorder()
	m.Login(rec, httptest.NewRequest(http.MethodPost, "/", nil), 1)

	c := cookies(rec)[0]
	if !c.HttpOnly {
		t.Error("expected HttpOnly")
	}
	if c.SameSite != http.SameSiteLaxMode {
		t.Error("expected SameSite=Lax")
	}
	if c.Secure {
		t.Error("expected no Secure flag on plain HTTP")
	}
	if c.Path != "/" {
		t.Errorf("expected path /, got %q", c.Path)
	}

	m.Secure = true
	rec = httptest.NewRecorder()
	m.Login(rec, httptest.NewRequest(http.MethodPost, "/", nil), 1)
	if !cookies(rec)[0].Secure {
		t.Error("expected Secure when Manager.Secure is set")
	}
}

func TestNoCookieMeansNoUser(t *testing.T) {
	if _, ok := newTestManager(t).UserID(httptest.NewRequest(http.MethodGet, "/", nil)); ok {
		t.Fatal("expected no user without a cookie")
	}
}

func TestTamperedCookieIsRejected(t *testing.T) {
	m := newTestManager(t)
	rec := httptest.NewRecorder()
	m.Login(rec, httptest.NewRequest(http.MethodPost, "/", nil), 1)
	original := cookies(rec)[0]

	// Replace the payload with one claiming to be user 2, keeping the old signature.
	_, signature, _ := strings.Cut(original.Value, ".")
	forged := httptest.NewRecorder()
	m.Login(forged, httptest.NewRequest(http.MethodPost, "/", nil), 2)
	payload, _, _ := strings.Cut(cookies(forged)[0].Value, ".")

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.AddCookie(&http.Cookie{Name: userCookie, Value: payload + "." + signature})
	if _, ok := m.UserID(req); ok {
		t.Fatal("expected a cookie with a mismatched signature to be rejected")
	}

	for _, value := range []string{"", "garbage", "a.b", "!!!.???"} {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.AddCookie(&http.Cookie{Name: userCookie, Value: value})
		if _, ok := m.UserID(req); ok {
			t.Errorf("expected %q to be rejected", value)
		}
	}
}

func TestCookieFromAnotherSecretIsRejected(t *testing.T) {
	other, _ := NewManager("a-completely-different-secret-456")
	rec := httptest.NewRecorder()
	other.Login(rec, httptest.NewRequest(http.MethodPost, "/", nil), 1)

	if _, ok := newTestManager(t).UserID(roundTrip(rec)); ok {
		t.Fatal("expected a cookie signed with another secret to be rejected")
	}
}

func TestExpiredCookieIsRejected(t *testing.T) {
	m := newTestManager(t)
	rec := httptest.NewRecorder()
	m.Login(rec, httptest.NewRequest(http.MethodPost, "/", nil), 1)

	m.now = func() time.Time { return time.Now().Add(DefaultMaxAge + time.Minute) }
	if _, ok := m.UserID(roundTrip(rec)); ok {
		t.Fatal("expected an expired session to be rejected")
	}
}

func TestFlashCookieCannotBeUsedAsSession(t *testing.T) {
	m := newTestManager(t)
	rec := httptest.NewRecorder()
	m.SetFlash(rec, httptest.NewRequest(http.MethodPost, "/", nil), "1")

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.AddCookie(&http.Cookie{Name: userCookie, Value: cookies(rec)[0].Value})
	if _, ok := m.UserID(req); ok {
		t.Fatal("expected a flash cookie to be rejected as a session")
	}
}

func TestLogoutClearsCookie(t *testing.T) {
	m := newTestManager(t)
	rec := httptest.NewRecorder()
	m.Logout(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	c := cookies(rec)[0]
	if c.Name != userCookie || c.MaxAge >= 0 || c.Value != "" {
		t.Fatalf("expected the session cookie to be deleted, got %+v", c)
	}
}

func TestFlashIsShownOnce(t *testing.T) {
	m := newTestManager(t)
	rec := httptest.NewRecorder()
	m.SetFlash(rec, httptest.NewRequest(http.MethodPost, "/", nil), "You were logged in")

	popRec := httptest.NewRecorder()
	message, ok := m.PopFlash(popRec, roundTrip(rec))
	if !ok || message != "You were logged in" {
		t.Fatalf("expected the flash message, got %q (ok=%v)", message, ok)
	}
	if c := cookies(popRec); len(c) != 1 || c[0].MaxAge >= 0 {
		t.Fatalf("expected the flash cookie to be deleted after reading, got %+v", c)
	}
}

func TestPopFlashWithoutCookieSetsNothing(t *testing.T) {
	rec := httptest.NewRecorder()
	if _, ok := newTestManager(t).PopFlash(rec, httptest.NewRequest(http.MethodGet, "/", nil)); ok {
		t.Fatal("expected no flash")
	}
	if len(cookies(rec)) != 0 {
		t.Fatal("expected no cookie to be written")
	}
}
