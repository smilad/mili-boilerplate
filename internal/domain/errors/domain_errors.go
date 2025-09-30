package errors

import "errors"

// Domain errors
var (
	ErrUserNotFound      = errors.New("user not found")
	ErrUserAlreadyExists = errors.New("user already exists")
	ErrInvalidEmail      = errors.New("invalid email format")
	ErrInvalidUserID     = errors.New("invalid user ID")
	ErrEmptyName         = errors.New("name cannot be empty")
	ErrNameTooShort      = errors.New("name too short")
	ErrNameTooLong       = errors.New("name too long")
	ErrEmailTaken        = errors.New("email already taken by another user")
)

// DomainError represents a domain-specific error
type DomainError struct {
	Code    string
	Message string
	Err     error
}

// Error implements the error interface
func (e DomainError) Error() string {
	if e.Err != nil {
		return e.Message + ": " + e.Err.Error()
	}
	return e.Message
}

// Unwrap returns the underlying error
func (e DomainError) Unwrap() error {
	return e.Err
}

// NewDomainError creates a new domain error
func NewDomainError(code, message string, err error) DomainError {
	return DomainError{
		Code:    code,
		Message: message,
		Err:     err,
	}
}
