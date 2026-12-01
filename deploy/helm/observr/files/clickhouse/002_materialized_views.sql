-- Observer Platform - Materialized Views for Aggregations
-- Pre-compute metrics per minute for fast dashboard queries

USE observer;

-- 1-Minute Aggregated Metrics Table
-- Target table for materialized view
CREATE TABLE IF NOT EXISTS api_metrics_1min (
    service LowCardinality(String),
    environment LowCardinality(String),
    http_method LowCardinality(String),
    http_route String,
    http_status_code UInt16,
    timestamp_minute DateTime,
    
    -- Aggregated counters
    request_count UInt64 COMMENT 'Total number of requests',
    error_count UInt64 COMMENT 'Number of errors (status >= 400)',
    
    -- Latency statistics
    avg_latency_ms Float64 COMMENT 'Average latency',
    min_latency_ms Float64 COMMENT 'Minimum latency',
    max_latency_ms Float64 COMMENT 'Maximum latency',
    p50_latency_ms Float64 COMMENT '50th percentile latency',
    p95_latency_ms Float64 COMMENT '95th percentile latency',
    p99_latency_ms Float64 COMMENT '99th percentile latency'
)
ENGINE = SummingMergeTree()
PARTITION BY toYYYYMMDD(timestamp_minute)
ORDER BY (service, environment, http_method, http_route, http_status_code, timestamp_minute)
TTL timestamp_minute + INTERVAL 30 DAY DELETE
SETTINGS index_granularity = 8192
COMMENT 'Pre-aggregated 1-minute metrics with 30-day retention';

-- Materialized View to populate 1-minute aggregations
CREATE MATERIALIZED VIEW IF NOT EXISTS api_metrics_1min_mv
TO api_metrics_1min
AS SELECT
    service,
    environment,
    http_method,
    http_route,
    http_status_code,
    toStartOfMinute(timestamp) AS timestamp_minute,
    
    count() AS request_count,
    countIf(is_error) AS error_count,
    
    avg(latency_ms) AS avg_latency_ms,
    min(latency_ms) AS min_latency_ms,
    max(latency_ms) AS max_latency_ms,
    quantile(0.50)(latency_ms) AS p50_latency_ms,
    quantile(0.95)(latency_ms) AS p95_latency_ms,
    quantile(0.99)(latency_ms) AS p99_latency_ms
FROM api_metrics_raw
GROUP BY service, environment, http_method, http_route, http_status_code, timestamp_minute;

-- Service-Level Aggregations (per minute)
-- Useful for service overview dashboard
CREATE TABLE IF NOT EXISTS service_metrics_1min (
    service LowCardinality(String),
    environment LowCardinality(String),
    timestamp_minute DateTime,
    
    request_count UInt64,
    error_count UInt64,
    avg_latency_ms Float64,
    p95_latency_ms Float64,
    p99_latency_ms Float64
)
ENGINE = SummingMergeTree()
PARTITION BY toYYYYMMDD(timestamp_minute)
ORDER BY (service, environment, timestamp_minute)
TTL timestamp_minute + INTERVAL 30 DAY DELETE
COMMENT 'Service-level aggregations per minute';

CREATE MATERIALIZED VIEW IF NOT EXISTS service_metrics_1min_mv
TO service_metrics_1min
AS SELECT
    service,
    environment,
    toStartOfMinute(timestamp) AS timestamp_minute,
    
    count() AS request_count,
    countIf(is_error) AS error_count,
    avg(latency_ms) AS avg_latency_ms,
    quantile(0.95)(latency_ms) AS p95_latency_ms,
    quantile(0.99)(latency_ms) AS p99_latency_ms
FROM api_metrics_raw
GROUP BY service, environment, timestamp_minute;

-- Route-Level Statistics (last 24 hours)
-- For slow API detection
CREATE TABLE IF NOT EXISTS route_stats_24h (
    service LowCardinality(String),
    environment LowCardinality(String),
    http_route String,
    
    request_count UInt64,
    error_count UInt64,
    error_rate Float64,
    avg_latency_ms Float64,
    p95_latency_ms Float64,
    p99_latency_ms Float64,
    
    last_updated DateTime DEFAULT now()
)
ENGINE = ReplacingMergeTree(last_updated)
ORDER BY (service, environment, http_route)
COMMENT 'Route statistics for last 24 hours';

CREATE MATERIALIZED VIEW IF NOT EXISTS route_stats_24h_mv
TO route_stats_24h
AS SELECT
    service,
    environment,
    http_route,
    
    count() AS request_count,
    countIf(is_error) AS error_count,
    countIf(is_error) / count() AS error_rate,
    avg(latency_ms) AS avg_latency_ms,
    quantile(0.95)(latency_ms) AS p95_latency_ms,
    quantile(0.99)(latency_ms) AS p99_latency_ms,
    
    now() AS last_updated
FROM api_metrics_raw
WHERE timestamp >= now() - INTERVAL 24 HOUR
GROUP BY service, environment, http_route;
