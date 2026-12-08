// Package pages contains the searchable pages and the queries against them.
package pages

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

// DefaultLanguage is used when a search does not specify a language.
const DefaultLanguage = "en"

// Page is a searchable web page.
type Page struct {
	Title       string  `json:"title"`
	URL         string  `json:"url"`
	Language    string  `json:"language"`
	LastUpdated *string `json:"last_updated"`
	Content     string  `json:"content"`
}

// Store queries pages in the database.
type Store struct {
	db *sql.DB
}

// NewStore creates a Store that uses db.
func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

// Search returns the pages in the given language whose content contains query.
// An empty query returns no results. The query is passed as a parameter and
// never concatenated into the SQL, so it cannot be used for SQL injection.
func (s *Store) Search(ctx context.Context, query, language string) ([]Page, error) {
	results := []Page{}
	if query == "" {
		return results, nil
	}
	if language == "" {
		language = DefaultLanguage
	}

	rows, err := s.db.QueryContext(ctx,
		`SELECT title, url, language, last_updated, content
		   FROM pages
		  WHERE language = ? AND content LIKE ? ESCAPE '\'`,
		language, "%"+escapeLike(query)+"%")
	if err != nil {
		return nil, fmt.Errorf("search pages: %w", err)
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var page Page
		var lastUpdated sql.NullString
		if err := rows.Scan(&page.Title, &page.URL, &page.Language, &lastUpdated, &page.Content); err != nil {
			return nil, fmt.Errorf("read search result: %w", err)
		}
		if lastUpdated.Valid {
			page.LastUpdated = &lastUpdated.String
		}
		results = append(results, page)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read search results: %w", err)
	}
	return results, nil
}

// escapeLike escapes the LIKE wildcards % and _ so they are matched literally.
func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}
