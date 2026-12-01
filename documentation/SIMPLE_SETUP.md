# 🚀 Observer Platform - Simple Local Setup Guide

This guide gets you running in **5 simple steps** without complex Docker builds!

## Prerequisites

- Docker Desktop (for ClickHouse, Redis & PostgreSQL)
- Go 1.25+ (for backend services)
- Node.js 24+ (for frontend)
- Windows PowerShell

## Step 1: Start Infrastructure (2 minutes)

Start just ClickHouse and Redis in Docker:

```powershell
cd C:\Users\Sidharth\Desktop\Observr

# Start infrastructure
docker-compose -f docker-compose.simple.yml up -d

# Wait for health checks
Start-Sleep -Seconds 10

# Verify they're running
docker-compose -f docker-compose.simple.yml ps
```

You should see both clickhouse and redis as "healthy".

## Step 2: Run Migrations (1 minute)

```powershell
# Create database
docker exec observer-clickhouse clickhouse-client --query "CREATE DATABASE IF NOT EXISTS observer"

# Run schema migration
docker exec observer-clickhouse clickhouse-client --database=observer --queries-file=/docker-entrypoint-initdb.d/001_initial_schema.sql

# Run views migration
docker exec observer-clickhouse clickhouse-client --database=observer --queries-file=/docker-entrypoint-initdb.d/002_materialized_views.sql

# Verify
docker exec observer-clickhouse clickhouse-client --database=observer --query "SHOW TABLES"
```

## Step 3: Build & Run Backend Services Locally

### 3a. Query Service (Dashboard API)

```powershell
cd backend\query-service

# Build
go build -o query-service.exe ./cmd/main.go

# Run (in new terminal)
$env:SERVER_PORT="8081"
$env:CLICKHOUSE_URL="localhost:9000"
$env:CLICKHOUSE_DATABASE="observer"
$env:CLICKHOUSE_USER="observer"
$env:CLICKHOUSE_PASSWORD="observer123"
$env:LOG_LEVEL="info"

.\query-service.exe
```

Test it works:
```powershell
curl http://localhost:8081/health
```

### 3b. Ingestion Service (Metrics API)

Open a NEW terminal:

```powershell
cd C:\Users\Sidharth\Desktop\Observr\backend\ingestion-service

# Build
go build -o ingestion-service.exe ./cmd/main.go

# Run
$env:SERVER_PORT="8080"
$env:REDIS_URL="redis://localhost:6379"
$env:REDIS_STREAM_NAME="observer_telemetry"
$env:LOG_LEVEL="info"

.\ingestion-service.exe
```

Test it works:
```powershell
curl http://localhost:8080/health
```

### 3c. Worker Service (Event Processor)

Open a NEW terminal:

```powershell
cd C:\Users\Sidharth\Desktop\Observr\backend\worker-service

# Build
go build -o worker-service.exe ./cmd/main.go

# Run
$env:REDIS_URL="redis://localhost:6379"
$env:REDIS_STREAM_NAME="observer_telemetry"
$env:REDIS_CONSUMER_GROUP="observer_workers"
$env:CLICKHOUSE_URL="localhost:9000"
$env:CLICKHOUSE_DATABASE="observer"
$env:CLICKHOUSE_USER="observer"
$env:CLICKHOUSE_PASSWORD="observer123"
$env:BATCH_SIZE="1000"
$env:FLUSH_INTERVAL_MS="1000"
$env:WORKER_COUNT="4"
$env:LOG_LEVEL="info"

.\worker-service.exe
```

## Step 4: Run Frontend (2 minutes)

Open a NEW terminal:

```powershell
cd C:\Users\Sidharth\Desktop\Observr\frontend

# Install dependencies (first time only)
npm install

# Run dev server
npm run dev
```

Frontend will be at: **http://localhost:3000**

## Step 5: Send Test Data! 🎉

```powershell
# Send a test metric
$body = @{
    service = "test-api"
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
    -Headers @{
        "Content-Type"="application/json"
        "X-Observer-API-Key"="dev_api_key_insecure_change_in_production"
    } `
    -Body $body
```

### Generate Lots of Test Data

```powershell
cd C:\Users\Sidharth\Desktop\Observr
.\scripts\generate-test-data.ps1
```

## Verify Everything Works

1. **Dashboard**: http://localhost:3000 - Should show metrics
2. **Ingestion API**: http://localhost:8080/health - Should return OK
3. **Query API**: http://localhost:8081/health - Should return OK
4. **ClickHouse**: http://localhost:8123/play - Web UI

### Query ClickHouse Directly

```powershell
docker exec -it observer-clickhouse clickhouse-client --database=observer

# Run queries
SELECT count() FROM api_metrics_raw;
SELECT service, count() as requests FROM api_metrics_raw GROUP BY service;
```

## Troubleshooting

### Backend service won't build

```powershell
# Make sure you're in the right directory
cd backend\<service-name>

# Download dependencies
go mod tidy
go mod download

# Try building again
go build ./cmd/main.go
```

### "Cannot connect to ClickHouse"

```powershell
# Check ClickHouse is running
docker ps | findstr clickhouse

# Check connection
curl http://localhost:8123/ping
```

### "Cannot connect to Redis"

```powershell
# Check Redis is running
docker ps | findstr redis

# Test connection
docker exec observer-redis redis-cli ping
```

### No data in dashboard

1. Make sure worker service is running
2. Check worker logs for errors
3. Query ClickHouse to see if data is there:
   ```bash
   docker exec observer-clickhouse clickhouse-client --database=observer --query "SELECT count() FROM api_metrics_raw"
   ```

## What's Running Where

| Component | URL | Purpose |
|-----------|-----|---------|
| Dashboard | http://localhost:3000 | React UI |
| Ingestion API | http://localhost:8080 | Receive metrics |
| Query API | http://localhost:8081 | Dashboard data |
| ClickHouse | http://localhost:8123 | Database |
| Redis | localhost:6379 | Message queue |

## Stopping Everything

```powershell
# Stop backend services: Ctrl+C in each terminal

# Stop infrastructure
docker-compose -f docker-compose.simple.yml down

# Stop and remove data
docker-compose -f docker-compose.simple.yml down -v
```

## Next Steps

Once everything works locally:
1. Try the SDK examples in `agents/*/examples/`
2. Instrument your own applications
3. Explore the dashboard features
4. Customize for production

## Why This Approach?

✅ **Simpler** - No complex Docker builds  
✅ **Faster** - Build only what you need  
✅ **Debuggable** - Easy to see logs and debug  
✅ **Flexible** - Run only what you're working on  

The full Docker setup is available in `docker-compose.yml` once you're ready!
