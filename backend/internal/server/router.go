// Package server sets up the HTTP routes for the WhoKnows backend.
package server

import (
	"context"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Solo-DevOps/DevOps/backend/internal/pages"
	"github.com/Solo-DevOps/DevOps/backend/internal/session"
	"github.com/Solo-DevOps/DevOps/backend/internal/web"
)

// Searcher finds pages matching a query. Implemented by pages.Store.
type Searcher interface {
	Search(ctx context.Context, query, language string) ([]pages.Page, error)
}

// Deps are the services the route handlers depend on.
type Deps struct {
	Searcher Searcher
	Users    UserStore
	Sessions *session.Manager
	Weather  WeatherProvider
}

// NewRouter creates the Gin engine with all routes registered.
func NewRouter(deps Deps) (*gin.Engine, error) {
	if deps.Searcher == nil || deps.Users == nil || deps.Sessions == nil || deps.Weather == nil {
		return nil, errors.New("server: Searcher, Users, Sessions and Weather are required")
	}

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

	h := handlers{searcher: deps.Searcher, users: deps.Users, sessions: deps.Sessions, weather: deps.Weather}

	router.GET("/health", healthHandler)

	// Routes that need to know who is logged in. Static files and /health
	// are outside this group, so they do not cost a database lookup.
	app := router.Group("/", h.loadUser)
	app.GET("/", h.searchPage)
	app.GET("/about", h.aboutPage)
	app.GET("/register", h.registerPage)
	app.GET("/login", h.loginPage)
	app.GET("/weather", h.weatherPage)

	api := app.Group("/api")
	api.GET("/search", h.apiSearch)
	api.POST("/register", h.apiRegister)
	api.POST("/login", h.apiLogin)
	api.GET("/logout", h.apiLogout)
	api.GET("/weather", h.apiWeather)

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
