package grpc

import (
	"context"
	"fmt"
	"net"

	grpchandler "clean-arch/internal/handlers/grpc"
	"clean-arch/pkg/config"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

// GRPCServer represents the gRPC server
type GRPCServer struct {
	config     *config.Config
	grpcServer *grpc.Server
	listener   net.Listener
}

// NewGRPCServer creates a new gRPC server instance
func NewGRPCServer(cfg *config.Config, userService *grpchandler.UserService) *GRPCServer {
	// Create gRPC server
	grpcServer := grpc.NewServer()

	// Register services
	userService.Register(grpcServer)

	// Enable reflection for development
	if cfg.IsDevelopment() {
		reflection.Register(grpcServer)
	}

	return &GRPCServer{
		config:     cfg,
		grpcServer: grpcServer,
	}
}

// Start starts the gRPC server
func (s *GRPCServer) Start() error {
	// Create listener
	port := s.config.Server.Port
	if port == "8080" {
		port = "9090" // Use different port for gRPC
	}

	listener, err := net.Listen("tcp", fmt.Sprintf(":%s", port))
	if err != nil {
		return fmt.Errorf("failed to listen on port %s: %w", port, err)
	}

	s.listener = listener

	// Start server
	return s.grpcServer.Serve(listener)
}

// Stop gracefully stops the gRPC server
func (s *GRPCServer) Stop(ctx context.Context) error {
	if s.grpcServer != nil {
		// Graceful shutdown with timeout
		done := make(chan struct{})
		go func() {
			s.grpcServer.GracefulStop()
			close(done)
		}()

		select {
		case <-ctx.Done():
			// Force stop if context is cancelled
			s.grpcServer.Stop()
			return ctx.Err()
		case <-done:
			return nil
		}
	}
	return nil
}
