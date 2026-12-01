# Data Workflow & Schema

## Data Ingestion Life Cycle

The journey of a metric from a client application to the dashboard:

```mermaid
sequenceDiagram
    participant App as Client App (SDK)
    participant Ingest as Ingestion Service
    participant Redis as Redis Stream
    participant Worker as Worker Service
    participant CH as ClickHouse DB
    
    Note over App: 1. Request Finished
    App->>App: Normalize Route
    App->>App: Buffer Metric
    
    Note over App: 2. Async Flush (every 1s)
    App->>Ingest: POST /api/v1/metrics (Batch)
    
    Ingest->>Ingest: Validate API Key
    Ingest->>Redis: XADD observer_telemetry (JSON)
    Ingest-->>App: 202 Accepted
    
    loop Every 100ms or Batch Fill
        Worker->>Redis: XREADGROUP
        Redis-->>Worker: Batch of Metrics
        Worker->>Worker: Parse & Transform
        Worker->>CH: INSERT INTO api_metrics_raw
    end
```

## Data Schema

### 1. Raw Metrics Table (`api_metrics_raw`)

This table stores every single HTTP request captured by the agents.

| Column Name | Type | Description |
| :--- | :--- | :--- |
| `service` | String (LowCard) | Name of the service (e.g., "payment-service") |
| `environment` | String (LowCard) | "production", "staging", etc. |
| `organization_id` | UInt32 | ID of the org owning the data |
| `timestamp` | DateTime64(3) | Time the request occurred (ms precision) |
| `ingestion_timestamp` | DateTime64(3) | Time the system received the metric |
| `http_method` | String (LowCard) | GET, POST, PUT, DELETE, etc. |
| `http_route` | String | Normalized path (e.g., `/api/users/:id`) |
| `http_status_code` | UInt16 | HTTP Status (200, 404, 500) |
| `latency_ms` | Float64 | Request duration in milliseconds |
| `is_error` | Boolean | True if status >= 400 |
| `error_class` | String | Error type (if available) |

**Storage Engine**: `MergeTree`
**Partition Key**: Daily (`toYYYYMMDD(timestamp)`)
**Ordering**: `(service, http_route, timestamp)` - Optimized for querying metrics by route for a specific service.
**Retention Policy**: Data is automatically deleted after **7 days** (`TTL timestamp + INTERVAL 7 DAY`).

### 2. API Keys Table (`api_keys`)

Used for authenticating agents.

| Column Name | Type | Description |
| :--- | :--- | :--- |
| `api_key` | String | The secret key |
| `service_name` | String | Service mapped to this key |
| `is_active` | Boolean | Soft delete flag |

## Query Workflow

When a user views the dashboard:

1.  **Request**: Frontend requests `GET /metrics?service=payment-service&time_range=1h`.
2.  **Aggregation**: Query Service builds a SQL query to aggregate raw metrics on the fly.
    *   *Example*: `SELECT avg(latency_ms) FROM api_metrics_raw WHERE service='payment-service' ...`
3.  **ClickHouse Speed**: Because ClickHouse is a columnar store, it scans only the `latency_ms` column for the relevant partition, returning results in milliseconds even for millions of rows.
4.  **Response**: Aggregated time-series data is returned to React for rendering charts.
