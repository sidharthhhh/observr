# Database Workflow Analysis

## Overview

This document provides a detailed technical analysis of the database workflow within the Observr platform.

## Architecture Ecosystem

The platform utilizes three primary data stores:
1.  **Redis**: High-throughput message broker and ephemeral storage.
2.  **ClickHouse**: OLAP database for high-volume time-series metrics.
3.  **Postgres**: Relational database for persistent metadata (RBAC, Auth).

## 1. Redis Workflow (Buffering & Streaming)

**Role**: Decouples the high-velocity Ingestion Service from the storage-heavy Worker Service.

-   **Stream Name**: `observer_telemetry` (Configured in `.env`)
-   **Consumer Group**: `observer_workers`

### Flow:
1.  **Write (Ingestion Service)**:
    -   The `ingestion-service` receives HTTP POST requests with metrics.
    -   It uses `queue.NewRedisProducer` to connect to Redis.
    -   Metrics are serialized (JSON) and pushed to the `observer_telemetry` stream using `XADD`.
    -   *Code Location*: `backend/ingestion-service/cmd/main.go` -> `queue.NewRedisProducer`.

2.  **Read (Worker Service)**:
    -   The `worker-service` initializes `consumer.NewRedisConsumer`.
    -   It joins the `observer_workers` consumer group.
    -   It reads messages using `XREADGROUP` in blocks.
    -   *Code Location*: `backend/worker-service/cmd/main.go` -> `consumer.NewRedisConsumer`.

## 2. ClickHouse Workflow (Metrics Storage)

**Role**: Primary data warehouse for analytical queries (aggregations, latency distributions).

-   **Database**: `observer`
-   **Key Tables**: `api_metrics_raw`

### Schema (`backend/migrations/clickhouse/001_initial_schema.sql`):
-   **`api_metrics_raw`**: Stores individual requests.
    -   **Engine**: `MergeTree`
    -   **Partitioning**: Daily (`toYYYYMMDD(timestamp)`)
    -   **TTL**: 7 Days
    -   **Columns**: `service`, `http_route`, `latency_ms`, `http_status_code`, etc.

### Aggregations (`backend/migrations/clickhouse/002_materialized_views.sql`):
-   **Materialized Views**: Automatically aggregate data as it is inserted.
    -   `api_metrics_1min_mv` -> `api_metrics_1min`: Pre-calculates `avg_latency`, `p95`, `p99`, `error_count` per minute.
    -   `service_metrics_1min_mv`: Aggregates at the service level.
    -   `route_stats_24h_mv`: Keeps 24h stats for route analysis.

### Flow:
1.  **Write (Worker Service)**:
    -   The `worker-service` buffers messages from Redis.
    -   It uses a `BatchProcessor` to accumulate records (default batch: 1000 or 1s interval).
    -   It performs a bulk `INSERT` into `api_metrics_raw`.
    -   *Code Location*: `backend/worker-service/internal/storage/clickhouse.go` (implied).

2.  **Read (Query Service)**:
    -   The `query-service` connects using `storage.NewClickHouseReader`.
    -   It executes SQL queries (e.g., `SELECT avg(latency_ms)...`) against `api_metrics_1min` for speed, or `api_metrics_raw` for detailed drill-downs.
    -   *Code Location*: `backend/query-service/cmd/main.go` -> `storage.NewClickHouseReader`.

## 3. Postgres Workflow (Metadata & Auth)

**Role**: Source of truth for Users, Organizations, and Access Control.

-   **Database**: `observer_auth` (default)
-   **Connection**: Uses `lib/pq` driver.

### Schema (`backend/migrations/postgres/001_initial_schema.sql`):
-   **`organizations`**: Multi-tenant isolation.
-   **`users`**: Platform users.
-   **`roles` & `permissions`**: RBAC system (e.g., `admin`, `viewer`).

### Flow:
1.  **Ingestion Service (API Key Validaton)**:
    -   Connects to Postgres to validate the `API-Key` header on incoming requests against `organizations.api_key` (via `auth.NewAPIKeyAuthenticator`).
    -   *Code Location*: `backend/ingestion-service/internal/auth/authenticator.go`.
    
2.  **Query Service (User Auth)**:
    -   Connects to Postgres via `authstore.NewStore` and `admin.NewStore`.
    -   Handles User Login, Signup, and Permission checks using the tables defined in the schema.
    -   *Code Location*: `backend/query-service/internal/authstore/store.go`.

## Summary Diagram

```mermaid
graph TD
    Client -->|HTTP POST| Ingestion[Ingestion Service]
    Ingestion -->|1. Validate Key| Postgres[(Postgres DB)]
    Ingestion -->|2. Buffer| Redis[(Redis Stream)]
    
    Worker[Worker Service] -->|3. Consume| Redis
    Worker -->|4. Batch Insert| CH[(ClickHouse DB)]
    
    Frontend -->|Query| QueryService[Query Service]
    QueryService -->|5. Auth/RBAC| Postgres
    QueryService -->|6. Analytics| CH
```
