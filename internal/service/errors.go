package service

import (
	"errors"
	"fmt"
)

var (
	// ErrNotFound is wrapped by every resource's own not-found error.
	ErrNotFound = errors.New("not found")
	// ErrInUse is wrapped when other data still refers to the item.
	ErrInUse = errors.New("is still in use")

	ErrUserNotFound       = fmt.Errorf("user %w", ErrNotFound)
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrEmailTaken         = errors.New("email already registered")
	ErrNameRequired       = errors.New("name must not be blank")
	ErrPasswordTooLong    = errors.New("password must not exceed 72 bytes")
)

// FieldError reports a request field that failed a business rule.
type FieldError struct {
	Field   string
	Message string
}

func (e *FieldError) Error() string { return e.Field + ": " + e.Message }
