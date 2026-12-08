package server

import (
	_ "embed"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sort"
	"strings"
	"testing"

	"github.com/Solo-DevOps/DevOps/backend/internal/pages"
)

// The OpenAPI specification provided by the course, copied unchanged. The
// test below checks every route in it against our router, so a route that is
// removed or returns the wrong content type makes the build fail.
//
//go:embed testdata/openapi.json
var providedSpec []byte

// notYetImplemented lists routes the course says can wait (see issue #26).
var notYetImplemented = map[string]bool{
	"GET /weather":     true,
	"GET /api/weather": true,
}

type openAPISpec struct {
	Paths      map[string]map[string]operation `json:"paths"`
	Components struct {
		Schemas map[string]schema `json:"schemas"`
	} `json:"components"`
}

type operation struct {
	Parameters []struct {
		Name     string `json:"name"`
		In       string `json:"in"`
		Required bool   `json:"required"`
	} `json:"parameters"`
	RequestBody *struct {
		Content map[string]mediaType `json:"content"`
	} `json:"requestBody"`
	Responses map[string]struct {
		Content map[string]mediaType `json:"content"`
	} `json:"responses"`
}

type mediaType struct {
	Schema schema `json:"schema"`
}

type schema struct {
	Ref        string                     `json:"$ref"`
	Properties map[string]json.RawMessage `json:"properties"`
}

func loadSpec(t *testing.T) openAPISpec {
	t.Helper()
	var spec openAPISpec
	if err := json.Unmarshal(providedSpec, &spec); err != nil {
		t.Fatalf("invalid openapi.json: %v", err)
	}
	return spec
}

// resolve follows a "#/components/schemas/Name" reference.
func (s openAPISpec) resolve(t *testing.T, sc schema) schema {
	t.Helper()
	if sc.Ref == "" {
		return sc
	}
	name := strings.TrimPrefix(sc.Ref, "#/components/schemas/")
	resolved, ok := s.Components.Schemas[name]
	if !ok {
		t.Fatalf("unknown schema reference %q", sc.Ref)
	}
	return resolved
}

// exampleValue returns a valid value for a form or query field.
func exampleValue(field string) string {
	switch field {
	case "username":
		return "alice"
	case "email":
		return "alice@example.com"
	case "password", "password2":
		return "secret"
	default:
		return "test"
	}
}

// buildRequest creates a request for the operation. With complete=false the
// required parameters and form fields are left out.
func (s openAPISpec) buildRequest(t *testing.T, method, path string, op operation, complete bool) *http.Request {
	t.Helper()
	query := url.Values{}
	for _, p := range op.Parameters {
		if p.In == "query" && p.Required && complete {
			query.Set(p.Name, exampleValue(p.Name))
		}
	}
	target := path
	if len(query) > 0 {
		target += "?" + query.Encode()
	}

	if op.RequestBody == nil {
		return httptest.NewRequest(strings.ToUpper(method), target, nil)
	}
	media, ok := op.RequestBody.Content["application/x-www-form-urlencoded"]
	if !ok {
		t.Fatalf("%s %s: unsupported request body type", method, path)
	}
	form := url.Values{}
	if complete {
		for field := range s.resolve(t, media.Schema).Properties {
			form.Set(field, exampleValue(field))
		}
	}
	req := httptest.NewRequest(strings.ToUpper(method), target, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return req
}

// checkResponse verifies the content type and, for JSON, that the body has
// every property of the schema in the spec.
func (s openAPISpec) checkResponse(t *testing.T, rec *httptest.ResponseRecorder, content map[string]mediaType) {
	t.Helper()
	for contentType, media := range content {
		if got := rec.Header().Get("Content-Type"); !strings.HasPrefix(got, contentType) {
			t.Errorf("expected content type %s, got %q", contentType, got)
			continue
		}
		if contentType != "application/json" {
			continue
		}
		var body map[string]json.RawMessage
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Errorf("invalid JSON %q: %v", rec.Body.String(), err)
			continue
		}
		for property := range s.resolve(t, media.Schema).Properties {
			if _, ok := body[property]; !ok {
				t.Errorf("response is missing %q: %s", property, rec.Body.String())
			}
		}
	}
}

func contractRouter(t *testing.T) http.Handler {
	t.Helper()
	searcher := &fakeSearcher{results: []pages.Page{{Title: "Test", URL: "https://example.com", Language: "en", Content: "test"}}}
	return newTestRouterWithDeps(t, Deps{Searcher: searcher, Users: withAlice()})
}

// TestRoutesMatchProvidedOpenAPISpec sends a valid request to every operation
// in the provided spec and checks the status code and response format. Where
// the spec documents a 422, it also sends a request without the required
// fields and checks that response.
func TestRoutesMatchProvidedOpenAPISpec(t *testing.T) {
	spec := loadSpec(t)

	paths := make([]string, 0, len(spec.Paths))
	for path := range spec.Paths {
		paths = append(paths, path)
	}
	sort.Strings(paths)

	for _, path := range paths {
		for method, op := range spec.Paths[path] {
			name := strings.ToUpper(method) + " " + path
			t.Run(name, func(t *testing.T) {
				if notYetImplemented[name] {
					t.Skip("not implemented yet, see issue #26")
				}

				rec := httptest.NewRecorder()
				contractRouter(t).ServeHTTP(rec, spec.buildRequest(t, method, path, op, true))
				if rec.Code != http.StatusOK {
					t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
				}
				spec.checkResponse(t, rec, op.Responses["200"].Content)

				invalid, ok := op.Responses["422"]
				if !ok {
					return
				}
				rec = httptest.NewRecorder()
				contractRouter(t).ServeHTTP(rec, spec.buildRequest(t, method, path, op, false))
				if rec.Code != http.StatusUnprocessableEntity {
					t.Fatalf("without required fields: expected 422, got %d: %s", rec.Code, rec.Body.String())
				}
				spec.checkResponse(t, rec, invalid.Content)
			})
		}
	}
}
