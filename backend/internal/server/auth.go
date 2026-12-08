package server

import (
	"context"
	"errors"
	"log"
	"net/http"
	"unicode"
	"unicode/utf8"

	"github.com/gin-gonic/gin"

	"github.com/Solo-DevOps/DevOps/backend/internal/users"
)

// UserStore registers, authenticates and looks up users. Implemented by
// users.Store.
type UserStore interface {
	Create(ctx context.Context, username, email, password string) error
	Authenticate(ctx context.Context, username, password string) (users.User, error)
	ByID(ctx context.Context, id int64) (users.User, error)
}

// AuthResponse is the body of the auth endpoints (AuthResponse in the OpenAPI spec).
type AuthResponse struct {
	StatusCode int    `json:"statusCode"`
	Message    string `json:"message"`
}

// ValidationError is one entry in HTTPValidationError (ValidationError in the OpenAPI spec).
type ValidationError struct {
	Loc  []string `json:"loc"`
	Msg  string   `json:"msg"`
	Type string   `json:"type"`
}

// HTTPValidationError is the 422 body when required form fields are missing
// (HTTPValidationError in the OpenAPI spec).
type HTTPValidationError struct {
	Detail []ValidationError `json:"detail"`
}

// registerPage renders the sign up page (GET /register).
// @Summary Serve Register Page
// @ID serve_register_page_register_get
// @Produce html
// @Success 200 {string} string "Successful Response"
// @Router /register [get]
func (h handlers) registerPage(c *gin.Context) {
	if _, loggedIn := currentUser(c); loggedIn {
		c.Redirect(http.StatusSeeOther, "/")
		return
	}
	h.render(c, "register.html", gin.H{"Title": "Sign Up"})
}

// loginPage renders the login page (GET /login).
// @Summary Serve Login Page
// @ID serve_login_page_login_get
// @Produce html
// @Success 200 {string} string "Successful Response"
// @Success 303 {string} string "Redirect to root page when already logged in"
// @Router /login [get]
func (h handlers) loginPage(c *gin.Context) {
	if _, loggedIn := currentUser(c); loggedIn {
		c.Redirect(http.StatusSeeOther, "/")
		return
	}
	h.render(c, "login.html", gin.H{"Title": "Sign In"})
}

// apiRegister handles POST /api/register.
//
//   - 200: the user was created
//   - 422: a required field is missing (HTTPValidationError)
//   - 400: a field is invalid, e.g. the passwords do not match
//   - 409: the username or email is already in use
//
// @Summary Register
// @ID register_api_register_post
// @Tags auth
// @Accept x-www-form-urlencoded
// @Produce json
// @Param username  formData string true  "Username"
// @Param email     formData string true  "Email"
// @Param password  formData string true  "Password"
// @Param password2 formData string false "Confirm password"
// @Success 200 {object} AuthResponse        "Successful Response"
// @Failure 400 {object} AuthResponse        "Invalid registration data"
// @Failure 409 {object} AuthResponse        "Username or email already exists"
// @Failure 422 {object} HTTPValidationError  "Missing required form fields"
// @Failure 500 {object} AuthResponse        "Internal Server Error"
// @Router /api/register [post]
func (h handlers) apiRegister(c *gin.Context) {
	if missing := missingFormFields(c, "username", "email", "password"); len(missing) > 0 {
		c.JSON(http.StatusUnprocessableEntity, HTTPValidationError{Detail: missing})
		return
	}

	registration := users.Registration{
		Username:  c.PostForm("username"),
		Email:     c.PostForm("email"),
		Password:  c.PostForm("password"),
		Password2: c.PostForm("password2"),
	}
	if err := registration.Validate(); err != nil {
		respondAuth(c, http.StatusBadRequest, err.Error())
		return
	}

	err := h.users.Create(c.Request.Context(), registration.Username, registration.Email, registration.Password)
	switch {
	case errors.Is(err, users.ErrUsernameTaken), errors.Is(err, users.ErrEmailTaken):
		respondAuth(c, http.StatusConflict, err.Error())
	case err != nil:
		log.Printf("register: %v", err)
		respondAuth(c, http.StatusInternalServerError, "something went wrong, please try again")
	default:
		message := "you were successfully registered and can login now"
		h.sessions.SetFlash(c.Writer, c.Request, capitalize(message))
		respondAuth(c, http.StatusOK, message)
	}
}

// apiLogin handles POST /api/login.
//
//   - 200: the user is logged in and gets a session cookie
//   - 422: a required field is missing (HTTPValidationError)
//   - 401: the username or password is wrong
//
// @Summary Login
// @ID login_api_login_post
// @Tags auth
// @Accept x-www-form-urlencoded
// @Produce json
// @Param username formData string true "Username"
// @Param password formData string true "Password"
// @Success 200 {object} AuthResponse       "Successful Response"
// @Failure 401 {object} AuthResponse       "Invalid username or password"
// @Failure 422 {object} HTTPValidationError "Missing required form fields"
// @Failure 500 {object} AuthResponse       "Internal Server Error"
// @Router /api/login [post]
func (h handlers) apiLogin(c *gin.Context) {
	if missing := missingFormFields(c, "username", "password"); len(missing) > 0 {
		c.JSON(http.StatusUnprocessableEntity, HTTPValidationError{Detail: missing})
		return
	}

	user, err := h.users.Authenticate(c.Request.Context(), c.PostForm("username"), c.PostForm("password"))
	switch {
	case errors.Is(err, users.ErrInvalidCredentials):
		respondAuth(c, http.StatusUnauthorized, err.Error())
	case err != nil:
		log.Printf("login: %v", err)
		respondAuth(c, http.StatusInternalServerError, "something went wrong, please try again")
	default:
		h.sessions.Login(c.Writer, c.Request, user.ID)
		h.sessions.SetFlash(c.Writer, c.Request, "You were logged in")
		respondAuth(c, http.StatusOK, "you were logged in")
	}
}

// apiLogout handles GET /api/logout. It always succeeds, also when nobody
// was logged in.
// @Summary Logout
// @ID logout_api_logout_get
// @Tags auth
// @Produce json
// @Success 200 {object} AuthResponse "Successful Response"
// @Router /api/logout [get]
func (h handlers) apiLogout(c *gin.Context) {
	h.sessions.Logout(c.Writer, c.Request)
	h.sessions.SetFlash(c.Writer, c.Request, "You were logged out")
	respondAuth(c, http.StatusOK, "you were logged out")
}

// missingFormFields returns an error entry for every required field that is
// absent from the submitted form.
func missingFormFields(c *gin.Context, fields ...string) []ValidationError {
	var missing []ValidationError
	for _, field := range fields {
		if _, ok := c.GetPostForm(field); !ok {
			missing = append(missing, ValidationError{Loc: []string{"body", field}, Msg: "Field required", Type: "missing"})
		}
	}
	return missing
}

func respondAuth(c *gin.Context, status int, message string) {
	c.JSON(status, AuthResponse{StatusCode: status, Message: capitalize(message)})
}

// capitalize upper-cases the first letter. Go error strings are lowercase by
// convention, but messages shown to users should start with a capital letter.
func capitalize(s string) string {
	r, size := utf8.DecodeRuneInString(s)
	if r == utf8.RuneError {
		return s
	}
	return string(unicode.ToUpper(r)) + s[size:]
}
