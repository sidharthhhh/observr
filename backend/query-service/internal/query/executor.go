package query

import (
	"context"
	"fmt"
	"time"

	"github.com/observer/backend/query-service/internal/storage"
	"github.com/rs/zerolog/log"
)

// Executor executes queries against the storage layer
type Executor struct {
	reader *storage.ClickHouseReader
}

// NewExecutor creates a new query executor
func NewExecutor(reader *storage.ClickHouseReader) *Executor {
	return &Executor{
		reader: reader,
	}
}

// Ping checks ClickHouse connectivity
func (e *Executor) Ping(ctx context.Context) error {
	return e.reader.Ping(ctx)
}

// TimeRange represents a time range for queries
type TimeRange struct {
	Start time.Time
	End   time.Time
}

// OverviewMetrics represents dashboard overview metrics
type OverviewMetrics struct {
	TotalRequests     uint64  `json:"total_requests"`
	ErrorCount        uint64  `json:"error_count"`
	ErrorRate         float64 `json:"error_rate"`
	AvgLatencyMs      float64 `json:"avg_latency_ms"`
	P95LatencyMs      float64 `json:"p95_latency_ms"`
	P99LatencyMs      float64 `json:"p99_latency_ms"`
	RequestsPerSecond float64 `json:"requests_per_second"`
}

// GetOverview returns global dashboard overview metrics
func (e *Executor) GetOverview(ctx context.Context, organizationID int, timeRange TimeRange) (*OverviewMetrics, error) {
	query := `
		SELECT
			count() AS total_requests,
			countIf(is_error) AS error_count,
			if(count() = 0, 0.0, countIf(is_error) / count()) AS error_rate,
			if(count() = 0, 0.0, avg(latency_ms)) AS avg_latency_ms,
			if(count() = 0, 0.0, quantile(0.95)(latency_ms)) AS p95_latency_ms,
			if(count() = 0, 0.0, quantile(0.99)(latency_ms)) AS p99_latency_ms
		FROM api_metrics_raw
		WHERE organization_id = ? AND timestamp BETWEEN ? AND ?
	`

	var metrics OverviewMetrics
	row := e.reader.QueryRow(ctx, query, organizationID, timeRange.Start, timeRange.End)

	err := row.Scan(
		&metrics.TotalRequests,
		&metrics.ErrorCount,
		&metrics.ErrorRate,
		&metrics.AvgLatencyMs,
		&metrics.P95LatencyMs,
		&metrics.P99LatencyMs,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to query overview metrics: %w", err)
	}

	// Calculate requests per second
	duration := timeRange.End.Sub(timeRange.Start).Seconds()
	if duration > 0 {
		metrics.RequestsPerSecond = float64(metrics.TotalRequests) / duration
	}

	log.Debug().
		Uint64("total_requests", metrics.TotalRequests).
		Float64("error_rate", metrics.ErrorRate).
		Msg("Overview metrics retrieved")

	return &metrics, nil
}

// OverviewSeriesPoint represents a single data point in the overview time series
type OverviewSeriesPoint struct {
	Time          time.Time `json:"time"`
	TotalRequests uint64    `json:"total_requests"`
	ErrorCount    uint64    `json:"error_count"`
	AvgLatencyMs  float64   `json:"avg_latency_ms"`
}

// GetOverviewSeries returns time-series data for dashboard graphs
func (e *Executor) GetOverviewSeries(ctx context.Context, organizationID int, timeRange TimeRange) ([]OverviewSeriesPoint, error) {
	// Group by minute
	query := `
		SELECT
			toStartOfMinute(timestamp) as time,
			count() AS total_requests,
			countIf(is_error) AS error_count,
			avg(latency_ms) AS avg_latency_ms
		FROM api_metrics_raw
		WHERE organization_id = ? AND timestamp BETWEEN ? AND ?
		GROUP BY time
		ORDER BY time
	`

	rows, err := e.reader.Query(ctx, query, organizationID, timeRange.Start, timeRange.End)
	if err != nil {
		return nil, fmt.Errorf("failed to query overview series: %w", err)
	}
	defer rows.Close()

	var series []OverviewSeriesPoint

	for rows.Next() {
		var p OverviewSeriesPoint
		if err := rows.Scan(
			&p.Time,
			&p.TotalRequests,
			&p.ErrorCount,
			&p.AvgLatencyMs,
		); err != nil {
			return nil, fmt.Errorf("failed to scan series row: %w", err)
		}
		series = append(series, p)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating series rows: %w", err)
	}

	return series, nil
}

// ServiceMetrics represents metrics for a single service
type ServiceMetrics struct {
	Service      string  `json:"service"`
	Environment  string  `json:"environment"`
	RequestCount uint64  `json:"request_count"`
	ErrorCount   uint64  `json:"error_count"`
	ErrorRate    float64 `json:"error_rate"`
	AvgLatencyMs float64 `json:"avg_latency_ms"`
	P95LatencyMs float64 `json:"p95_latency_ms"`
	P99LatencyMs float64 `json:"p99_latency_ms"`
}

