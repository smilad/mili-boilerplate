package services

import (
	"context"

	"clean-arch/internal/domain/errors"
	"clean-arch/internal/domain/repositories"
	"clean-arch/internal/domain/value_objects"
)

// UserDomainService handles domain-specific user operations
type UserDomainService struct {
	userRepo repositories.UserRepository
}

// NewUserDomainService creates a new user domain service
func NewUserDomainService(userRepo repositories.UserRepository) *UserDomainService {
	return &UserDomainService{
		userRepo: userRepo,
	}
}

// IsEmailUnique checks if an email is unique across all users
func (s *UserDomainService) IsEmailUnique(ctx context.Context, email value_objects.Email, excludeUserID *value_objects.UserID) (bool, error) {
	existingUser, err := s.userRepo.GetByEmail(ctx, email.Value())
	if err != nil {
		// If user not found, email is unique
		return true, nil
	}

	// If we're excluding a specific user ID and it matches, email is unique for this user
	if excludeUserID != nil && existingUser.ID == excludeUserID.Value() {
		return true, nil
	}

	// Email is not unique
	return false, nil
}

// ValidateUserCreation validates user creation business rules
func (s *UserDomainService) ValidateUserCreation(ctx context.Context, email value_objects.Email, name string) error {
	// Check if email is unique
	isUnique, err := s.IsEmailUnique(ctx, email, nil)
	if err != nil {
		return err
	}
	if !isUnique {
		return errors.ErrUserAlreadyExists
	}

	// Additional business rules can be added here
	// For example: check against blacklisted domains, etc.

	return nil
}

// ValidateUserUpdate validates user update business rules
func (s *UserDomainService) ValidateUserUpdate(ctx context.Context, userID value_objects.UserID, email value_objects.Email, name string) error {
	// Check if user exists
	_, err := s.userRepo.GetByID(ctx, userID.Value())
	if err != nil {
		return errors.ErrUserNotFound
	}

	// Check if email is unique (excluding current user)
	isUnique, err := s.IsEmailUnique(ctx, email, &userID)
	if err != nil {
		return err
	}
	if !isUnique {
		return errors.ErrEmailTaken
	}

	// Additional business rules can be added here

	return nil
}
