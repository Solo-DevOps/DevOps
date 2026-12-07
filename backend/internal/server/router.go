// Package server sets up the HTTP routes for the WhoKnows backend.
package server

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// NewRouter creates the Gin engine with all routes registered.
func NewRouter() (*gin.Engine, error) {
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())

	// Do not trust X-Forwarded-For headers from any proxy until a reverse
	// proxy (e.g. Nginx) is placed in front of the server.
	if err := router.SetTrustedProxies(nil); err != nil {
		return nil, err
	}

	router.GET("/health", healthHandler)

	return router, nil
}

// healthHandler reports that the server is up. Used by monitoring and deployments.
func healthHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
