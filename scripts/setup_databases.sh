#!/bin/bash
# Automated idempotent database initialization for PostgreSQL & ClickHouse.
# Loads .env if present and runs all migrations in sorted order.

set -euo pipefail

SCRIPT_DIR="$( cd "$( dirname "${BASH_SOURCE[0]}" )" && pwd )"
PROJECT_ROOT="$SCRIPT_DIR/.."

if [ -f "$PROJECT_ROOT/.env" ]; then
    set -a
    # shellcheck disable=SC1091
    source "$PROJECT_ROOT/.env"
    set +a
fi

PG_HOST="${POSTGRES_HOST:-localhost}"
PG_PORT="${POSTGRES_PORT:-5432}"
PG_USER="${POSTGRES_USER:-observer}"
PG_PASSWORD="${POSTGRES_PASSWORD:-observer123}"
PG_DB="${POSTGRES_DB:-observer_auth}"

CH_HOST="${CLICKHOUSE_HOST:-localhost}"
CH_HTTP_PORT="${CLICKHOUSE_HTTP_PORT:-8123}"
CH_NATIVE_PORT="${CLICKHOUSE_NATIVE_PORT:-9000}"
CH_USER="${CLICKHOUSE_USER:-observer}"
CH_PASSWORD="${CLICKHOUSE_PASSWORD:-observer123}"
CH_DB="${CLICKHOUSE_DATABASE:-observer}"

PG_MIGRATIONS="$PROJECT_ROOT/backend/migrations/postgres"
CH_MIGRATIONS="$PROJECT_ROOT/backend/migrations/clickhouse"

echo "=== Observr Automated Database Setup ==="

# 1. PostgreSQL
if command -v psql >/dev/null 2>&1; then
    echo "[Postgres] Ensuring database '$PG_DB' exists on $PG_HOST:$PG_PORT..."
    if ! PGPASSWORD="$PG_PASSWORD" psql -h "$PG_HOST" -p "$PG_PORT" -U "$PG_USER" -lqt | cut -d \| -f 1 | grep -qw "$PG_DB"; then
        PGPASSWORD="$PG_PASSWORD" createdb -h "$PG_HOST" -p "$PG_PORT" -U "$PG_USER" "$PG_DB"
    fi
    for file in "$PG_MIGRATIONS"/*.sql; do
        echo "[Postgres] Applying $(basename "$file")..."
        PGPASSWORD="$PG_PASSWORD" psql -v ON_ERROR_STOP=1 -h "$PG_HOST" -p "$PG_PORT" -U "$PG_USER" -d "$PG_DB" -f "$file" >/dev/null
    done
    echo "[Postgres] Migrations complete."
elif docker ps --format '{{.Names}}' 2>/dev/null | grep -q "^observer-postgres$"; then
    echo "[Postgres] Running migrations inside observer-postgres container..."
    for file in "$PG_MIGRATIONS"/*.sql; do
        echo "[Postgres] Applying $(basename "$file")..."
        docker exec -i observer-postgres psql -v ON_ERROR_STOP=1 -U "$PG_USER" -d "$PG_DB" < "$file" >/dev/null
    done
    echo "[Postgres] Migrations complete."
else
    echo "[Postgres] Skipped: neither 'psql' nor running 'observer-postgres' container found."
fi

# 2. ClickHouse
if command -v clickhouse-client >/dev/null 2>&1; then
    echo "[ClickHouse] Ensuring database '$CH_DB' exists on $CH_HOST:$CH_NATIVE_PORT..."
    clickhouse-client --host "$CH_HOST" --port "$CH_NATIVE_PORT" --user "$CH_USER" --password "$CH_PASSWORD" --query "CREATE DATABASE IF NOT EXISTS $CH_DB"
    for file in "$CH_MIGRATIONS"/*.sql; do
        echo "[ClickHouse] Applying $(basename "$file")..."
        clickhouse-client --host "$CH_HOST" --port "$CH_NATIVE_PORT" --user "$CH_USER" --password "$CH_PASSWORD" --database "$CH_DB" --multiquery < "$file"
    done
    echo "[ClickHouse] Migrations complete."
elif docker ps --format '{{.Names}}' 2>/dev/null | grep -q "^observer-clickhouse$"; then
    echo "[ClickHouse] Running migrations inside observer-clickhouse container..."
    docker exec observer-clickhouse clickhouse-client --user "$CH_USER" --password "$CH_PASSWORD" --query "CREATE DATABASE IF NOT EXISTS $CH_DB"
    for file in "$CH_MIGRATIONS"/*.sql; do
        echo "[ClickHouse] Applying $(basename "$file")..."
        docker exec -i observer-clickhouse clickhouse-client --user "$CH_USER" --password "$CH_PASSWORD" --database "$CH_DB" --multiquery < "$file"
    done
    echo "[ClickHouse] Migrations complete."
else
    echo "[ClickHouse] Skipped: neither 'clickhouse-client' nor running 'observer-clickhouse' container found."
fi

echo "=== Database Setup Finished ==="
