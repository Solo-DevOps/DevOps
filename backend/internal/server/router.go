// Package server sets up the HTTP routes for the WhoKnows backend.
package server

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Solo-DevOps/DevOps/backend/internal/pages"
	"github.com/Solo-DevOps/DevOps/backend/internal/web"
)

// Searcher finds pages matching a query. Implemented by pages.Store.
type Searcher interface {
	Search(ctx context.Context, query, language string) ([]pages.Page, error)
}

// NewRouter creates the Gin engine with all routes registered.
func NewRouter(searcher Searcher) (*gin.Engine, error) {
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())

	// Do not trust X-Forwarded-For headers from any proxy until a reverse
	// proxy (e.g. Nginx) is placed in front of the server.
	if err := router.SetTrustedProxies(nil); err != nil {
		return nil, err
	}

	templates, err := web.LoadPages()
	if err != nil {
		return nil, err
	}
	router.HTMLRender = templates

	static, err := web.Static()
	if err != nil {
		return nil, err
	}
	router.StaticFS("/static", http.FS(static))

	h := handlers{searcher: searcher}

	router.GET("/health", healthHandler)
	router.GET("/", h.searchPage)
	router.GET("/about", aboutPage)

	api := router.Group("/api")
	api.GET("/search", h.apiSearch)

	return router, nil
}

// healthHandler reports that the server is up. Used by monitoring and deployments.
// @Summary   Health check
// @Tags      health
// @Produce   json
// @Success   200  {object}  map[string]string
// @Router    /health [get]
func healthHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
