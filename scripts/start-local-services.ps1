# Script to start all backend services in separate windows
Write-Host "Starting Observer Backend Services..." -ForegroundColor Cyan

$root = Split-Path -Parent $PSScriptRoot
$ingestionPath = Join-Path $root "backend\ingestion-service"
$workerPath = Join-Path $root "backend\worker-service"
$queryPath = Join-Path $root "backend\query-service"

# Start Ingestion Service
Write-Host "Starting Ingestion Service..." -ForegroundColor Yellow
Start-Process powershell -ArgumentList "-NoExit", "-Command", "cd '$ingestionPath'; `$env:SERVER_PORT='8080'; `$env:REDIS_URL='redis://localhost:6379'; `$env:REDIS_STREAM_NAME='observer_telemetry'; `$env:LOG_LEVEL='info'; Write-Host 'Ingestion Service running on port 8080' -ForegroundColor Green; .\ingestion-service.exe"

# Start Worker Service
Write-Host "Starting Worker Service..." -ForegroundColor Yellow
Start-Process powershell -ArgumentList "-NoExit", "-Command", "cd '$workerPath'; `$env:REDIS_URL='redis://localhost:6379'; `$env:REDIS_STREAM_NAME='observer_telemetry'; `$env:REDIS_CONSUMER_GROUP='observer_workers'; `$env:CLICKHOUSE_URL='localhost:9000'; `$env:CLICKHOUSE_DATABASE='observer'; `$env:CLICKHOUSE_USER='observer'; `$env:CLICKHOUSE_PASSWORD='observer123'; `$env:BATCH_SIZE='1000'; `$env:FLUSH_INTERVAL_MS='1000'; `$env:WORKER_COUNT='4'; `$env:LOG_LEVEL='info'; Write-Host 'Worker Service running' -ForegroundColor Green; .\worker-service.exe"

# Start Query Service
Write-Host "Starting Query Service..." -ForegroundColor Yellow
Start-Process powershell -ArgumentList "-NoExit", "-Command", "cd '$queryPath'; `$env:SERVER_PORT='8081'; `$env:CLICKHOUSE_URL='localhost:9000'; `$env:CLICKHOUSE_DATABASE='observer'; `$env:CLICKHOUSE_USER='observer'; `$env:CLICKHOUSE_PASSWORD='observer123'; `$env:LOG_LEVEL='info'; Write-Host 'Query Service running on port 8081' -ForegroundColor Green; .\query-service.exe"

Write-Host "All services started in new windows!" -ForegroundColor Green
Write-Host "Run npm run dev in frontend directory to start the dashboard." -ForegroundColor White
