package server

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/Solo-DevOps/DevOps/backend/internal/users"
)

// browser sends requests to one router and keeps cookies between them, like
// a real browser does.
type browser struct {
	t       *testing.T
	router  *gin.Engine
	cookies map[string]*http.Cookie
}

func newBrowser(t *testing.T, fake *fakeUsers) *browser {
	t.Helper()
	return &browser{
		t:       t,
		router:  newTestRouterWithDeps(t, Deps{Searcher: &fakeSearcher{}, Users: fake}),
		cookies: map[string]*http.Cookie{},
	}
}

func (b *browser) do(req *http.Request) *httptest.ResponseRecorder {
	for _, c := range b.cookies {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	b.router.ServeHTTP(rec, req)
	for _, c := range responseCookies(b.t, rec) {
		if c.MaxAge < 0 {
			delete(b.cookies, c.Name)
		} else {
			b.cookies[c.Name] = c
		}
	}
	return rec
}

// responseCookies parses the Set-Cookie headers of a response. It avoids
// rec.Result(), whose body the bodyclose linter would require us to close.
func responseCookies(t *testing.T, rec *httptest.ResponseRecorder) []*http.Cookie {
	t.Helper()
	var cookies []*http.Cookie
	for _, line := range rec.Header().Values("Set-Cookie") {
		c, err := http.ParseSetCookie(line)
		if err != nil {
			t.Fatalf("invalid Set-Cookie %q: %v", line, err)
		}
		cookies = append(cookies, c)
	}
	return cookies
}

func (b *browser) get(target string) *httptest.ResponseRecorder {
	return b.do(httptest.NewRequest(http.MethodGet, target, nil))
}

func (b *browser) post(target string, form url.Values) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, target, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return b.do(req)
}

func (b *browser) login(username, password string) *httptest.ResponseRecorder {
	return b.post("/api/login", url.Values{"username": {username}, "password": {password}})
}

func withAlice() *fakeUsers {
	return &fakeUsers{accounts: []fakeAccount{{
		user:   users.User{ID: 7, Username: "alice", Email: "alice@example.com"},
		phrase: "secret",
	}}}
}

func TestLoginPage(t *testing.T) {
	rec := newBrowser(t, withAlice()).get("/login")

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
	body := rec.Body.String()
	// Elements the course requires on the login page.
	for _, want := range []string{
		`action="/api/login"`,
		`name="username"`,
		`type="password" id="password" name="password"`,
		`<button type="submit" id="login-button">`,
		"<title>Sign In - ¿Who Knows?</title>",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("expected %q in the page", want)
		}
	}
}

func TestValidLogin(t *testing.T) {
	b := newBrowser(t, withAlice())

	rec := b.login("alice", "secret")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, rec.Code, rec.Body.String())
	}
	if body := decodeAuth(t, rec); body.StatusCode != http.StatusOK || body.Message != "You were logged in" {
		t.Fatalf("unexpected body: %+v", body)
	}
	if _, ok := b.cookies["session"]; !ok {
		t.Fatal("expected a session cookie")
	}

	page := b.get("/").Body.String()
	for _, want := range []string{`id="nav-logout"`, "Log out [alice]", "You were logged in"} {
		if !strings.Contains(page, want) {
			t.Errorf("expected %q on the page after login", want)
		}
	}
	if strings.Contains(page, `id="nav-login"`) {
		t.Error("the login link must be hidden when logged in")
	}

	// The flash message is shown only once.
	if strings.Contains(b.get("/").Body.String(), "You were logged in") {
		t.Error("expected the flash message to be gone on the next page")
	}
}

func TestLoginInvalidUsername(t *testing.T) {
	b := newBrowser(t, withAlice())

	rec := b.login("bob", "secret")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, rec.Code)
	}
	if body := decodeAuth(t, rec); body.Message != "Invalid username or password" {
		t.Fatalf("unexpected message: %q", body.Message)
	}
	if _, ok := b.cookies["session"]; ok {
		t.Fatal("no session cookie may be set for a failed login")
	}
}

