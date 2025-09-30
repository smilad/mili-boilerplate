package commands

import (
	"context"

	"clean-arch/internal/server/grpc"
	"clean-arch/internal/server/http"
	"clean-arch/pkg/config"
	"clean-arch/pkg/logging"
)

// ServerCommand handles server startup
type ServerCommand struct {
	config     *config.Config
	httpServer *http.HTTPServer
	grpcServer *grpc.GRPCServer
	logger     logging.Logger
}

// NewServerCommand creates a new server command
func NewServerCommand(cfg *config.Config, httpSrv *http.HTTPServer, grpcSrv *grpc.GRPCServer, logger logging.Logger) *ServerCommand {
	return &ServerCommand{
		config:     cfg,
		httpServer: httpSrv,
		grpcServer: grpcSrv,
		logger:     logger,
	}
}

// Execute starts the servers
func (s *ServerCommand) Execute(ctx context.Context) error {
	s.logger.Info("Starting servers...")

	// Start HTTP server
	go func() {
		if err := s.httpServer.Start(); err != nil {
			s.logger.Error("HTTP server error: %v", err)
		}
	}()

	// Start gRPC server
	go func() {
		if err := s.grpcServer.Start(); err != nil {
			s.logger.Error("gRPC server error: %v", err)
		}
	}()

	s.logger.Info("Servers started successfully!")
	s.logger.Info("HTTP server running on port %s", s.config.Server.Port)
	s.logger.Info("gRPC server running on port 9090")

	// Wait for context cancellation
	<-ctx.Done()
	return nil
}

// Name returns the command name
func (s *ServerCommand) Name() string {
	return "server"
}

// Description returns the command description
func (s *ServerCommand) Description() string {
	return "Start HTTP and gRPC servers"
}
