# Observer Platform - Local Docker Startup Script (PowerShell)
# This script starts the entire Observer platform locally on Windows

$ErrorActionPreference = "Stop"

Write-Host "🚀 Observer Platform - Local Docker Setup" -ForegroundColor Cyan
Write-Host "==========================================" -ForegroundColor Cyan
Write-Host ""

# Check if Docker is running
try {
    docker info | Out-Null
    Write-Host "✅ Docker is running" -ForegroundColor Green
} catch {
    Write-Host "❌ Docker is not running. Please start Docker and try again." -ForegroundColor Red
    exit 1
}

Write-Host ""

# Navigate to project root
$scriptPath = Split-Path -Parent $MyInvocation.MyCommand.Path
Set-Location "$scriptPath\.."

Write-Host "📦 Building and starting services..." -ForegroundColor Yellow
Write-Host ""

# Start all services
docker-compose up -d --build

Write-Host ""
Write-Host "⏳ Waiting for services to be healthy..." -ForegroundColor Yellow
Write-Host ""

# Wait for ClickHouse
Write-Host "  Waiting for ClickHouse..." -NoNewline
do {
    Write-Host "." -NoNewline
    Start-Sleep -Seconds 2
    $result = docker-compose exec -T clickhouse clickhouse-client --query "SELECT 1" 2>$null
} until ($result -eq "1")
Write-Host " ✅ ClickHouse is ready" -ForegroundColor Green

# Wait for Redis
Write-Host "  Waiting for Redis..." -NoNewline
do {
    Write-Host "." -NoNewline
    Start-Sleep -Seconds 1
    $result = docker-compose exec -T redis redis-cli ping 2>$null
} until ($result -eq "PONG")
Write-Host " ✅ Redis is ready" -ForegroundColor Green

# Run migrations
Write-Host ""
Write-Host "🔄 Running ClickHouse migrations..." -ForegroundColor Yellow
Start-Sleep -Seconds 5  # Give ClickHouse a moment to fully initialize

# Create database and run migrations
docker-compose exec -T clickhouse clickhouse-client --query "CREATE DATABASE IF NOT EXISTS observer" 2>$null
docker-compose exec -T clickhouse clickhouse-client --database=observer --queries-file=/docker-entrypoint-initdb.d/001_initial_schema.sql 2>$null
docker-compose exec -T clickhouse clickhouse-client --database=observer --queries-file=/docker-entrypoint-initdb.d/002_materialized_views.sql 2>$null

Write-Host "✅ Migrations complete" -ForegroundColor Green
Write-Host ""
Write-Host "==========================================" -ForegroundColor Cyan
Write-Host "🎉 Observer Platform is running!" -ForegroundColor Green
Write-Host "==========================================" -ForegroundColor Cyan
Write-Host ""
Write-Host "📊 Dashboard:       http://localhost:3000" -ForegroundColor White
Write-Host "🔌 Ingestion API:   http://localhost:8080" -ForegroundColor White
Write-Host "📈 Query API:       http://localhost:8081" -ForegroundColor White
Write-Host "💾 ClickHouse:      http://localhost:8123" -ForegroundColor White
Write-Host "🔴 Redis:           localhost:6379" -ForegroundColor White
Write-Host ""
Write-Host "Logs:" -ForegroundColor Yellow
Write-Host "  docker-compose logs -f                    # All services"
Write-Host "  docker-compose logs -f ingestion-service"
Write-Host "  docker-compose logs -f worker-service"
Write-Host "  docker-compose logs -f query-service"
Write-Host "  docker-compose logs -f frontend"
Write-Host ""
Write-Host "To stop:" -ForegroundColor Yellow
Write-Host "  docker-compose down"
Write-Host ""
Write-Host "To stop and remove data:" -ForegroundColor Yellow
Write-Host "  docker-compose down -v"
Write-Host ""
