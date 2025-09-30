package value_objects

import (
	"errors"
	"strconv"
)

// UserID represents a user ID value object
type UserID struct {
	value uint
}

// NewUserID creates a new UserID value object
func NewUserID(id uint) (*UserID, error) {
	if id == 0 {
		return nil, errors.New("user ID cannot be zero")
	}
	return &UserID{value: id}, nil
}

// NewUserIDFromString creates a new UserID from string
func NewUserIDFromString(idStr string) (*UserID, error) {
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		return nil, errors.New("invalid user ID format")
	}
	return NewUserID(uint(id))
}

// Value returns the user ID value
func (u UserID) Value() uint {
	return u.value
}

// String returns the string representation of the user ID
func (u UserID) String() string {
	return strconv.FormatUint(uint64(u.value), 10)
}

// Equals checks if two user IDs are equal
func (u UserID) Equals(other UserID) bool {
	return u.value == other.value
}
