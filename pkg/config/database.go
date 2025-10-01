package config

import (
	"log"

	"github.com/skryfon/collex/internal/infrastructure/database"
)

// NewDatabaseConnection creates a new database connection with enhanced features
func NewDatabaseConnection(config *Config) *database.Database {
	// Convert config to database config
	dbConfig := &database.DatabaseConfig{
		Host:     config.Database.Host,
		Port:     config.Database.Port,
		User:     config.Database.User,
		Password: config.Database.Password,
		DBName:   config.Database.DBName,
		SSLMode:  config.Database.SSLMode,

		// Connection pool settings
		MaxOpenConns:    config.Database.MaxOpenConns,
		MaxIdleConns:    config.Database.MaxIdleConns,
		ConnMaxLifetime: config.Database.ConnMaxLifetime,
		ConnMaxIdleTime: config.Database.ConnMaxIdleTime,

		// Migration settings
		AutoMigrate: config.Database.AutoMigrate,
		MigratePath: config.Database.MigratePath,
	}

	db, err := database.NewDatabase(dbConfig)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Run migrations if auto-migrate is enabled
	if config.Database.AutoMigrate {
		if err := db.Migrate(); err != nil {
			log.Fatalf("Failed to migrate database: %v", err)
		}

		// Create additional indexes
		if err := db.CreateIndexes(); err != nil {
			log.Printf("Warning: Failed to create indexes: %v", err)
		}

		// Seed initial data
		if err := db.SeedData(); err != nil {
			log.Printf("Warning: Failed to seed data: %v", err)
		}
	}

	return db
}