// GetServices returns metrics for all services
func (e *Executor) GetServices(ctx context.Context, organizationID int, timeRange TimeRange) ([]ServiceMetrics, error) {
	query := `
		SELECT
			service,
			environment,
			count() AS request_count,
			countIf(is_error) AS error_count,
			countIf(is_error) / count() AS error_rate,
			avg(latency_ms) AS avg_latency_ms,
			quantile(0.95)(latency_ms) AS p95_latency_ms,
			quantile(0.99)(latency_ms) AS p99_latency_ms
		FROM api_metrics_raw
		WHERE organization_id = ? AND timestamp BETWEEN ? AND ?
		GROUP BY service, environment
		ORDER BY request_count DESC
	`

	rows, err := e.reader.Query(ctx, query, organizationID, timeRange.Start, timeRange.End)
	if err != nil {
		return nil, fmt.Errorf("failed to query service metrics: %w", err)
	}
	defer rows.Close()

	var services []ServiceMetrics

	for rows.Next() {
		var s ServiceMetrics
		if err := rows.Scan(
			&s.Service,
			&s.Environment,
			&s.RequestCount,
			&s.ErrorCount,
			&s.ErrorRate,
			&s.AvgLatencyMs,
			&s.P95LatencyMs,
			&s.P99LatencyMs,
		); err != nil {
			return nil, fmt.Errorf("failed to scan service row: %w", err)
		}
		services = append(services, s)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating service rows: %w", err)
	}

	log.Debug().Int("service_count", len(services)).Msg("Service metrics retrieved")

	return services, nil
}

// RouteMetrics represents metrics for a single route
type RouteMetrics struct {
	Service      string  `json:"service"`
	Environment  string  `json:"environment"`
	Route        string  `json:"route"`
	Method       string  `json:"method"`
	RequestCount uint64  `json:"request_count"`
	ErrorCount   uint64  `json:"error_count"`
	ErrorRate    float64 `json:"error_rate"`
	AvgLatencyMs float64 `json:"avg_latency_ms"`
	P50LatencyMs float64 `json:"p50_latency_ms"`
	P95LatencyMs float64 `json:"p95_latency_ms"`
	P99LatencyMs float64 `json:"p99_latency_ms"`
}

// GetRoutes returns metrics for all routes
func (e *Executor) GetRoutes(ctx context.Context, organizationID int, timeRange TimeRange, filters RouteFilters) ([]RouteMetrics, error) {
	query := `
		SELECT
			service,
			environment,
			http_route,
			http_method,
			count() AS request_count,
			countIf(is_error) AS error_count,
			countIf(is_error) / count() AS error_rate,
			avg(latency_ms) AS avg_latency_ms,
			quantile(0.50)(latency_ms) AS p50_latency_ms,
			quantile(0.95)(latency_ms) AS p95_latency_ms,
			quantile(0.99)(latency_ms) AS p99_latency_ms
		FROM api_metrics_raw
		WHERE organization_id = ? AND timestamp BETWEEN ? AND ?
	`

	args := []interface{}{organizationID, timeRange.Start, timeRange.End}

	// Add optional filters
	if filters.Service != "" {
		query += " AND service = ?"
		args = append(args, filters.Service)
	}
	if filters.Environment != "" {
		query += " AND environment = ?"
		args = append(args, filters.Environment)
	}

	query += `
		GROUP BY service, environment, http_route, http_method
		ORDER BY request_count DESC
		LIMIT ?
	`

	limit := filters.Limit
	if limit == 0 {
		limit = 100
	}
	args = append(args, limit)

	rows, err := e.reader.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query route metrics: %w", err)
	}
	defer rows.Close()

	var routes []RouteMetrics

	for rows.Next() {
		var r RouteMetrics
		if err := rows.Scan(
			&r.Service,
			&r.Environment,
			&r.Route,
			&r.Method,
			&r.RequestCount,
			&r.ErrorCount,
			&r.ErrorRate,
			&r.AvgLatencyMs,
			&r.P50LatencyMs,
			&r.P95LatencyMs,
			&r.P99LatencyMs,
		); err != nil {
			return nil, fmt.Errorf("failed to scan route row: %w", err)
		}
		routes = append(routes, r)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating route rows: %w", err)
	}

	log.Debug().Int("route_count", len(routes)).Msg("Route metrics retrieved")

	return routes, nil
}

// RouteFilters holds optional filters for route queries
type RouteFilters struct {
	Service     string
	Environment string
	Limit       int
}

