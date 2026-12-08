package server

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/Solo-DevOps/DevOps/backend/internal/pages"
	"github.com/Solo-DevOps/DevOps/backend/internal/session"
)

// fakeSearcher returns fixed results and records the last call.
type fakeSearcher struct {
	results      []pages.Page
	err          error
	lastQuery    string
	lastLanguage string
}

func (f *fakeSearcher) Search(_ context.Context, query, language string) ([]pages.Page, error) {
	f.lastQuery, f.lastLanguage = query, language
	if f.err != nil {
		return nil, f.err
	}
	if query == "" {
		return []pages.Page{}, nil
	}
	return f.results, nil
}

func newTestRouter(t *testing.T, searcher Searcher) *gin.Engine {
	t.Helper()
	return newTestRouterWithDeps(t, Deps{Searcher: searcher, Users: &fakeUsers{}})
}

func newTestRouterWithDeps(t *testing.T, deps Deps) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	if deps.Sessions == nil {
		deps.Sessions = newTestSessions(t)
	}
	if deps.Weather == nil {
		deps.Weather = &fakeWeather{forecast: sampleForecast()}
	}
	router, err := NewRouter(deps)
	if err != nil {
		t.Fatalf("NewRouter returned an error: %v", err)
	}
	return router
}

func newTestSessions(t *testing.T) *session.Manager {
	t.Helper()
	sessions, err := session.NewManager("test-secret-that-is-long-enough-123")
	if err != nil {
		t.Fatal(err)
	}
	return sessions
}

func get(router *gin.Engine, target string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, target, nil))
	return rec
}

func TestHealthEndpoint(t *testing.T) {
	rec := get(newTestRouter(t, &fakeSearcher{}), "/health")

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
	if want := `{"status":"ok"}`; rec.Body.String() != want {
		t.Fatalf("expected body %s, got %s", want, rec.Body.String())
	}
}

func TestAPISearchReturnsResults(t *testing.T) {
	searcher := &fakeSearcher{results: []pages.Page{{Title: "Go", URL: "https://go.dev", Language: "en", Content: "Go"}}}
	rec := get(newTestRouter(t, searcher), "/api/search?q=go&language=da")

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
	var body SearchResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if len(body.Data) != 1 || body.Data[0].Title != "Go" {
		t.Fatalf("unexpected data: %+v", body.Data)
	}
	if searcher.lastQuery != "go" || searcher.lastLanguage != "da" {
		t.Fatalf("searcher called with q=%q language=%q", searcher.lastQuery, searcher.lastLanguage)
	}
}

func TestAPISearchDefaultsToEnglish(t *testing.T) {
	searcher := &fakeSearcher{}
	get(newTestRouter(t, searcher), "/api/search?q=go")

	if searcher.lastLanguage != "en" {
		t.Fatalf("expected default language en, got %q", searcher.lastLanguage)
	}
}

func TestAPISearchEmptyQueryReturnsEmptyData(t *testing.T) {
	rec := get(newTestRouter(t, &fakeSearcher{}), "/api/search?q=")

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
	if want := `{"data":[]}`; rec.Body.String() != want {
		t.Fatalf("expected body %s, got %s", want, rec.Body.String())
	}
}

func TestAPISearchWithoutQueryReturns422(t *testing.T) {
	rec := get(newTestRouter(t, &fakeSearcher{}), "/api/search")

	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected status %d, got %d", http.StatusUnprocessableEntity, rec.Code)
	}
	var body RequestValidationError
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if body.StatusCode != http.StatusUnprocessableEntity || body.Message == "" {
		t.Fatalf("unexpected body: %+v", body)
	}
}

func TestAPISearchHandlesErrors(t *testing.T) {
	rec := get(newTestRouter(t, &fakeSearcher{err: errors.New("database down")}), "/api/search?q=go")

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected status %d, got %d", http.StatusInternalServerError, rec.Code)
	}
	if strings.Contains(rec.Body.String(), "database down") {
		t.Fatal("internal error details must not be sent to the client")
	}
}

func TestSearchPageRendersResults(t *testing.T) {
	searcher := &fakeSearcher{results: []pages.Page{{Title: "Go <script>", URL: "https://go.dev"}}}
	rec := get(newTestRouter(t, searcher), "/?q=go")

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
		t.Fatalf("expected text/html, got %q", ct)
	}
	body := rec.Body.String()
	if !strings.Contains(body, `href="https://go.dev"`) {
		t.Error("expected the result link in the page")
	}
	if strings.Contains(body, "Go <script>") || !strings.Contains(body, "Go &lt;script&gt;") {
		t.Error("expected the title to be HTML-escaped")
	}
	if !strings.Contains(body, `value="go"`) {
		t.Error("expected the search field to keep the query")
	}
}

func TestSearchPageWithoutQuery(t *testing.T) {
	rec := get(newTestRouter(t, &fakeSearcher{}), "/")

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `id="search-input"`) {
		t.Error("expected the search form on the page")
	}
}

func TestStaticFilesAreServed(t *testing.T) {
	rec := get(newTestRouter(t, &fakeSearcher{}), "/static/style.css")

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
}

func TestAboutPage(t *testing.T) {
	rec := get(newTestRouter(t, &fakeSearcher{}), "/about")

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "Our mission") {
		t.Error("expected the about text on the page")
	}
	if !strings.Contains(body, "<title>About - ¿Who Knows?</title>") {
		t.Error("expected the page title to include About")
	}
	if !strings.Contains(body, `src="/static/monkgroup.png"`) {
		t.Error("expected the team photo on the page")
	}
}

func TestTeamPhotoIsServed(t *testing.T) {
	rec := get(newTestRouter(t, &fakeSearcher{}), "/static/monkgroup.png")

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "image/png" {
		t.Errorf("expected image/png, got %q", ct)
	}
}

// The search field gets focus on the empty front page, so users can type at
// once. With results shown it does not, so focus does not jump away from the
// results (and screen readers start at the top of the page).
func TestSearchFieldAutofocusOnlyWithoutQuery(t *testing.T) {
	router := newTestRouter(t, &fakeSearcher{})

	if body := get(router, "/").Body.String(); !strings.Contains(body, "autofocus") {
		t.Error("expected autofocus on the empty search page")
	}
	if body := get(router, "/?q=go").Body.String(); strings.Contains(body, "autofocus") {
		t.Error("expected no autofocus when results are shown")
	}
}
