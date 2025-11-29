package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq" // PostgreSQL driver
	"github.com/yourorg/autoparts-platform/backend/config"
	"github.com/yourorg/autoparts-platform/backend/pkg/logger"
)

// DB wraps sqlx.DB with additional functionality
type DB struct {
	*sqlx.DB
	log *logger.Logger
}

// New creates a new database connection
func New(cfg *config.DatabaseConfig, log *logger.Logger) (*DB, error) {
	dsn := cfg.DSN()

	log.Infof("Connecting to PostgreSQL at %s:%d", cfg.Host, cfg.Port)

	db, err := sqlx.Connect("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// Set connection pool settings
	db.SetMaxOpenConns(cfg.MaxConnections)
	db.SetMaxIdleConns(cfg.MaxIdleConnections)
	db.SetConnMaxLifetime(cfg.ConnMaxLifetime)

	// Ping to verify connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	log.Info("Successfully connected to PostgreSQL")

	return &DB{
		DB:  db,
		log: log,
	}, nil
}

// Close closes the database connection
func (db *DB) Close() error {
	db.log.Info("Closing database connection")
	return db.DB.Close()
}

// Health checks database health
func (db *DB) Health(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		return fmt.Errorf("database health check failed: %w", err)
	}

	return nil
}

// WithTransaction executes a function within a transaction
func (db *DB) WithTransaction(ctx context.Context, fn func(*sqlx.Tx) error) error {
	tx, err := db.BeginTxx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}

	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback()
			panic(p)
		}
	}()

	if err := fn(tx); err != nil {
		if rbErr := tx.Rollback(); rbErr != nil {
			db.log.WithError(rbErr).Error("Failed to rollback transaction")
		}
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// ============================================================================
// Query Builders and Helpers
// ============================================================================

// BuildPagination builds LIMIT and OFFSET clause
func BuildPagination(limit, offset int) string {
	if limit <= 0 {
		limit = 20 // Default
	}
	if limit > 100 {
		limit = 100 // Max
	}
	if offset < 0 {
		offset = 0
	}

	return fmt.Sprintf("LIMIT %d OFFSET %d", limit, offset)
}

// BuildOrderBy builds ORDER BY clause
func BuildOrderBy(sortBy, sortOrder string, allowedFields map[string]string) string {
	// Validate sort field
	dbField, ok := allowedFields[sortBy]
	if !ok {
		dbField = allowedFields["default"]
	}

	// Validate sort order
	if sortOrder != "asc" && sortOrder != "desc" {
		sortOrder = "desc"
	}

	return fmt.Sprintf("ORDER BY %s %s", dbField, sortOrder)
}

// NullString converts *string to sql.NullString
func NullString(s *string) *string {
	if s == nil || *s == "" {
		return nil
	}
	return s
}

// StringPtr converts string to *string
func StringPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// TimePtr converts time.Time to *time.Time
func TimePtr(t time.Time) *time.Time {
	return &t
}