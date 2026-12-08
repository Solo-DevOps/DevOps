// Command seed fills the database with a few sample pages for local development.
// It is safe to run more than once: existing pages are left untouched.
//
//	go run ./cmd/seed
package main

import (
	"context"
	"log"

	"github.com/Solo-DevOps/DevOps/backend/internal/config"
	"github.com/Solo-DevOps/DevOps/backend/internal/database"
)

type samplePage struct {
	title, url, language, content string
}

var samplePages = []samplePage{
	{"Go (programming language)", "https://en.wikipedia.org/wiki/Go_(programming_language)", "en",
		"Go is a statically typed, compiled programming language designed at Google. It is known for its simplicity, fast compilation and built-in support for concurrency."},
	{"Python (programming language)", "https://en.wikipedia.org/wiki/Python_(programming_language)", "en",
		"Python is a high-level, general-purpose programming language. Its design philosophy emphasizes code readability."},
	{"SQLite", "https://en.wikipedia.org/wiki/SQLite", "en",
		"SQLite is a database engine written in the C programming language. It is not a standalone application but a library that software developers embed in their applications."},
	{"Docker (software)", "https://en.wikipedia.org/wiki/Docker_(software)", "en",
		"Docker is a set of platform as a service products that use OS-level virtualization to deliver software in packages called containers."},
	{"DevOps", "https://en.wikipedia.org/wiki/DevOps", "en",
		"DevOps is a methodology in the software development and IT industry that integrates software development and IT operations."},
	{"Continuous integration", "https://en.wikipedia.org/wiki/Continuous_integration", "en",
		"Continuous integration is the practice of merging developer working copies to a shared mainline several times a day, verified by automated builds and tests."},
	{"Programmeringssprog", "https://da.wikipedia.org/wiki/Programmeringssprog", "da",
		"Et programmeringssprog er et formelt sprog, der bruges til at skrive programmer, som en computer kan udføre."},
	{"Database", "https://da.wikipedia.org/wiki/Database", "da",
		"En database er en struktureret samling af data, der typisk gemmes og tilgås elektronisk fra et computersystem."},
}

func main() {
	if err := config.LoadDotEnv(".env"); err != nil {
		log.Fatalf("could not read .env: %v", err)
	}
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("invalid configuration: %v", err)
	}

	ctx := context.Background()
	db, err := database.Open(ctx, cfg.DatabasePath)
	if err != nil {
		log.Fatalf("could not open database: %v", err)
	}
	defer func() { _ = db.Close() }()

	var inserted int64
	for _, page := range samplePages {
		result, err := db.ExecContext(ctx,
			`INSERT OR IGNORE INTO pages (title, url, language, last_updated, content)
			 VALUES (?, ?, ?, CURRENT_TIMESTAMP, ?)`,
			page.title, page.url, page.language, page.content)
		if err != nil {
			log.Fatalf("could not insert sample page: %v", err)
		}
		if n, err := result.RowsAffected(); err == nil {
			inserted += n
		}
	}
	log.Printf("Inserted %d of %d sample pages", inserted, len(samplePages))
}
