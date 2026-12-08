package server

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Solo-DevOps/DevOps/backend/internal/pages"
	"github.com/Solo-DevOps/DevOps/backend/internal/session"
)

// handlers holds the dependencies of the route handlers.
type handlers struct {
	searcher Searcher
	users    UserStore
	sessions *session.Manager
	weather  WeatherProvider
}

// SearchResponse is the body of GET /api/search.
type SearchResponse struct {
	Data []pages.Page `json:"data"`
}

// RequestValidationError is the response when the required query is missing.
type RequestValidationError struct {
	StatusCode int    `json:"statusCode"`
	Message    string `json:"message"`
}

// searchPage renders the search page (GET /). Results are rendered on the
// server, so searching works without JavaScript.
// @Summary Serve Root Page
// @ID serve_root_page__get
// @Produce html
// @Success 200 {string} string "Successful Response"
// @Failure 500 {string} string "Internal Server Error"
// @Router / [get]
func (h handlers) searchPage(c *gin.Context) {
	query := c.Query("q")
	language := c.DefaultQuery("language", pages.DefaultLanguage)

	results, err := h.searcher.Search(c.Request.Context(), query, language)
	if err != nil {
		log.Printf("search page: %v", err)
		c.String(http.StatusInternalServerError, "Something went wrong while searching.")
		return
	}

	h.render(c, "search.html", gin.H{
		"Query":   query,
		"Results": results,
	})
}

// apiSearch handles GET /api/search and returns the results as JSON.
// @Summary     Search
// @ID          search_api_search_get
// @Tags        search
// @Produce     json
// @Param       q        query  string  true   "Search query"
// @Param       language query  string  false  "Language code (e.g., 'en')" default(en)
// @Success     200      {object} SearchResponse          "Successful Response"
// @Failure     422      {object} RequestValidationError  "Unprocessable Entity"
// @Failure     500      {object} map[string]string       "Internal Server Error"
// @Router      /api/search [get]
func (h handlers) apiSearch(c *gin.Context) {
	query, ok := c.GetQuery("q")
	if !ok {
		c.JSON(http.StatusUnprocessableEntity, RequestValidationError{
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

	c.JSON(http.StatusOK, SearchResponse{Data: results})
}