func TestLoginInvalidPassword(t *testing.T) {
	b := newBrowser(t, withAlice())

	rec := b.login("alice", "wrong")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, rec.Code)
	}
	// Same message as an unknown username, so it does not reveal that alice exists.
	if body := decodeAuth(t, rec); body.Message != "Invalid username or password" {
		t.Fatalf("unexpected message: %q", body.Message)
	}
	if _, ok := b.cookies["session"]; ok {
		t.Fatal("no session cookie may be set for a failed login")
	}
}

func TestLoginMissingFieldsReturns422(t *testing.T) {
	rec := newBrowser(t, withAlice()).post("/api/login", url.Values{"username": {"alice"}})

	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected status %d, got %d", http.StatusUnprocessableEntity, rec.Code)
	}
	var body HTTPValidationError
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if len(body.Detail) != 1 || body.Detail[0].Loc[1] != "password" {
		t.Fatalf("unexpected detail: %+v", body.Detail)
	}
}

func TestLoginHidesInternalErrors(t *testing.T) {
	rec := newBrowser(t, &fakeUsers{err: errors.New("database locked")}).login("alice", "secret")

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected status %d, got %d", http.StatusInternalServerError, rec.Code)
	}
	if strings.Contains(rec.Body.String(), "database locked") {
		t.Fatal("internal error details must not be sent to the client")
	}
}

func TestLogout(t *testing.T) {
	b := newBrowser(t, withAlice())
	b.login("alice", "secret")

	rec := b.get("/api/logout")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
	if body := decodeAuth(t, rec); body.StatusCode != http.StatusOK || body.Message != "You were logged out" {
		t.Fatalf("unexpected body: %+v", body)
	}
	if _, ok := b.cookies["session"]; ok {
		t.Fatal("expected the session cookie to be deleted")
	}

	page := b.get("/").Body.String()
	if !strings.Contains(page, `id="nav-login"`) || strings.Contains(page, `id="nav-logout"`) {
		t.Error("expected the logged-out navigation after logout")
	}
	if !strings.Contains(page, "You were logged out") {
		t.Error("expected the logout flash message")
	}
}

func TestLogoutWhenNotLoggedIn(t *testing.T) {
	if rec := newBrowser(t, withAlice()).get("/api/logout"); rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
}

func TestLoginAndRegisterPagesRedirectWhenLoggedIn(t *testing.T) {
	b := newBrowser(t, withAlice())
	b.login("alice", "secret")

	for _, page := range []string{"/login", "/register"} {
		rec := b.get(page)
		if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/" {
			t.Errorf("%s: expected a redirect to /, got %d %q", page, rec.Code, rec.Header().Get("Location"))
		}
	}
}

func TestSessionForDeletedUserIsDropped(t *testing.T) {
	fake := withAlice()
	b := newBrowser(t, fake)
	b.login("alice", "secret")

	fake.accounts = nil // alice is deleted while logged in

	page := b.get("/").Body.String()
	if !strings.Contains(page, `id="nav-login"`) {
		t.Error("expected to be logged out when the user no longer exists")
	}
	if _, ok := b.cookies["session"]; ok {
		t.Error("expected the stale session cookie to be deleted")
	}
}

func TestForgedSessionCookieIsIgnored(t *testing.T) {
	b := newBrowser(t, withAlice())
	forged, err := http.ParseSetCookie("session=Nw.forged")
	if err != nil {
		t.Fatal(err)
	}
	b.cookies["session"] = forged

	if page := b.get("/").Body.String(); !strings.Contains(page, `id="nav-login"`) {
		t.Error("a forged cookie must not log anyone in")
	}
}

func TestRegisterSetsFlashForLoginPage(t *testing.T) {
	b := newBrowser(t, &fakeUsers{})
	if rec := b.post("/api/register", validRegistration()); rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	if page := b.get("/login").Body.String(); !strings.Contains(page, "You were successfully registered and can login now") {
		t.Error("expected the registration flash message on the login page")
	}
}
