package server

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// aboutPage renders the about page (GET /about).
func aboutPage(c *gin.Context) {
	c.HTML(http.StatusOK, "about.html", gin.H{"Title": "About"})
}
