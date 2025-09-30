package database

import (
	"fmt"

	"clean-arch/pkg/config"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// SQLiteAdapter handles SQLite database connections
type SQLiteAdapter struct {
	db *gorm.DB
}

// NewSQLiteAdapter creates a new SQLite adapter
func NewSQLiteAdapter(cfg *config.Config) (*SQLiteAdapter, error) {
	db, err := gorm.Open(sqlite.Open(cfg.Database.Name), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to SQLite: %w", err)
	}

	return &SQLiteAdapter{db: db}, nil
}

// GetDB returns the GORM database instance
func (s *SQLiteAdapter) GetDB() *gorm.DB {
	return s.db
}

// Close closes the database connection
func (s *SQLiteAdapter) Close() error {
	sqlDB, err := s.db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}
