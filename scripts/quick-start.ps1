# Observer Platform - Quick Start Script
# This script starts the infrastructure and guides you through setup

Write-Host "🚀 Observer Platform - Simplified Setup" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan
Write-Host ""

# Check Docker
if (-not (Get-Command docker -ErrorAction SilentlyContinue)) {
    Write-Host "❌ Docker not found. Please install Docker Desktop." -ForegroundColor Red
    exit 1
}

Write-Host "✅ Docker found" -ForegroundColor Green

# Check Go
if (-not (Get-Command go -ErrorAction SilentlyContinue)) {
    Write-Host "⚠️  Go not found. You'll need Go 1.21+ to build backend services." -ForegroundColor Yellow
}
else {
    $goVersion = go version
    Write-Host "✅ $goVersion" -ForegroundColor Green
}

# Check Node
if (-not (Get-Command node -ErrorAction SilentlyContinue)) {
    Write-Host "⚠️  Node.js not found. You'll need Node.js 18+ for the frontend." -ForegroundColor Yellow
}
else {
    $nodeVersion = node --version
    Write-Host "✅ Node.js $nodeVersion" -ForegroundColor Green
}

Write-Host ""
Write-Host "Starting infrastructure (ClickHouse + Redis)..." -ForegroundColor Yellow

# Start infrastructure
docker-compose -f docker-compose.simple.yml up -d

if ($LASTEXITCODE -ne 0) {
    Write-Host "❌ Failed to start infrastructure" -ForegroundColor Red
    exit 1
}

Write-Host "⏳ Waiting for services to be healthy..." -ForegroundColor Yellow
Start-Sleep -Seconds 15

# Check if services are up
$clickhouseStatus = docker inspect observer-clickhouse --format='{{.State.Health.Status}}' 2>$null
$redisStatus = docker inspect observer-redis --format='{{.State.Health.Status}}' 2>$null

if ($clickhouseStatus -eq "healthy") {
    Write-Host "✅ ClickHouse is healthy" -ForegroundColor Green
}
else {
    Write-Host "⚠️  ClickHouse status: $clickhouseStatus" -ForegroundColor Yellow
}

if ($redisStatus -eq "healthy") {
    Write-Host "✅ Redis is healthy" -ForegroundColor Green
}
else {
    Write-Host "⚠️  Redis status: $redisStatus" -ForegroundColor Yellow
}

Write-Host ""
Write-Host "Running database migrations..." -ForegroundColor Yellow

# Create database
docker exec observer-clickhouse clickhouse-client --query "CREATE DATABASE IF NOT EXISTS observer" 2>$null

# Run migrations
docker exec observer-clickhouse clickhouse-client --database=observer --queries-file=/docker-entrypoint-initdb.d/001_initial_schema.sql 2>$null
docker exec observer-clickhouse clickhouse-client --database=observer --queries-file=/docker-entrypoint-initdb.d/002_materialized_views.sql 2>$null

# Verify tables
$tables = docker exec observer-clickhouse clickhouse-client --database=observer --query "SHOW TABLES" 2>$null
if ($tables) {
    Write-Host "✅ Database tables created successfully" -ForegroundColor Green
}
else {
    Write-Host "⚠️  Could not verify tables" -ForegroundColor Yellow
}

Write-Host ""
Write-Host "========================================" -ForegroundColor Cyan
Write-Host "✅ Infrastructure Ready!" -ForegroundColor Green
Write-Host "========================================" -ForegroundColor Cyan
Write-Host ""
Write-Host "📊 ClickHouse: http://localhost:8123/play" -ForegroundColor White
Write-Host "🔴 Redis: localhost:6379" -ForegroundColor White
Write-Host ""
Write-Host "Next Steps:" -ForegroundColor Yellow
Write-Host "1. Open documentation/SIMPLE_SETUP.md for detailed instructions" -ForegroundColor White
Write-Host "2. Build and run backend services (see Step 3)" -ForegroundColor White
Write-Host "3. Run frontend (see Step 4)" -ForegroundColor White
Write-Host "4. Send test data (see Step 5)" -ForegroundColor White
Write-Host ""
Write-Host "Quick commands:" -ForegroundColor Yellow
Write-Host "  View logs:  docker-compose -f docker-compose.simple.yml logs -f" -ForegroundColor Gray
Write-Host "  Stop all:   docker-compose -f docker-compose.simple.yml down" -ForegroundColor Gray
Write-Host ""
