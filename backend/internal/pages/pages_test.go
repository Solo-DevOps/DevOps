package pages

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/Solo-DevOps/DevOps/backend/internal/database"
)

func newTestStore(t *testing.T) *Store {
	t.Helper()
	ctx := context.Background()
	db, err := database.Open(ctx, filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	_, err = db.ExecContext(ctx, `INSERT INTO pages (title, url, language, last_updated, content) VALUES
		('Go', 'https://go.dev', 'en', '2026-01-01', 'Go is a programming language'),
		('Python', 'https://python.org', 'en', NULL, 'Python is a programming language'),
		('Dansk side', 'https://example.dk', 'da', NULL, 'Et programmeringssprog'),
		('Percent', 'https://example.com/percent', 'en', NULL, '100% fun')`)
	if err != nil {
		t.Fatalf("insert test data: %v", err)
	}
	return NewStore(db)
}

func TestSearchFindsMatchingPages(t *testing.T) {
	store := newTestStore(t)

	results, err := store.Search(context.Background(), "programming", "en")
	if err != nil {
		t.Fatalf("Search returned an error: %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("got %d results, want 2", len(results))
	}
}

func TestSearchFiltersOnLanguage(t *testing.T) {
	store := newTestStore(t)

	results, err := store.Search(context.Background(), "programmeringssprog", "da")
	if err != nil {
		t.Fatalf("Search returned an error: %v", err)
	}
	if len(results) != 1 || results[0].Title != "Dansk side" {
		t.Fatalf("unexpected results: %+v", results)
	}
}

func TestSearchDefaultsToEnglish(t *testing.T) {
	store := newTestStore(t)

	results, err := store.Search(context.Background(), "Go is", "")
	if err != nil {
		t.Fatalf("Search returned an error: %v", err)
	}
	if len(results) != 1 || results[0].Language != "en" {
		t.Fatalf("unexpected results: %+v", results)
	}
	if results[0].LastUpdated == nil || *results[0].LastUpdated == "" {
		t.Error("expected last_updated to be set")
	}
}

func TestSearchEmptyQueryReturnsEmptyList(t *testing.T) {
	store := newTestStore(t)

	results, err := store.Search(context.Background(), "", "en")
	if err != nil {
		t.Fatalf("Search returned an error: %v", err)
	}
	if results == nil || len(results) != 0 {
		t.Fatalf("expected an empty, non-nil list, got %#v", results)
	}
}

func TestSearchTreatsWildcardsLiterally(t *testing.T) {
	store := newTestStore(t)

	results, err := store.Search(context.Background(), "%", "en")
	if err != nil {
		t.Fatalf("Search returned an error: %v", err)
	}
	if len(results) != 1 || results[0].Title != "Percent" {
		t.Fatalf("'%%' should only match the page containing a percent sign, got %+v", results)
	}
}

func TestSearchIsSafeFromSQLInjection(t *testing.T) {
	store := newTestStore(t)

	for _, query := range []string{"' OR '1'='1", "'; DROP TABLE pages; --"} {
		results, err := store.Search(context.Background(), query, "en")
		if err != nil {
			t.Fatalf("Search(%q) returned an error: %v", query, err)
		}
		if len(results) != 0 {
			t.Fatalf("Search(%q) returned %d results, want 0", query, len(results))
		}
	}

	// The table must still exist after the injection attempts.
	if _, err := store.Search(context.Background(), "Go", "en"); err != nil {
		t.Fatalf("pages table is gone: %v", err)
	}
}
