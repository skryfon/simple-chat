package database

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/skryfon/collex/internal/domain/entity"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// DatabaseConfig represents database configuration
type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
	SSLMode  string

	// Connection pool settings
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
	ConnMaxIdleTime time.Duration

	// Migration settings
	AutoMigrate bool
	MigratePath string
}

// Database represents the database connection and configuration
type Database struct {
	DB     *gorm.DB
	config *DatabaseConfig
}

// NewDatabase creates a new database connection with connection pooling
func NewDatabase(cfg *DatabaseConfig) (*Database, error) {
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.DBName, cfg.SSLMode)

	// Configure GORM with performance optimizations
	gormConfig := &gorm.Config{
		// Connection pool settings
		DisableForeignKeyConstraintWhenMigrating: true,
		PrepareStmt:                              true, // Enable prepared statements
		Logger:                                   logger.Default.LogMode(logger.Info),
		NowFunc: func() time.Time {
			return time.Now().UTC()
		},
	}

	// Set log level based on environment
	if cfg.Host == "localhost" {
		gormConfig.Logger = logger.Default.LogMode(logger.Warn)
	}

	db, err := gorm.Open(postgres.Open(dsn), gormConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// Configure connection pool
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get underlying sql.DB: %w", err)
	}

	// Set connection pool settings
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	sqlDB.SetConnMaxLifetime(cfg.ConnMaxLifetime)
	sqlDB.SetConnMaxIdleTime(cfg.ConnMaxIdleTime)

	// Test the connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := sqlDB.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	log.Printf("Database connected successfully. Pool: %d/%d connections", cfg.MaxIdleConns, cfg.MaxOpenConns)

	return &Database{
		DB:     db,
		config: cfg,
	}, nil
}

// GetDB returns the GORM database instance
func (d *Database) GetDB() *gorm.DB {
	return d.DB
}

// Close closes the database connection
func (d *Database) Close() error {
	sqlDB, err := d.DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

// Health checks the database health
func (d *Database) Health() error {
	sqlDB, err := d.DB.DB()
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return sqlDB.PingContext(ctx)
}

// GetConnectionStats returns connection pool statistics
func (d *Database) GetConnectionStats() map[string]interface{} {
	sqlDB, err := d.DB.DB()
	if err != nil {
		return map[string]interface{}{
			"error": err.Error(),
		}
	}

	stats := sqlDB.Stats()
	return map[string]interface{}{
		"max_open_connections": stats.MaxOpenConnections,
		"open_connections":     stats.OpenConnections,
		"in_use":               stats.InUse,
		"idle":                 stats.Idle,
		"wait_count":           stats.WaitCount,
		"wait_duration":        stats.WaitDuration.String(),
		"max_idle_closed":      stats.MaxIdleClosed,
		"max_idle_time_closed": stats.MaxIdleTimeClosed,
		"max_lifetime_closed":  stats.MaxLifetimeClosed,
	}
}

// Migrate runs database migrations for chat entities
func (d *Database) Migrate() error {
	log.Println("Starting database migration...")

	// Define chat entities to migrate
	entities := []interface{}{
		&entity.ChatRoom{},
		&entity.ChatMessage{},
		&entity.ChatRoomMember{},
	}

	// Run migrations
	if err := d.DB.AutoMigrate(entities...); err != nil {
		return fmt.Errorf("failed to migrate database: %w", err)
	}

	log.Println("Database migration completed successfully")
	return nil
}

// CreateIndexes creates additional indexes for performance
func (d *Database) CreateIndexes() error {
	log.Println("Creating additional indexes...")

	// Create composite indexes for better query performance
	indexes := []string{
		"CREATE INDEX IF NOT EXISTS idx_chat_rooms_created_by_active ON chat_rooms(created_by, is_active) WHERE deleted_at IS NULL",
		"CREATE INDEX IF NOT EXISTS idx_chat_messages_room_created ON chat_messages(room_id, created_at DESC) WHERE deleted_at IS NULL",
		"CREATE INDEX IF NOT EXISTS idx_chat_messages_sender_room ON chat_messages(sender_id, room_id) WHERE deleted_at IS NULL",
		"CREATE INDEX IF NOT EXISTS idx_chat_messages_is_read ON chat_messages(room_id, is_read) WHERE deleted_at IS NULL AND is_read = false",
		"CREATE INDEX IF NOT EXISTS idx_chat_room_members_user_active ON chat_room_members(user_id, is_active) WHERE deleted_at IS NULL",
		"CREATE INDEX IF NOT EXISTS idx_chat_room_members_room_active ON chat_room_members(room_id, is_active) WHERE deleted_at IS NULL AND left_at IS NULL",
	}

	for _, indexSQL := range indexes {
		if err := d.DB.Exec(indexSQL).Error; err != nil {
			log.Printf("Warning: Failed to create index: %v", err)
		}
	}

	log.Println("Additional indexes created successfully")
	return nil
}
