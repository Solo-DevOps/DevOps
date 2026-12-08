package server

import (
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/Solo-DevOps/DevOps/backend/internal/users"
)

// userKey is the gin.Context key for the logged-in user.
const userKey = "user"

// loadUser is middleware that looks up the logged-in user from the session
// cookie, so handlers and templates can use it.
func (h handlers) loadUser(c *gin.Context) {
	if id, ok := h.sessions.UserID(c.Request); ok {
		user, err := h.users.ByID(c.Request.Context(), id)
		switch {
		case err == nil:
			c.Set(userKey, user)
		case errors.Is(err, users.ErrNotFound):
			// The user was deleted after logging in: drop the stale cookie.
			h.sessions.Logout(c.Writer, c.Request)
		default:
			// Treat the request as logged out rather than failing the page.
			log.Printf("load user: %v", err)
		}
	}
	c.Next()
}

// currentUser returns the logged-in user, if any.
func currentUser(c *gin.Context) (users.User, bool) {
	value, ok := c.Get(userKey)
	if !ok {
		return users.User{}, false
	}
	user, ok := value.(users.User)
	return user, ok
}

// render renders a page together with the data every page uses: the
// logged-in user (for the navigation) and any pending flash message.
func (h handlers) render(c *gin.Context, name string, data gin.H) {
	if data == nil {
		data = gin.H{}
	}
	if user, ok := currentUser(c); ok {
		data["User"] = user
	}
	if message, ok := h.sessions.PopFlash(c.Writer, c.Request); ok {
		data["Flashes"] = []string{message}
	}
	c.HTML(http.StatusOK, name, data)
}
