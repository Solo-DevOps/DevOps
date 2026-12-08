package users

import (
	"errors"
	"net/mail"
)

// maxPasswordBytes is bcrypt's limit: longer passwords are rejected rather
// than silently truncated.
const maxPasswordBytes = 72

// Registration is the data submitted when a user signs up.
type Registration struct {
	Username  string
	Email     string
	Password  string
	Password2 string
}

// Validate checks a registration in the same order as the legacy app and
// returns the first problem found.
func (r Registration) Validate() error {
	switch {
	case r.Username == "":
		return errors.New("you have to enter a username")
	case !validEmail(r.Email):
		return errors.New("you have to enter a valid email address")
	case r.Password == "":
		return errors.New("you have to enter a password")
	case len(r.Password) > maxPasswordBytes:
		return errors.New("the password must be at most 72 bytes")
	case r.Password != r.Password2:
		return errors.New("the two passwords do not match")
	}
	return nil
}

func validEmail(email string) bool {
	address, err := mail.ParseAddress(email)
	return err == nil && address.Address == email
}
