package entities

import (
	"time"

	"clean-arch/internal/domain/errors"
	"clean-arch/internal/domain/value_objects"

	"gorm.io/gorm"
)

// User represents a user aggregate root in the domain layer
type User struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	Email     string         `json:"email" gorm:"uniqueIndex;not null"`
	Name      string         `json:"name" gorm:"not null"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`

	// Domain events
	events []UserEvent
}

// NewUser creates a new user aggregate
func NewUser(email value_objects.Email, name string) (*User, error) {
	if name == "" {
		return nil, errors.ErrEmptyName
	}
	if len(name) < 2 {
		return nil, errors.ErrNameTooShort
	}
	if len(name) > 100 {
		return nil, errors.ErrNameTooLong
	}

	user := &User{
		Email:  email.Value(),
		Name:   name,
		events: []UserEvent{},
	}

	// Add domain event
	userID, _ := value_objects.NewUserID(0)
	user.addEvent(NewUserCreatedEvent(*userID, email, name))

	return user, nil
}

// UpdateEmail updates the user's email
func (u *User) UpdateEmail(email value_objects.Email) error {
	if u.Email == email.Value() {
		return nil // No change needed
	}

	u.Email = email.Value()
	userID, _ := value_objects.NewUserID(u.ID)
	u.addEvent(NewUserUpdatedEvent(*userID, email, u.Name))
	return nil
}

// UpdateName updates the user's name
func (u *User) UpdateName(name string) error {
	if name == "" {
		return errors.ErrEmptyName
	}
	if len(name) < 2 {
		return errors.ErrNameTooShort
	}
	if len(name) > 100 {
		return errors.ErrNameTooLong
	}

	if u.Name == name {
		return nil // No change needed
	}

	u.Name = name
	email, _ := value_objects.NewEmail(u.Email)
	userID, _ := value_objects.NewUserID(u.ID)
	u.addEvent(NewUserUpdatedEvent(*userID, *email, name))
	return nil
}

// Delete marks the user as deleted
func (u *User) Delete() {
	userID, _ := value_objects.NewUserID(u.ID)
	u.addEvent(NewUserDeletedEvent(*userID))
}

// GetEvents returns all domain events
func (u *User) GetEvents() []UserEvent {
	return u.events
}

// ClearEvents clears all domain events
func (u *User) ClearEvents() {
	u.events = []UserEvent{}
}

// addEvent adds a domain event
func (u *User) addEvent(event UserEvent) {
	u.events = append(u.events, event)
}

// TableName returns the table name for the User entity
func (User) TableName() string {
	return "users"
}
