package grpc

import (
	"context"
	"time"

	"clean-arch/internal/domain/entities"
	"clean-arch/internal/domain/usecases"
	pb "clean-arch/proto/user"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// UserService implements the gRPC user service
type UserService struct {
	pb.UnimplementedUserServiceServer
	userUsecase usecases.UserUsecase
}

// NewUserService creates a new gRPC user service
func NewUserService(userUsecase usecases.UserUsecase) *UserService {
	return &UserService{
		userUsecase: userUsecase,
	}
}

// Register registers the service with the gRPC server
func (s *UserService) Register(grpcServer *grpc.Server) {
	pb.RegisterUserServiceServer(grpcServer, s)
}

// CreateUser creates a new user
func (s *UserService) CreateUser(ctx context.Context, req *pb.CreateUserRequest) (*pb.CreateUserResponse, error) {
	user, err := s.userUsecase.CreateUser(ctx, usecases.CreateUserRequest{
		Email: req.Email,
		Name:  req.Name,
	})
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to create user: %v", err)
	}

	return &pb.CreateUserResponse{
		User:    s.userToProto(user),
		Message: "User created successfully",
	}, nil
}

// GetUser retrieves a user by ID
func (s *UserService) GetUser(ctx context.Context, req *pb.GetUserRequest) (*pb.GetUserResponse, error) {
	user, err := s.userUsecase.GetUser(ctx, uint(req.Id))
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "user not found: %v", err)
	}

	return &pb.GetUserResponse{
		User: s.userToProto(user),
	}, nil
}

// UpdateUser updates an existing user
func (s *UserService) UpdateUser(ctx context.Context, req *pb.UpdateUserRequest) (*pb.UpdateUserResponse, error) {
	user, err := s.userUsecase.UpdateUser(ctx, uint(req.Id), usecases.UpdateUserRequest{
		Email: req.Email,
		Name:  req.Name,
	})
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to update user: %v", err)
	}

	return &pb.UpdateUserResponse{
		User:    s.userToProto(user),
		Message: "User updated successfully",
	}, nil
}

// DeleteUser deletes a user
func (s *UserService) DeleteUser(ctx context.Context, req *pb.DeleteUserRequest) (*pb.DeleteUserResponse, error) {
	err := s.userUsecase.DeleteUser(ctx, uint(req.Id))
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to delete user: %v", err)
	}

	return &pb.DeleteUserResponse{
		Message: "User deleted successfully",
	}, nil
}

// ListUsers retrieves a list of users
func (s *UserService) ListUsers(ctx context.Context, req *pb.ListUsersRequest) (*pb.ListUsersResponse, error) {
	limit := int(req.Limit)
	offset := int(req.Offset)

	if limit <= 0 {
		limit = 10
	}

	users, err := s.userUsecase.ListUsers(ctx, limit, offset)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to list users: %v", err)
	}

	protoUsers := make([]*pb.User, len(users))
	for i, user := range users {
		protoUsers[i] = s.userToProto(user)
	}

	return &pb.ListUsersResponse{
		Users: protoUsers,
		Total: int32(len(protoUsers)),
	}, nil
}

// userToProto converts domain user to protobuf user
func (s *UserService) userToProto(user *entities.User) *pb.User {
	return &pb.User{
		Id:        uint32(user.ID),
		Email:     user.Email,
		Name:      user.Name,
		CreatedAt: user.CreatedAt.Format(time.RFC3339),
		UpdatedAt: user.UpdatedAt.Format(time.RFC3339),
	}
}
