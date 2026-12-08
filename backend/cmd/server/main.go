// Command server starts the WhoKnows backend.
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Solo-DevOps/DevOps/backend/internal/config"
	"github.com/Solo-DevOps/DevOps/backend/internal/database"
	"github.com/Solo-DevOps/DevOps/backend/internal/pages"
	"github.com/Solo-DevOps/DevOps/backend/internal/server"
	"github.com/Solo-DevOps/DevOps/backend/internal/session"
	"github.com/Solo-DevOps/DevOps/backend/internal/users"
	"github.com/Solo-DevOps/DevOps/backend/internal/weather"
)

// weatherCacheTTL is how long a forecast is reused before the weather API is
// called again. Forecasts change slowly, and it keeps the number of API calls
// fixed no matter how many users visit the weather page.
const weatherCacheTTL = 15 * time.Minute

// @title        ¿Who Knows? API
// @version      1.0
// @description  Search engine API rewritten in Go and Gin.
// @BasePath     /
func main() {
	// A .env file is optional and only meant for local development.
	if err := config.LoadDotEnv(".env"); err != nil {
		log.Fatalf("could not read .env: %v", err)
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("invalid configuration: %v", err)
	}
	if cfg.SecretKeyGenerated {
		log.Print("SECRET_KEY is not set: using a random key, sessions will not survive a restart")
	}

	gin.SetMode(cfg.GinMode)

	db, err := database.Open(context.Background(), cfg.DatabasePath)
	if err != nil {
		log.Fatalf("could not open database: %v", err)
	}
	defer func() { _ = db.Close() }()

	sessions, err := session.NewManager(cfg.SecretKey)
	if err != nil {
		log.Fatalf("could not set up sessions: %v", err)
	}

	router, err := server.NewRouter(server.Deps{
		Searcher: pages.NewStore(db),
		Users:    users.NewStore(db),
		Sessions: sessions,
		Weather: weather.NewClient(cfg.WeatherAPIURL, weather.Location{
			Name:      cfg.WeatherLocation,
			Latitude:  cfg.WeatherLatitude,
			Longitude: cfg.WeatherLongitude,
		}, weatherCacheTTL),
	})
	if err != nil {
		log.Fatalf("could not create router: %v", err)
	}

	log.Printf("Starting server on port %d", cfg.Port)
	if err := router.Run(fmt.Sprintf(":%d", cfg.Port)); err != nil {
		log.Fatalf("server stopped: %v", err)
	}
}
