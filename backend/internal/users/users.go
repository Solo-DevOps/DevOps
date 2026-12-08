// Package users handles user accounts and password hashing.
package users

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"sync"

	"golang.org/x/crypto/bcrypt"
)

// Errors returned by Create when the username or email is already in use.
var (
	ErrUsernameTaken = errors.New("the username is already taken")
	ErrEmailTaken    = errors.New("the email address is already registered")
)

// Errors returned when logging in or looking up a user.
var (
	// ErrInvalidCredentials is returned for both an unknown username and a
	// wrong password, so the response does not reveal which usernames exist.
	ErrInvalidCredentials = errors.New("invalid username or password")
	ErrNotFound           = errors.New("user not found")
)

// User is a registered user. The password hash is never part of it.
type User struct {
	ID       int64
	Username string
	Email    string
}

// Store creates and looks up users in the database.
type Store struct {
	db   *sql.DB
	cost int

	dummyOnce sync.Once
	dummyHash []byte
}

// NewStore creates a Store that uses db and bcrypt's default cost.
func NewStore(db *sql.DB) *Store {
	return &Store{db: db, cost: bcrypt.DefaultCost}
}

// Create registers a new user. The password is hashed with bcrypt, which
// salts every hash and is deliberately slow to make brute force expensive.
func (s *Store) Create(ctx context.Context, username, email, password string) error {
	if taken, err := s.exists(ctx, "username", username); err != nil {
		return err
	} else if taken {
		return ErrUsernameTaken
	}
	if taken, err := s.exists(ctx, "email", email); err != nil {
		return err
	} else if taken {
		return ErrEmailTaken
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), s.cost)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}

	_, err = s.db.ExecContext(ctx,
		"INSERT INTO users (username, email, password) VALUES (?, ?, ?)",
		username, email, string(hash))
	if err != nil {
		// Two requests can pass the checks above at the same time; the UNIQUE
		// constraints in the database are the final guarantee.
		switch {
		case strings.Contains(err.Error(), "users.username"):
			return ErrUsernameTaken
		case strings.Contains(err.Error(), "users.email"):
			return ErrEmailTaken
		}
		return fmt.Errorf("insert user: %w", err)
	}
	return nil
}

// exists reports whether a user with the given value in column exists.
// column is always a constant from this package, never user input.
func (s *Store) exists(ctx context.Context, column, value string) (bool, error) {
	var query string
	switch column {
	case "username":
		query = "SELECT EXISTS(SELECT 1 FROM users WHERE username = ?)"
	case "email":
		query = "SELECT EXISTS(SELECT 1 FROM users WHERE email = ?)"
	default:
		return false, fmt.Errorf("unknown column %q", column)
	}

	var exists bool
	if err := s.db.QueryRowContext(ctx, query, value).Scan(&exists); err != nil {
		return false, fmt.Errorf("check %s: %w", column, err)
	}
	return exists, nil
}

// Authenticate returns the user if the username exists and the password
// matches its bcrypt hash.
func (s *Store) Authenticate(ctx context.Context, username, password string) (User, error) {
	var user User
	var hash string
	err := s.db.QueryRowContext(ctx,
		"SELECT id, username, email, password FROM users WHERE username = ?", username,
	).Scan(&user.ID, &user.Username, &user.Email, &hash)
	if errors.Is(err, sql.ErrNoRows) {
		// Hash anyway, so an unknown username takes as long as a wrong
		// password and response times do not reveal which usernames exist.
		_ = bcrypt.CompareHashAndPassword(s.dummy(), []byte(password))
		return User{}, ErrInvalidCredentials
	}
	if err != nil {
		return User{}, fmt.Errorf("find user: %w", err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)); err != nil {
		return User{}, ErrInvalidCredentials
	}
	return user, nil
}

// ByID returns the user with the given id, or ErrNotFound.
func (s *Store) ByID(ctx context.Context, id int64) (User, error) {
	var user User
	err := s.db.QueryRowContext(ctx,
		"SELECT id, username, email FROM users WHERE id = ?", id,
	).Scan(&user.ID, &user.Username, &user.Email)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrNotFound
	}
	if err != nil {
		return User{}, fmt.Errorf("find user: %w", err)
	}
	return user, nil
}

// dummy returns a bcrypt hash with the store's cost, created on first use.
func (s *Store) dummy() []byte {
	s.dummyOnce.Do(func() {
		s.dummyHash, _ = bcrypt.GenerateFromPassword([]byte("dummy password"), s.cost)
	})
	return s.dummyHash
}
