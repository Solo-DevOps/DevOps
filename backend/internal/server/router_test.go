package server

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestHealthEndpoint(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router, err := NewRouter()
	if err != nil {
		t.Fatalf("NewRouter returned an error: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	want := `{"status":"ok"}`
	if rec.Body.String() != want {
		t.Fatalf("expected body %s, got %s", want, rec.Body.String())
	}
}
