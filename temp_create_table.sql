CREATE TABLE IF NOT EXISTS api_metrics_raw (
    service LowCardinality(String),
    environment LowCardinality(String),
    timestamp DateTime64(3),
    ingestion_timestamp DateTime64(3) DEFAULT now64(3),
    http_method LowCardinality(String),
    http_route String,
    http_status_code UInt16,
    latency_ms Float64,
    is_error Boolean,
    error_class String DEFAULT ''
)
ENGINE = MergeTree()
PARTITION BY toYYYYMMDD(timestamp)
ORDER BY (service, http_route, timestamp)
TTL timestamp + INTERVAL 7 DAY DELETE
SETTINGS index_granularity = 8192;
