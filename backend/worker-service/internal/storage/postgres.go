package storage

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/lib/pq"
	_ "github.com/lib/pq"
	"github.com/observer/backend/shared/config"
	"github.com/observer/backend/shared/models"
)

// PostgresWriter implements the Writer interface for PostgreSQL
type PostgresWriter struct {
	db *sql.DB
}

// NewPostgresWriter creates a new PostgresWriter
func NewPostgresWriter(cfg config.PostgresConfig) (*PostgresWriter, error) {
	db, err := sql.Open("postgres", cfg.URL)
	if err != nil {
		return nil, fmt.Errorf("failed to open postgres connection: %w", err)
	}

	db.SetMaxOpenConns(cfg.MaxOpenConns)
	db.SetMaxIdleConns(cfg.MaxIdleConns)

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping postgres: %w", err)
	}

	return &PostgresWriter{db: db}, nil
}

// WriteBatch writes a batch of events to PostgreSQL
func (w *PostgresWriter) WriteBatch(ctx context.Context, events []*models.MetricEvent) error {
	if len(events) == 0 {
		return nil
	}

	// Prepare data for batch insert
	// We use pq.Array to pass arrays to Postgres and UNNEST them in the query for efficiency
	var (
		serviceNames    []string
		environments    []string
		orgIDs          []int32
		timestamps      []time.Time
		httpMethods     []string
		httpRoutes      []string
		httpStatusCodes []int32
		latencies       []float64
		isErrors        []bool
		errorClasses    []sql.NullString
	)

	for _, event := range events {
		serviceNames = append(serviceNames, event.Service)
		environments = append(environments, event.Environment)
		orgIDs = append(orgIDs, int32(event.OrganizationID))
		timestamps = append(timestamps, time.Unix(0, event.Timestamp).UTC())
		httpMethods = append(httpMethods, event.HTTP.Method)
		httpRoutes = append(httpRoutes, event.HTTP.Route)
		httpStatusCodes = append(httpStatusCodes, int32(event.HTTP.StatusCode))
		latencies = append(latencies, event.LatencyMs)
		isErrors = append(isErrors, event.Error.IsError)

		errorClass := sql.NullString{Valid: false}
		if event.Error.ErrorClass != "" {
			errorClass.String = event.Error.ErrorClass
			errorClass.Valid = true
		}
		errorClasses = append(errorClasses, errorClass)
	}

	// Bulk insert query using UNNEST
	query := `
		INSERT INTO metric_archives (
			service_name, environment, organization_id, event_timestamp,
			http_method, http_route, http_status_code, latency_ms,
			is_error, error_class
		)
		SELECT * FROM UNNEST(
			$1::text[], $2::text[], $3::int[], $4::timestamptz[],
			$5::text[], $6::text[], $7::int[], $8::double precision[],
			$9::boolean[], $10::text[]
		)
	`

	_, err := w.db.ExecContext(ctx, query,
		pq.Array(serviceNames),
		pq.Array(environments),
		pq.Array(orgIDs),
		pq.Array(timestamps),
		pq.Array(httpMethods),
		pq.Array(httpRoutes),
		pq.Array(httpStatusCodes),
		pq.Array(latencies),
		pq.Array(isErrors),
		pq.Array(errorClasses),
	)

	if err != nil {
		return fmt.Errorf("failed to write batch to postgres: %w", err)
	}

	return nil
}

// Close closes the database connection
func (w *PostgresWriter) Close() error {
	return w.db.Close()
}

// Ping checks if the database is accessible
func (w *PostgresWriter) Ping(ctx context.Context) error {
	return w.db.PingContext(ctx)
}
