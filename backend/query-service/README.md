# Query Service

The Query Service provides the REST API for the Observer dashboard, serving aggregated metrics and analytics from ClickHouse.

## Architecture

```
Dashboard UI → HTTP REST API → Query Executor → ClickHouse
```

## Endpoints

### GET /health
Health check endpoint (no authentication required).

**Response:**
```json
{
  "status": "healthy",
  "service": "query-service",
  "version": "1.0.0",
  "dependencies": {
    "clickhouse": "healthy"
  }
}
```

### GET /api/overview
Returns global overview metrics for the dashboard.

**Query Parameters:**
- `start` (optional): Start time as Unix timestamp in seconds (default: 1 hour ago)
- `end` (optional): End time as Unix timestamp in seconds (default: now)

**Response:**
```json
{
  "success": true,
  "data": {
    "total_requests": 150000,
    "error_count": 1250,
    "error_rate": 0.0083,
    "avg_latency_ms": 45.2,
    "p95_latency_ms": 125.5,
    "p99_latency_ms": 250.8,
    "requests_per_second": 41.67
  }
}
```

### GET /api/services
Returns metrics grouped by service.

**Query Parameters:**
- `start`, `end`: Time range

**Response:**
```json
{
  "success": true,
  "data": [
    {
      "service": "user-service",
      "environment": "production",
      "request_count": 50000,
      "error_count": 250,
      "error_rate": 0.005,
      "avg_latency_ms": 35.2,
      "p95_latency_ms": 95.5,
      "p99_latency_ms": 180.3
    }
  ]
}
```

### GET /api/routes
Returns metrics grouped by route.

**Query Parameters:**
- `start`, `end`: Time range
- `service` (optional): Filter by service name
- `environment` (optional): Filter by environment
- `limit` (optional): Maximum number of results (default: 100)

**Response:**
```json
{
  "success": true,
  "data": [
    {
      "service": "user-service",
      "environment": "production",
      "route": "/api/users/:id",
      "method": "GET",
      "request_count": 25000,
      "error_count": 50,
      "error_rate": 0.002,
      "avg_latency_ms": 28.5,
      "p50_latency_ms": 22.1,
      "p95_latency_ms": 85.3,
      "p99_latency_ms": 150.7
    }
  ]
}
```

### GET /api/slow-routes
Returns routes sorted by P99 latency (slowest first).

**Query Parameters:**
- `start`, `end`: Time range
- `limit` (optional): Maximum number of results (default: 20)

**Response:**
Same format as `/api/routes`, but sorted by P99 latency descending.

## Configuration

Environment variables:
- `SERVER_PORT`: HTTP server port (default: 8081)
- `CLICKHOUSE_URL`: ClickHouse HTTP endpoint
- `CLICKHOUSE_DATABASE`: Database name (default: observer)
- `CLICKHOUSE_USER`: Database user
- `CLICKHOUSE_PASSWORD`: Database password
- `LOG_LEVEL`: Logging level (debug, info, warn, error)

## Running Locally

```bash
# Set environment variables
export SERVER_PORT=8081
export CLICKHOUSE_URL=http://localhost:8123
export CLICKHOUSE_USER=observer
export CLICKHOUSE_PASSWORD=observer123
export LOG_LEVEL=info

# Run the service
go run cmd/main.go
```

## Docker

```bash
# Build
docker build -t observer/query-service .

# Run
docker run -p 8081:8081 \
  -e CLICKHOUSE_URL=http://clickhouse:8123 \
  -e CLICKHOUSE_USER=observer \
  -e CLICKHOUSE_PASSWORD=observer123 \
  observer/query-service
```

## Features

- ✅ **Fast Queries**: Leverages ClickHouse materialized views
- ✅ **Time Range Filtering**: Flexible time range selection
- ✅ **Service/Environment Filtering**: Filter metrics by service and environment
- ✅ **Top-N Queries**: Get top routes by traffic or latency
- ✅ **Percentile Metrics**: P50, P95, P99 latency percentiles
- ✅ **CORS Support**: Frontend-friendly CORS configuration
- ✅ **Health Checks**: Database connectivity monitoring

## File Structure

```
query-service/
├── cmd/
│   └── main.go           # Entry point
├── internal/
│   ├── api/
│   │   ├── handlers/
│   │   │   ├── metrics.go  # Metrics handlers
│   │   │   └── health.go   # Health handler
│   │   └── router.go       # HTTP router
│   ├── query/
│   │   └── executor.go     # Query execution logic
│   └── storage/
│       └── clickhouse.go   # ClickHouse reader
├── Dockerfile
├── go.mod
└── README.md
```

## Performance

- **Query Latency (p95)**: < 500ms
- **Throughput**: 1000+ QPS per instance
- **Memory**: ~100MB base usage

## Example Requests

```bash
# Get overview for last hour (default)
curl http://localhost:8081/api/overview

# Get overview for custom time range
curl "http://localhost:8081/api/overview?start=1701000000&end=1701003600"

# Get all services
curl http://localhost:8081/api/services

# Get routes for specific service
curl "http://localhost:8081/api/routes?service=user-service&limit=50"

# Get top 10 slowest routes
curl "http://localhost:8081/api/slow-routes?limit=10"
```

## Troubleshooting

### No data returned
- Check ClickHouse connectivity
- Verify data exists: `SELECT count() FROM observer.api_metrics_raw`
- Check time range parameters

### Slow queries
- Ensure materialized views are created
- Check ClickHouse server resources
- Reduce time range for queries

### High memory usage
- Reduce query result limits
- Add pagination (future enhancement)
