package storage

import (
	"context"
	"fmt"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
	"github.com/observer/backend/shared/config"
	"github.com/observer/backend/shared/models"
	"github.com/rs/zerolog/log"
)

// ClickHouseWriter writes metric events to ClickHouse
type ClickHouseWriter struct {
	conn driver.Conn
}

// NewClickHouseWriter creates a new ClickHouse writer
func NewClickHouseWriter(cfg config.ClickHouseConfig) (*ClickHouseWriter, error) {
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
		Msg("ClickHouse writer connected")

	return &ClickHouseWriter{
		conn: conn,
	}, nil
}

// WriteBatch writes a batch of events to ClickHouse
func (w *ClickHouseWriter) WriteBatch(ctx context.Context, events []*models.MetricEvent) error {
	if len(events) == 0 {
		return nil
	}

	startTime := time.Now()

	// Begin batch insert
	batch, err := w.conn.PrepareBatch(ctx, "INSERT INTO api_metrics_raw (service, environment, organization_id, timestamp, http_method, http_route, http_status_code, latency_ms, is_error, error_class)")
	if err != nil {
		return fmt.Errorf("failed to prepare batch: %w", err)
	}

	// Add each event to the batch
	for _, event := range events {
		// Append to batch
		err = batch.Append(
			event.Service,
			event.Environment,
			uint32(event.OrganizationID),
			time.Unix(0, event.Timestamp),
			event.HTTP.Method,
			event.HTTP.Route,
			event.HTTP.StatusCode,
			event.LatencyMs,
			event.Error.IsError,
			event.Error.ErrorClass,
		)

		if err != nil {
			return fmt.Errorf("failed to append event to batch: %w", err)
		}
	}

	// Send the batch
	if err := batch.Send(); err != nil {
		return fmt.Errorf("failed to send batch: %w", err)
	}

	duration := time.Since(startTime)

	log.Debug().
		Int("events", len(events)).
		Dur("duration_ms", duration).
		Msg("Batch written to ClickHouse")

	return nil
}

// Ping checks ClickHouse connectivity
func (w *ClickHouseWriter) Ping(ctx context.Context) error {
	return w.conn.Ping(ctx)
}

// Close closes the ClickHouse connection
func (w *ClickHouseWriter) Close() error {
	return w.conn.Close()
}

// Stats returns connection statistics
func (w *ClickHouseWriter) Stats() driver.Stats {
	return w.conn.Stats()
}