// GetSlowRoutes returns routes with highest latency
func (e *Executor) GetSlowRoutes(ctx context.Context, organizationID int, timeRange TimeRange, limit int) ([]RouteMetrics, error) {
	query := `
		SELECT
			service,
			environment,
			http_route,
			http_method,
			count() AS request_count,
			countIf(is_error) AS error_count,
			countIf(is_error) / count() AS error_rate,
			avg(latency_ms) AS avg_latency_ms,
			quantile(0.50)(latency_ms) AS p50_latency_ms,
			quantile(0.95)(latency_ms) AS p95_latency_ms,
			quantile(0.99)(latency_ms) AS p99_latency_ms
		FROM api_metrics_raw
		WHERE organization_id = ? AND timestamp BETWEEN ? AND ?
		GROUP BY service, environment, http_route, http_method
		ORDER BY p99_latency_ms DESC
		LIMIT ?
	`

	if limit == 0 {
		limit = 20
	}

	rows, err := e.reader.Query(ctx, query, organizationID, timeRange.Start, timeRange.End, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query slow routes: %w", err)
	}
	defer rows.Close()

	var routes []RouteMetrics

	for rows.Next() {
		var r RouteMetrics
		if err := rows.Scan(
			&r.Service,
			&r.Environment,
			&r.Route,
			&r.Method,
			&r.RequestCount,
			&r.ErrorCount,
			&r.ErrorRate,
			&r.AvgLatencyMs,
			&r.P50LatencyMs,
			&r.P95LatencyMs,
			&r.P99LatencyMs,
		); err != nil {
			return nil, fmt.Errorf("failed to scan slow route row: %w", err)
		}
		routes = append(routes, r)
	}

	log.Debug().Int("slow_route_count", len(routes)).Msg("Slow routes retrieved")

	return routes, nil
}

// ServiceStatus represents the active status of a service
type ServiceStatus struct {
	Service     string    `json:"service"`
	Environment string    `json:"environment"`
	LastSeen    time.Time `json:"last_seen"`
	IsActive    bool      `json:"is_active"`
}

// GetServicesStatus returns the active/inactive status of all services
func (e *Executor) GetServicesStatus(ctx context.Context, organizationID int, timeRange TimeRange) ([]ServiceStatus, error) {
	// We look back a bit further to find inactive services too,
	// but strictly speaking we might want ALL services ever seen.
	// For now, let's look at the provided timeRange (usually 24h or more).
	query := `
		SELECT
			service,
			environment,
			max(timestamp) as last_seen
		FROM api_metrics_raw
		WHERE organization_id = ? AND timestamp >= ?
		GROUP BY service, environment
		ORDER BY last_seen DESC
	`

	rows, err := e.reader.Query(ctx, query, organizationID, timeRange.Start)
	if err != nil {
		return nil, fmt.Errorf("failed to query service status: %w", err)
	}
	defer rows.Close()

	var statuses []ServiceStatus
	activeThreshold := time.Now().UTC().Add(-5 * time.Minute)

	for rows.Next() {
		var s ServiceStatus
		if err := rows.Scan(
			&s.Service,
			&s.Environment,
			&s.LastSeen,
		); err != nil {
			return nil, fmt.Errorf("failed to scan service status row: %w", err)
		}

		// Determine if active (seen within last 5 minutes)
		s.IsActive = s.LastSeen.After(activeThreshold)
		statuses = append(statuses, s)
	}

	return statuses, nil
}

// ServiceDetail represents detailed metrics for a specific service
type ServiceDetail struct {
	Service      string                `json:"service"`
	RequestCount uint64                `json:"request_count"`
	ErrorRate    float64               `json:"error_rate"`
	AvgLatencyMs float64               `json:"avg_latency_ms"`
	Series       []OverviewSeriesPoint `json:"series"`
}

// GetServiceDetail returns detailed metrics and series for a single service
func (e *Executor) GetServiceDetail(ctx context.Context, organizationID int, service string, timeRange TimeRange) (*ServiceDetail, error) {
	// 1. Get Aggregated Stats
	statsQuery := `
		SELECT
			count() AS request_count,
			if(count() = 0, 0.0, countIf(is_error) / count()) AS error_rate,
			if(count() = 0, 0.0, avg(latency_ms)) AS avg_latency_ms
		FROM api_metrics_raw
		WHERE organization_id = ? AND service = ? AND timestamp BETWEEN ? AND ?
	`

	row := e.reader.QueryRow(ctx, statsQuery, organizationID, service, timeRange.Start, timeRange.End)

	detail := &ServiceDetail{Service: service}
	if err := row.Scan(&detail.RequestCount, &detail.ErrorRate, &detail.AvgLatencyMs); err != nil {
		return nil, fmt.Errorf("failed to query service stats: %w", err)
	}

	// 2. Get Time Series
	seriesQuery := `
		SELECT
			toStartOfMinute(timestamp) as time,
			count() AS total_requests,
			countIf(is_error) AS error_count,
			avg(latency_ms) AS avg_latency_ms
		FROM api_metrics_raw
		WHERE organization_id = ? AND service = ? AND timestamp BETWEEN ? AND ?
		GROUP BY time
		ORDER BY time
	`

	rows, err := e.reader.Query(ctx, seriesQuery, organizationID, service, timeRange.Start, timeRange.End)
	if err != nil {
		return nil, fmt.Errorf("failed to query service series: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var p OverviewSeriesPoint
		if err := rows.Scan(&p.Time, &p.TotalRequests, &p.ErrorCount, &p.AvgLatencyMs); err != nil {
			return nil, fmt.Errorf("failed to scan service series: %w", err)
		}
		detail.Series = append(detail.Series, p)
	}

	return detail, nil
}
