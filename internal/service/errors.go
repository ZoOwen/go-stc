package service

import (
	"errors"
	"fmt"
)

var (
	// ErrNotFound is wrapped by every resource's own not-found error.
	ErrNotFound           = errors.New("not found")
	ErrUserNotFound       = fmt.Errorf("user %w", ErrNotFound)
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrEmailTaken         = errors.New("email already registered")
	ErrNameRequired       = errors.New("name must not be blank")
	ErrPasswordTooLong    = errors.New("password must not exceed 72 bytes")
)
