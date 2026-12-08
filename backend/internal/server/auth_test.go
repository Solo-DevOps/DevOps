package server

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/Solo-DevOps/DevOps/backend/internal/users"
)

// fakeUsers records created users, knows a fixed set of accounts and can
// return a fixed error from every method.
type fakeUsers struct {
	err      error
	created  []string
	accounts []fakeAccount
}

type fakeAccount struct {
	user   users.User
	phrase string // the account's password
}

func (f *fakeUsers) Create(_ context.Context, username, _, _ string) error {
	if f.err != nil {
		return f.err
	}
	f.created = append(f.created, username)
	return nil
}

func (f *fakeUsers) Authenticate(_ context.Context, username, password string) (users.User, error) {
	if f.err != nil {
		return users.User{}, f.err
	}
	for _, a := range f.accounts {
		if a.user.Username == username && a.phrase == password {
			return a.user, nil
		}
	}
	return users.User{}, users.ErrInvalidCredentials
}

func (f *fakeUsers) ByID(_ context.Context, id int64) (users.User, error) {
	if f.err != nil {
		return users.User{}, f.err
	}
	for _, a := range f.accounts {
		if a.user.ID == id {
			return a.user, nil
		}
	}
	return users.User{}, users.ErrNotFound
}

func postForm(t *testing.T, deps Deps, target string, form url.Values) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, target, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	newTestRouterWithDeps(t, deps).ServeHTTP(rec, req)
	return rec
}

func validRegistration() url.Values {
	return url.Values{
		"username":  {"alice"},
		"email":     {"alice@example.com"},
		"password":  {"secret"},
		"password2": {"secret"},
	}
}

func decodeAuth(t *testing.T, rec *httptest.ResponseRecorder) AuthResponse {
	t.Helper()
	var body AuthResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid JSON %q: %v", rec.Body.String(), err)
	}
	return body
}

func TestRegisterPage(t *testing.T) {
	rec := get(newTestRouter(t, &fakeSearcher{}), "/register")

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
	body := rec.Body.String()
	for _, want := range []string{`action="/api/register"`, `name="password2"`, "<title>Sign Up - ¿Who Knows?</title>"} {
		if !strings.Contains(body, want) {
			t.Errorf("expected %q in the page", want)
		}
	}
}

func TestAPIRegisterCreatesUser(t *testing.T) {
	fake := &fakeUsers{}
	rec := postForm(t, Deps{Searcher: &fakeSearcher{}, Users: fake}, "/api/register", validRegistration())

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, rec.Code, rec.Body.String())
	}
	if body := decodeAuth(t, rec); body.StatusCode != http.StatusOK || body.Message == "" {
		t.Fatalf("unexpected body: %+v", body)
	}
	if len(fake.created) != 1 || fake.created[0] != "alice" {
		t.Fatalf("expected alice to be created, got %v", fake.created)
	}
}

func TestAPIRegisterMissingFieldsReturns422(t *testing.T) {
	form := validRegistration()
	form.Del("email")
	form.Del("password")
	rec := postForm(t, Deps{Searcher: &fakeSearcher{}, Users: &fakeUsers{}}, "/api/register", form)

	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected status %d, got %d", http.StatusUnprocessableEntity, rec.Code)
	}
	var body HTTPValidationError
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if len(body.Detail) != 2 || body.Detail[0].Loc[1] != "email" || body.Detail[1].Loc[1] != "password" {
		t.Fatalf("unexpected detail: %+v", body.Detail)
	}
}

func TestAPIRegisterInvalidInputReturns400(t *testing.T) {
	form := validRegistration()
	form.Set("password2", "different")
	fake := &fakeUsers{}
	rec := postForm(t, Deps{Searcher: &fakeSearcher{}, Users: fake}, "/api/register", form)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
	if body := decodeAuth(t, rec); body.Message != "The two passwords do not match" {
		t.Fatalf("unexpected message: %q", body.Message)
	}
	if len(fake.created) != 0 {
		t.Fatal("no user should be created when validation fails")
	}
}

func TestAPIRegisterTakenUsernameReturns409(t *testing.T) {
	deps := Deps{Searcher: &fakeSearcher{}, Users: &fakeUsers{err: users.ErrUsernameTaken}}
	rec := postForm(t, deps, "/api/register", validRegistration())

	if rec.Code != http.StatusConflict {
		t.Fatalf("expected status %d, got %d", http.StatusConflict, rec.Code)
	}
}

func TestAPIRegisterHidesInternalErrors(t *testing.T) {
	deps := Deps{Searcher: &fakeSearcher{}, Users: &fakeUsers{err: errors.New("disk full")}}
	rec := postForm(t, deps, "/api/register", validRegistration())

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected status %d, got %d", http.StatusInternalServerError, rec.Code)
	}
	if strings.Contains(rec.Body.String(), "disk full") {
		t.Fatal("internal error details must not be sent to the client")
	}
}

func TestCapitalize(t *testing.T) {
	for in, want := range map[string]string{"hello": "Hello", "": "", "ålborg": "Ålborg"} {
		if got := capitalize(in); got != want {
			t.Errorf("capitalize(%q) = %q, want %q", in, got, want)
		}
	}
}
