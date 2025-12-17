# 🚀 Observer Platform - Quick Start Guide

Get the Observer platform running locally in Docker in under 5 minutes!

## Prerequisites

- Docker Desktop installed and running
- 8GB+ RAM available
- Ports available: 3000, 8080, 8081, 8123, 6379, 9000

## Quick Start (Windows)

### Option 1: PowerShell Script (Recommended)

```powershell
cd C:\Users\Sidharth\Desktop\Observr
.\scripts\start-platform.ps1
```

### Option 2: Manual Commands

```powershell
# Build and start all services
docker-compose up -d --build

# Wait for services to be healthy (30-60 seconds)
docker-compose ps

# Run migrations
docker-compose exec clickhouse clickhouse-client --database=observer --queries-file=/docker-entrypoint-initdb.d/001_initial_schema.sql
docker-compose exec clickhouse clickhouse-client --database=observer --queries-file=/docker-entrypoint-initdb.d/002_materialized_views.sql
```

## Quick Start (Linux/Mac)

```bash
cd /path/to/Observr
chmod +x scripts/start-platform.sh
./scripts/start-platform.sh
```

## Access the Platform

Once running, access:

- **📊 Dashboard**: http://localhost:3000
- **🔌 Ingestion API**: http://localhost:8080
- **📈 Query API**: http://localhost:8081
- **💾 ClickHouse UI**: http://localhost:8123/play

## Test with Sample Data

### Send a test metric:

```powershell
# PowerShell
$body = @{
    service = "test-service"
    environment = "development"
    timestamp = [DateTimeOffset]::UtcNow.ToUnixTimeNanoseconds()
    latency_ms = 42.5
    http = @{
        method = "GET"
        route = "/api/users/:id"
        status_code = 200
    }
    error = @{
        is_error = $false
    }
} | ConvertTo-Json

Invoke-RestMethod -Uri "http://localhost:8080/api/v1/ingest" `
    -Method POST `
    -Headers @{"Content-Type"="application/json"; "X-Observer-API-Key"="dev_api_key_insecure_change_in_production"} `
    -Body $body
```

```bash
# Bash
curl -X POST http://localhost:8080/api/v1/ingest \
  -H "Content-Type: application/json" \
  -H "X-Observer-API-Key: dev_api_key_insecure_change_in_production" \
  -d '{
    "service": "test-service",
    "environment": "development",
    "timestamp": '$(date +%s%N)',
    "latency_ms": 42.5,
    "http": {
      "method": "GET",
      "route": "/api/users/:id",
      "status_code": 200
    },
    "error": {
      "is_error": false
    }
  }'
```

## Generate Load for Testing

Use the included load test script to generate realistic traffic:

```powershell
# Windows
.\scripts\generate-test-data.ps1

# Linux/Mac
./scripts/generate-test-data.sh
```

This will send 1000 requests with:
- Multiple services (user-service, order-service, payment-service)
- Different HTTP methods (GET, POST, PUT, DELETE)
- Varied latencies (20-500ms)
- Random errors (~5% error rate)
- Different routes

## View the Data

1. **Dashboard**: Go to http://localhost:3000
   - Overview tab shows global metrics
   - Services tab shows per-service breakdown
   - Routes tab shows per-route metrics
   - Slow APIs tab shows slowest endpoints

2. **ClickHouse Query**:
   ```bash
   docker-compose exec clickhouse clickhouse-client --database=observer
   ```
   ```sql
   SELECT 
       service,
       count() as requests,
       avg(latency_ms) as avg_latency,
       quantile(0.95)(latency_ms) as p95_latency
   FROM api_metrics_raw
   GROUP BY service;
   ```

## Useful Commands

```powershell
# View logs
docker-compose logs -f                    # All services
docker-compose logs -f ingestion-service  # Ingestion only
docker-compose logs -f worker-service     # Worker only
docker-compose logs -f query-service      # Query API only
docker-compose logs -f frontend           # Frontend only

# Check service status
docker-compose ps

# Restart a service
docker-compose restart ingestion-service

# Stop everything
docker-compose down

# Stop and remove all data
docker-compose down -v

# Rebuild a specific service
docker-compose up -d --build frontend
```

## Troubleshooting

### Services won't start
```powershell
# Check Docker is running
docker info

# Check available ports
netstat -an | findstr "3000 8080 8081"
```

### No data in dashboard
1. Check services are running: `docker-compose ps`
2. Send test data (see above)
3. Check worker logs: `docker-compose logs worker-service`
4. Query ClickHouse directly:
   ```bash
   docker-compose exec clickhouse clickhouse-client --query "SELECT count() FROM observer.api_metrics_raw"
   ```

### Frontend shows errors
```powershell
# Rebuild frontend
docker-compose up -d --build frontend

# Check frontend logs
docker-compose logs frontend

# Check query service is accessible
curl http://localhost:8081/api/overview?start=0&end=9999999999
```

### ClickHouse migrations failed
```bash
# Run migrations manually
docker-compose exec clickhouse clickhouse-client --database=observer --queries-file=/docker-entrypoint-initdb.d/001_initial_schema.sql
docker-compose exec clickhouse clickhouse-client --database=observer --queries-file=/docker-entrypoint-initdb.d/002_materialized_views.sql
```

## Architecture

```
┌──────────────┐
│ Your App     │ ──> Uses Observer SDK
│ (Go/Node/Py) │
└──────┬───────┘
       │ HTTP POST
       ▼
┌──────────────────┐
│ Ingestion Service│ ──> Validates, sanitizes
│   (Port 8080)    │
└──────┬───────────┘
       │ Redis Stream
       ▼
┌──────────────────┐
│  Worker Service  │ ──> Batches events
└──────┬───────────┘
       │ Batch INSERT
       ▼
┌──────────────────┐
│   ClickHouse     │ ──> Stores & aggregates
│   (Port 8123)    │
└──────┬───────────┘
       │ SELECT queries
       ▼
┌──────────────────┐
│  Query Service   │ ──> Dashboard API
│   (Port 8081)    │
└──────┬───────────┘
       │ HTTP
       ▼
┌──────────────────┐
│   Frontend       │ ──> React Dashboard
│   (Port 3000)    │
└──────────────────┘
```

## Next Steps

1. **Instrument your app**: Use one of the SDKs
   - Go: `agents/go-sdk/`
   - Node.js: `agents/nodejs-sdk/`
   - Python: `agents/python-sdk/`

2. **Configure for production**:
   - Change API keys
   - Set up persistent volumes
   - Configure resource limits
   - Enable HTTPS

3. **Scale up**:
   - Add more worker instances
   - Use external ClickHouse cluster
   - Use Redis Cluster

## Resources

- **Project Docs**: `/docs`
- **API Docs**: Each service has its own README
- **SDK Examples**: `/agents/*/examples`

## Support

Having issues? Check:
1. Docker Desktop is running
2. All ports are available
3. Migrations completed successfully
4. Services show "healthy" status
