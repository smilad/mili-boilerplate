package value_objects

import (
	"errors"
	"regexp"
)

// Email represents an email value object
type Email struct {
	value string
}

// NewEmail creates a new Email value object
func NewEmail(email string) (*Email, error) {
	if !isValidEmail(email) {
		return nil, errors.New("invalid email format")
	}
	return &Email{value: email}, nil
}

// Value returns the email value
func (e Email) Value() string {
	return e.value
}

// String returns the string representation of the email
func (e Email) String() string {
	return e.value
}

// Equals checks if two emails are equal
func (e Email) Equals(other Email) bool {
	return e.value == other.value
}

// isValidEmail validates email format
func isValidEmail(email string) bool {
	pattern := `^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`
	regex := regexp.MustCompile(pattern)
	return regex.MatchString(email)
}
