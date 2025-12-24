-- Observer Platform - Initial ClickHouse Schema
-- This creates the raw metrics table with partitioning and TTL

-- Create database if not exists
CREATE DATABASE IF NOT EXISTS observer;

USE observer;

-- Raw API Metrics Table
-- Stores individual request metrics from agents
CREATE TABLE IF NOT EXISTS api_metrics_raw (
    -- Service identification
    service LowCardinality(String) COMMENT 'Service name from agent configuration',
    environment LowCardinality(String) COMMENT 'Environment (production, staging, development)',
    organization_id UInt32 COMMENT 'Organization ID associated with the API key',
    
    -- Timestamp
    timestamp DateTime64(3) COMMENT 'Request timestamp in milliseconds',
    ingestion_timestamp DateTime64(3) DEFAULT now64(3) COMMENT 'When metric was ingested',
    
    -- HTTP request details
    http_method LowCardinality(String) COMMENT 'HTTP method (GET, POST, etc.)',
    http_route String COMMENT 'Normalized route path (e.g., /users/:id)',
    http_status_code UInt16 COMMENT 'HTTP status code',
    
    -- Performance metrics
    latency_ms Float64 COMMENT 'Request latency in milliseconds',
    
    -- Error tracking
    is_error Boolean COMMENT 'Whether request resulted in error (status >= 400)',
    error_class String DEFAULT '' COMMENT 'Error class/type if available'
)
ENGINE = MergeTree()
PARTITION BY toYYYYMMDD(timestamp)
ORDER BY (service, http_route, timestamp)
TTL toDateTime(timestamp) + INTERVAL 7 DAY DELETE
SETTINGS index_granularity = 8192
COMMENT 'Raw API request metrics with 7-day retention';

-- Create index for faster queries on status codes
ALTER TABLE api_metrics_raw ADD INDEX idx_status_code (http_status_code) TYPE minmax GRANULARITY 4;

-- Create index for error filtering
ALTER TABLE api_metrics_raw ADD INDEX idx_is_error (is_error) TYPE set(2) GRANULARITY 4;

-- API Keys Table
-- Stores valid API keys for agent authentication
CREATE TABLE IF NOT EXISTS api_keys (
    api_key String COMMENT 'API key used by agents',
    service_name String COMMENT 'Service associated with this key',
    created_at DateTime DEFAULT now() COMMENT 'When key was created',
    is_active Boolean DEFAULT true COMMENT 'Whether key is active',
    last_used_at DateTime DEFAULT now() COMMENT 'Last time key was used'
)
ENGINE = ReplacingMergeTree(last_used_at)
ORDER BY api_key
COMMENT 'Valid API keys for agent authentication';

-- Insert default API key for development
INSERT INTO api_keys (api_key, service_name, is_active) 
VALUES ('dev_api_key_insecure_change_in_production', 'default', true);
