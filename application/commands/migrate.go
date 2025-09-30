package commands

import (
	"context"
	"fmt"

	"clean-arch/internal/adapters/database"
	"clean-arch/internal/domain/entities"
	"clean-arch/pkg/config"
	"clean-arch/pkg/logging"
)

// MigrateCommand handles database migration
type MigrateCommand struct {
	config *config.Config
	db     *database.SQLiteAdapter
	logger logging.Logger
}

// NewMigrateCommand creates a new migrate command
func NewMigrateCommand(cfg *config.Config, db *database.SQLiteAdapter, logger logging.Logger) *MigrateCommand {
	return &MigrateCommand{
		config: cfg,
		db:     db,
		logger: logger,
	}
}

// Execute runs the migration
func (m *MigrateCommand) Execute(ctx context.Context) error {
	m.logger.Info("Running database migrations...")

	// Auto-migrate the database schema
	if err := m.db.GetDB().AutoMigrate(&entities.User{}); err != nil {
		m.logger.Error("Failed to migrate database: %v", err)
		return fmt.Errorf("failed to migrate database: %w", err)
	}

	m.logger.Info("Database migrations completed successfully!")
	return nil
}

// Name returns the command name
func (m *MigrateCommand) Name() string {
	return "migrate"
}

// Description returns the command description
func (m *MigrateCommand) Description() string {
	return "Run database migrations"
}
