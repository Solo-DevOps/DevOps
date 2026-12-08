package server

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Solo-DevOps/DevOps/backend/internal/pages"
)

// handlers holds the dependencies of the route handlers.
type handlers struct {
	searcher Searcher
}

// searchResponse is the body of GET /api/search (SearchResponse in the OpenAPI spec).
type searchResponse struct {
	Data []pages.Page `json:"data"`
}

// validationError is the 422 body (RequestValidationError in the OpenAPI spec).
type validationError struct {
	StatusCode int    `json:"statusCode"`
	Message    string `json:"message"`
}

// searchPage renders the search page (GET /). Results are rendered on the
// server, so searching works without JavaScript.
func (h handlers) searchPage(c *gin.Context) {
	query := c.Query("q")
	language := c.DefaultQuery("language", pages.DefaultLanguage)

	results, err := h.searcher.Search(c.Request.Context(), query, language)
	if err != nil {
		log.Printf("search page: %v", err)
		c.String(http.StatusInternalServerError, "Something went wrong while searching.")
		return
	}

	c.HTML(http.StatusOK, "search.html", gin.H{
		"Query":   query,
		"Results": results,
	})
}

// apiSearch handles GET /api/search and returns the results as JSON.
func (h handlers) apiSearch(c *gin.Context) {
	query, ok := c.GetQuery("q")
	if !ok {
		c.JSON(http.StatusUnprocessableEntity, validationError{
			StatusCode: http.StatusUnprocessableEntity,
			Message:    "query parameter 'q' is required",
		})
		return
	}
	language := c.DefaultQuery("language", pages.DefaultLanguage)

	results, err := h.searcher.Search(c.Request.Context(), query, language)
	if err != nil {
		log.Printf("api search: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"message": "search failed"})
		return
	}

	c.JSON(http.StatusOK, searchResponse{Data: results})
}
