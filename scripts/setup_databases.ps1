# Automated idempotent database initialization for PostgreSQL & ClickHouse (Windows).
$ErrorActionPreference = "Stop"

$ScriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$ProjectRoot = Resolve-Path (Join-Path $ScriptDir "..")

# Load .env if present
$EnvFile = Join-Path $ProjectRoot ".env"
if (Test-Path $EnvFile) {
    Get-Content $EnvFile | ForEach-Object {
        if ($_ -match '^\s*([^#][^=]+)=(.*)$') {
            $name = $matches[1].Trim()
            $val = $matches[2].Trim()
            if (-not (Get-Item "env:$name" -ErrorAction SilentlyContinue)) {
                Set-Item "env:$name" $val
            }
        }
    }
}

$PgUser = if ($env:POSTGRES_USER) { $env:POSTGRES_USER } else { "observer" }
$PgDb = if ($env:POSTGRES_DB) { $env:POSTGRES_DB } else { "observer_auth" }
$ChUser = if ($env:CLICKHOUSE_USER) { $env:CLICKHOUSE_USER } else { "observer" }
$ChPass = if ($env:CLICKHOUSE_PASSWORD) { $env:CLICKHOUSE_PASSWORD } else { "observer123" }
$ChDb = if ($env:CLICKHOUSE_DATABASE) { $env:CLICKHOUSE_DATABASE } else { "observer" }

$PgMigrations = Join-Path $ProjectRoot "backend\migrations\postgres"
$ChMigrations = Join-Path $ProjectRoot "backend\migrations\clickhouse"

Write-Host "=== Observr Automated Database Setup ===" -ForegroundColor Cyan

# 1. PostgreSQL via Docker container
$pgRunning = docker ps --filter "name=observer-postgres" --format "{{.Names}}" 2>$null
if ($pgRunning -contains "observer-postgres") {
    Write-Host "[Postgres] Applying migrations to observer-postgres..." -ForegroundColor Yellow
    Get-ChildItem -Path $PgMigrations -Filter "*.sql" | Sort-Object Name | ForEach-Object {
        Write-Host "  -> $($_.Name)"
        Get-Content $_.FullName -Raw | docker exec -i observer-postgres psql -v ON_ERROR_STOP=1 -U $PgUser -d $PgDb | Out-Null
    }
    Write-Host "[Postgres] Migrations complete." -ForegroundColor Green
} else {
    Write-Host "[Postgres] Container 'observer-postgres' not running; skipping." -ForegroundColor DarkYellow
}

# 2. ClickHouse via Docker container
$chRunning = docker ps --filter "name=observer-clickhouse" --format "{{.Names}}" 2>$null
if ($chRunning -contains "observer-clickhouse") {
    Write-Host "[ClickHouse] Applying migrations to observer-clickhouse..." -ForegroundColor Yellow
    docker exec observer-clickhouse clickhouse-client --user $ChUser --password $ChPass --query "CREATE DATABASE IF NOT EXISTS $ChDb"
    Get-ChildItem -Path $ChMigrations -Filter "*.sql" | Sort-Object Name | ForEach-Object {
        Write-Host "  -> $($_.Name)"
        Get-Content $_.FullName -Raw | docker exec -i observer-clickhouse clickhouse-client --user $ChUser --password $ChPass --database $ChDb --multiquery
    }
    Write-Host "[ClickHouse] Migrations complete." -ForegroundColor Green
} else {
    Write-Host "[ClickHouse] Container 'observer-clickhouse' not running; skipping." -ForegroundColor DarkYellow
}

Write-Host "=== Database Setup Finished ===" -ForegroundColor Cyan
