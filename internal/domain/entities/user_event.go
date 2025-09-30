package entities

import (
	"time"

	"clean-arch/internal/domain/value_objects"
)

// UserEvent represents a domain event interface for the User aggregate
type UserEvent interface {
	EventType() string
	OccurredAt() time.Time
	UserID() value_objects.UserID
}

// UserCreatedEvent is raised when a user is created
type UserCreatedEvent struct {
	userID     value_objects.UserID
	email      value_objects.Email
	name       string
	occurredAt time.Time
}

// NewUserCreatedEvent creates a new user created event
func NewUserCreatedEvent(userID value_objects.UserID, email value_objects.Email, name string) UserCreatedEvent {
	return UserCreatedEvent{
		userID:     userID,
		email:      email,
		name:       name,
		occurredAt: time.Now(),
	}
}

// EventType returns the event type
func (e UserCreatedEvent) EventType() string {
	return "user.created"
}

// OccurredAt returns when the event occurred
func (e UserCreatedEvent) OccurredAt() time.Time {
	return e.occurredAt
}

// UserID returns the user ID
func (e UserCreatedEvent) UserID() value_objects.UserID {
	return e.userID
}

// Email returns the user email
func (e UserCreatedEvent) Email() value_objects.Email {
	return e.email
}

// Name returns the user name
func (e UserCreatedEvent) Name() string {
	return e.name
}

// UserUpdatedEvent is raised when a user is updated
type UserUpdatedEvent struct {
	userID     value_objects.UserID
	email      value_objects.Email
	name       string
	occurredAt time.Time
}

// NewUserUpdatedEvent creates a new user updated event
func NewUserUpdatedEvent(userID value_objects.UserID, email value_objects.Email, name string) UserUpdatedEvent {
	return UserUpdatedEvent{
		userID:     userID,
		email:      email,
		name:       name,
		occurredAt: time.Now(),
	}
}

// EventType returns the event type
func (e UserUpdatedEvent) EventType() string {
	return "user.updated"
}

// OccurredAt returns when the event occurred
func (e UserUpdatedEvent) OccurredAt() time.Time {
	return e.occurredAt
}

// UserID returns the user ID
func (e UserUpdatedEvent) UserID() value_objects.UserID {
	return e.userID
}

// Email returns the user email
func (e UserUpdatedEvent) Email() value_objects.Email {
	return e.email
}

// Name returns the user name
func (e UserUpdatedEvent) Name() string {
	return e.name
}

// UserDeletedEvent is raised when a user is deleted
type UserDeletedEvent struct {
	userID     value_objects.UserID
	occurredAt time.Time
}

// NewUserDeletedEvent creates a new user deleted event
func NewUserDeletedEvent(userID value_objects.UserID) UserDeletedEvent {
	return UserDeletedEvent{
		userID:     userID,
		occurredAt: time.Now(),
	}
}

// EventType returns the event type
func (e UserDeletedEvent) EventType() string {
	return "user.deleted"
}

// OccurredAt returns when the event occurred
func (e UserDeletedEvent) OccurredAt() time.Time {
	return e.occurredAt
}

// UserID returns the user ID
func (e UserDeletedEvent) UserID() value_objects.UserID {
	return e.userID
}
