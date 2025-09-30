package usecases

import (
	"context"

	"clean-arch/internal/domain/entities"
	"clean-arch/internal/domain/errors"
	"clean-arch/internal/domain/repositories"
	"clean-arch/internal/domain/services"
	"clean-arch/internal/domain/value_objects"
)

// UserUsecase defines the interface for user business logic
type UserUsecase interface {
	CreateUser(ctx context.Context, req CreateUserRequest) (*entities.User, error)
	GetUser(ctx context.Context, id uint) (*entities.User, error)
	GetUserByEmail(ctx context.Context, email string) (*entities.User, error)
	UpdateUser(ctx context.Context, id uint, req UpdateUserRequest) (*entities.User, error)
	DeleteUser(ctx context.Context, id uint) error
	ListUsers(ctx context.Context, limit, offset int) ([]*entities.User, error)
}

// CreateUserRequest represents the request to create a user
type CreateUserRequest struct {
	Email string `json:"email" validate:"required,email"`
	Name  string `json:"name" validate:"required,min=2,max=100"`
}

// UpdateUserRequest represents the request to update a user
type UpdateUserRequest struct {
	Email string `json:"email" validate:"omitempty,email"`
	Name  string `json:"name" validate:"omitempty,min=2,max=100"`
}

// userUsecase implements the UserUsecase interface
type userUsecase struct {
	userRepo        repositories.UserRepository
	userDomainSvc   *services.UserDomainService
	eventDispatcher EventDispatcher
}

// EventDispatcher interface for dispatching domain events
type EventDispatcher interface {
	Dispatch(ctx context.Context, events []entities.UserEvent) error
}

// NewUserUsecase creates a new user usecase
func NewUserUsecase(userRepo repositories.UserRepository, userDomainSvc *services.UserDomainService) UserUsecase {
	return &userUsecase{
		userRepo:        userRepo,
		userDomainSvc:   userDomainSvc,
		eventDispatcher: &noOpEventDispatcher{}, // Simple implementation for now
	}
}

// CreateUser creates a new user
func (u *userUsecase) CreateUser(ctx context.Context, req CreateUserRequest) (*entities.User, error) {
	// Create email value object
	email, err := value_objects.NewEmail(req.Email)
	if err != nil {
		return nil, errors.ErrInvalidEmail
	}

	// Validate business rules
	if err := u.userDomainSvc.ValidateUserCreation(ctx, *email, req.Name); err != nil {
		return nil, err
	}

	// Create user aggregate
	user, err := entities.NewUser(*email, req.Name)
	if err != nil {
		return nil, err
	}

	// Save user
	if err := u.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}

	// Dispatch domain events
	if err := u.eventDispatcher.Dispatch(ctx, user.GetEvents()); err != nil {
		// Log error but don't fail the operation
	}
	user.ClearEvents()

	return user, nil
}

// GetUser retrieves a user by ID
func (u *userUsecase) GetUser(ctx context.Context, id uint) (*entities.User, error) {
	userID, err := value_objects.NewUserID(id)
	if err != nil {
		return nil, errors.ErrInvalidUserID
	}

	user, err := u.userRepo.GetByID(ctx, userID.Value())
	if err != nil {
		return nil, errors.ErrUserNotFound
	}

	return user, nil
}

// GetUserByEmail retrieves a user by email
func (u *userUsecase) GetUserByEmail(ctx context.Context, email string) (*entities.User, error) {
	emailVO, err := value_objects.NewEmail(email)
	if err != nil {
		return nil, errors.ErrInvalidEmail
	}

	user, err := u.userRepo.GetByEmail(ctx, emailVO.Value())
	if err != nil {
		return nil, errors.ErrUserNotFound
	}

	return user, nil
}

// UpdateUser updates an existing user
func (u *userUsecase) UpdateUser(ctx context.Context, id uint, req UpdateUserRequest) (*entities.User, error) {
	userID, err := value_objects.NewUserID(id)
	if err != nil {
		return nil, errors.ErrInvalidUserID
	}

	// Get existing user
	user, err := u.userRepo.GetByID(ctx, userID.Value())
	if err != nil {
		return nil, errors.ErrUserNotFound
	}

	// Update email if provided
	if req.Email != "" {
		email, err := value_objects.NewEmail(req.Email)
		if err != nil {
			return nil, errors.ErrInvalidEmail
		}

		// Validate business rules
		if err := u.userDomainSvc.ValidateUserUpdate(ctx, *userID, *email, req.Name); err != nil {
			return nil, err
		}

		if err := user.UpdateEmail(*email); err != nil {
			return nil, err
		}
	}

	// Update name if provided
	if req.Name != "" {
		if err := user.UpdateName(req.Name); err != nil {
			return nil, err
		}
	}

	// Save user
	if err := u.userRepo.Update(ctx, user); err != nil {
		return nil, err
	}

	// Dispatch domain events
	if err := u.eventDispatcher.Dispatch(ctx, user.GetEvents()); err != nil {
		// Log error but don't fail the operation
	}
	user.ClearEvents()

	return user, nil
}

// DeleteUser deletes a user
func (u *userUsecase) DeleteUser(ctx context.Context, id uint) error {
	userID, err := value_objects.NewUserID(id)
	if err != nil {
		return errors.ErrInvalidUserID
	}

	// Get user to dispatch events
	user, err := u.userRepo.GetByID(ctx, userID.Value())
	if err != nil {
		return errors.ErrUserNotFound
	}

	// Mark as deleted (adds domain event)
	user.Delete()

	// Save user (soft delete)
	if err := u.userRepo.Update(ctx, user); err != nil {
		return err
	}

	// Dispatch domain events
	if err := u.eventDispatcher.Dispatch(ctx, user.GetEvents()); err != nil {
		// Log error but don't fail the operation
	}

	return nil
}

// ListUsers retrieves a list of users with pagination
func (u *userUsecase) ListUsers(ctx context.Context, limit, offset int) ([]*entities.User, error) {
	return u.userRepo.List(ctx, limit, offset)
}

// noOpEventDispatcher is a simple implementation that does nothing
type noOpEventDispatcher struct{}

func (d *noOpEventDispatcher) Dispatch(ctx context.Context, events []entities.UserEvent) error {
	// In a real implementation, this would dispatch events to event handlers
	// For now, we just return nil
	return nil
}
