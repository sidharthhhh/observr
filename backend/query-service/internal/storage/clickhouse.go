package storage

import (
	"context"
	"fmt"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
	"github.com/observer/backend/shared/config"
	"github.com/rs/zerolog/log"
)

// ClickHouseReader reads metrics from ClickHouse
type ClickHouseReader struct {
	conn driver.Conn
}

// NewClickHouseReader creates a new ClickHouse reader
func NewClickHouseReader(cfg config.ClickHouseConfig) (*ClickHouseReader, error) {
	// Create ClickHouse connection
	conn, err := clickhouse.Open(&clickhouse.Options{
		Addr: []string{cfg.URL},
		Auth: clickhouse.Auth{
			Database: cfg.Database,
			Username: cfg.User,
			Password: cfg.Password,
		},
		Settings: clickhouse.Settings{
			"max_execution_time": 60,
		},
		DialTimeout:      10 * time.Second,
		MaxOpenConns:     cfg.MaxOpenConns,
		MaxIdleConns:     cfg.MaxIdleConns,
		ConnMaxLifetime:  time.Hour,
		ConnOpenStrategy: clickhouse.ConnOpenInOrder,
	})

	if err != nil {
		return nil, fmt.Errorf("failed to connect to ClickHouse: %w", err)
	}

	// Test connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := conn.Ping(ctx); err != nil {
		return nil, fmt.Errorf("failed to ping ClickHouse: %w", err)
	}

	log.Info().
		Str("database", cfg.Database).
		Msg("ClickHouse reader connected")

	return &ClickHouseReader{
		conn: conn,
	}, nil
}

// Query executes a SELECT query and returns rows
func (r *ClickHouseReader) Query(ctx context.Context, query string, args ...interface{}) (driver.Rows, error) {
	return r.conn.Query(ctx, query, args...)
}

// QueryRow executes a SELECT query expecting a single row
func (r *ClickHouseReader) QueryRow(ctx context.Context, query string, args ...interface{}) driver.Row {
	return r.conn.QueryRow(ctx, query, args...)
}

// Ping checks ClickHouse connectivity
func (r *ClickHouseReader) Ping(ctx context.Context) error {
	return r.conn.Ping(ctx)
}

// Close closes the ClickHouse connection
func (r *ClickHouseReader) Close() error {
	return r.conn.Close()
}
