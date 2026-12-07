// Package server sets up the HTTP routes for the WhoKnows backend.
package server

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// NewRouter creates the Gin engine with all routes registered.
func NewRouter() *gin.Engine {
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())

	router.GET("/health", healthHandler)

	return router
}

// healthHandler reports that the server is up. Used by monitoring and deployments.
func healthHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
