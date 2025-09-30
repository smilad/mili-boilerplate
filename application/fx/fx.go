package fx

import (
	"context"

	"clean-arch/application/cli"
	"clean-arch/application/commands"
	"clean-arch/internal/adapters/database"
	"clean-arch/internal/adapters/messaging"
	"clean-arch/internal/domain/repositories/impl"
	"clean-arch/internal/domain/services"
	"clean-arch/internal/domain/usecases"
	grpchandler "clean-arch/internal/handlers/grpc"
	httphandler "clean-arch/internal/handlers/http"
	"clean-arch/internal/server/grpc"
	"clean-arch/internal/server/http"
	"clean-arch/pkg/config"
	"clean-arch/pkg/logging"

	"go.uber.org/fx"
	"gorm.io/gorm"
)

// Module provides all dependencies for the application
var Module = fx.Options(
	// Configuration
	fx.Provide(config.Load),

	// Database Adapters
	fx.Provide(database.NewSQLiteAdapter),
	fx.Provide(database.NewPostgresAdapter),

	// Database Connection (using SQLite by default)
	fx.Provide(func(adapter *database.SQLiteAdapter) *gorm.DB {
		return adapter.GetDB()
	}),

	// Messaging Adapters
	fx.Provide(messaging.NewNATSAdapter),

	// Logging
	fx.Provide(logging.NewSyslogLogger),

	// Repositories
	fx.Provide(impl.NewUserRepository),

	// Domain Services
	fx.Provide(services.NewUserDomainService),

	// Use Cases
	fx.Provide(usecases.NewUserUsecase),

	// HTTP Handlers
	fx.Provide(httphandler.NewUserHandler),

	// gRPC Handlers
	fx.Provide(grpchandler.NewUserService),

	// Servers
	fx.Provide(http.NewHTTPServer),
	fx.Provide(grpc.NewGRPCServer),

	// Commands
	fx.Provide(commands.NewCommandHandler),
	fx.Provide(commands.NewMigrateCommand),
	fx.Provide(commands.NewServerCommand),

	// CLI
	fx.Provide(cli.NewCLI),

	// Invoke functions
	fx.Invoke(registerHooks),
)

// registerHooks registers lifecycle hooks
func registerHooks(lc fx.Lifecycle, httpSrv *http.HTTPServer, grpcSrv *grpc.GRPCServer) {
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			// Start HTTP server
			go func() {
				if err := httpSrv.Start(); err != nil {
					// Log error or handle it appropriately
				}
			}()

			// Start gRPC server
			go func() {
				if err := grpcSrv.Start(); err != nil {
					// Log error or handle it appropriately
				}
			}()

			return nil
		},
		OnStop: func(ctx context.Context) error {
			// Stop both servers
			httpErr := httpSrv.Stop(ctx)
			grpcErr := grpcSrv.Stop(ctx)

			if httpErr != nil {
				return httpErr
			}
			return grpcErr
		},
	})
}
