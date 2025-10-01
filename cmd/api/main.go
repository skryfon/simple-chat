package main

import (
	"log"

	"github.com/skryfon/collex/internal/infrastructure/database"
	"github.com/skryfon/collex/internal/infrastructure/server"
	"github.com/skryfon/collex/pkg/config"
)

func main() {
	// Load configuration
	cfg := config.LoadConfig()

	// Initialize database connection with proper clean architecture setup
	dbConfig := &database.DatabaseConfig{
		Host:            cfg.Database.Host,
		Port:            cfg.Database.Port,
		User:            cfg.Database.User,
		Password:        cfg.Database.Password,
		DBName:          cfg.Database.DBName,
		SSLMode:         cfg.Database.SSLMode,
		MaxOpenConns:    cfg.Database.MaxOpenConns,
		MaxIdleConns:    cfg.Database.MaxIdleConns,
		ConnMaxLifetime: cfg.Database.ConnMaxLifetime,
		ConnMaxIdleTime: cfg.Database.ConnMaxIdleTime,
		AutoMigrate:     cfg.Database.AutoMigrate,
		MigratePath:     cfg.Database.MigratePath,
	}

	db, err := database.NewDatabase(dbConfig)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	// Run database migrations if enabled
	if dbConfig.AutoMigrate {
		if err := db.Migrate(); err != nil {
			log.Fatalf("Failed to run database migrations: %v", err)
		}
	}

	// Initialize server with clean architecture
	srv := server.NewCleanServer(cfg, db, cfg.Server.Port)

	// Start server
	log.Printf("Starting server on port %s with clean architecture", cfg.Server.Port)
	if err := srv.Start(); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
