package server

import (
	"github.com/gin-gonic/gin"
)

// aboutPage renders the about page (GET /about).
// @Summary Serve About Page
// @ID serve_about_page_about_get
// @Produce html
// @Success 200 {string} string "Successful Response"
// @Router /about [get]
func (h handlers) aboutPage(c *gin.Context) {
	h.render(c, "about.html", gin.H{"Title": "About"})
}
