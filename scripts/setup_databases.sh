#!/bin/bash

# setup_databases.sh
# Usage: ./setup_databases.sh
# Environment variables:
#   POSTGRES_URL: "postgres://user:pass@host:5432/dbname"
#   CLICKHOUSE_URL: "tcp://host:9000" (or host for client)
#   CLICKHOUSE_USER: user
#   CLICKHOUSE_PASSWORD: password

set -e

echo "Starting Database Setup..."

# Default values if env vars are not set
PG_HOST=${PG_HOST:-"localhost"}
PG_PORT=${PG_PORT:-"5432"}
PG_USER=${PG_USER:-"observer"}
PG_DB=${PG_DB:-"observer_auth"}
# Assumes .pgpass or trust auth if PGPASSWORD not set, but we can try to use it if provided
# export PGPASSWORD=${PG_PASSWORD:-"observer123"}

CH_HOST=${CH_HOST:-"localhost"}
CH_PORT=${CH_PORT:-"9000"}
CH_USER=${CH_USER:-"observer"}
CH_PASSWORD=${CH_PASSWORD:-"observer123"}
CH_DB=${CH_DB:-"observer"}

# 1. PostgreSQL Setup
echo "------------------------------------------------"
echo "Initializing PostgreSQL ($PG_HOST:$PG_PORT/$PG_DB)..."
echo "------------------------------------------------"

# Determine script directory to find migrations relative to this script
SCRIPT_DIR="$( cd "$( dirname "${BASH_SOURCE[0]}" )" && pwd )"
PROJECT_ROOT="$SCRIPT_DIR/.."
PG_MIGRATIONS="$PROJECT_ROOT/backend/migrations/postgres"

if ! command -v psql &> /dev/null; then
    echo "Error: psql is not installed or not in PATH."
    exit 1
fi

# Iterate over SQL files in order
# Note: This simple sort assumes filenames are numbered (001, 002, etc.)
for file in $(ls "$PG_MIGRATIONS"/*.sql | sort); do
    echo "Applying $file..."
    psql -h "$PG_HOST" -p "$PG_PORT" -U "$PG_USER" -d "$PG_DB" -f "$file"
done

echo "✅ PostgreSQL initialization complete."


# 2. ClickHouse Setup
echo ""
echo "------------------------------------------------"
echo "Initializing ClickHouse ($CH_HOST)..."
echo "------------------------------------------------"

CH_MIGRATIONS="$PROJECT_ROOT/backend/migrations/clickhouse"

if ! command -v clickhouse-client &> /dev/null; then
    echo "Warning: clickhouse-client is not installed. Skipping ClickHouse setup."
    # We don't exit here because user might only want PG setup or might be running this where CH isn't accessible via CLI
else
    # Create Database if not exists
    echo "Creating database if not exists..."
    clickhouse-client --host "$CH_HOST" --port "$CH_PORT" --user "$CH_USER" --password "$CH_PASSWORD" --query "CREATE DATABASE IF NOT EXISTS $CH_DB"

    # Iterate over SQL files
    for file in $(ls "$CH_MIGRATIONS"/*.sql | sort); do
        echo "Applying $file..."
        # ClickHouse migrations might need splitting if they contain multiple statements, 
        # generally -n (multiquery) handles it.
        clickhouse-client --host "$CH_HOST" --port "$CH_PORT" --user "$CH_USER" --password "$CH_PASSWORD" --database "$CH_DB" --multiquery < "$file"
    done
    echo "✅ ClickHouse initialization complete."
fi

# 3. Redis Setup (Information only)
echo ""
echo "------------------------------------------------"
echo "Redis Setup"
echo "------------------------------------------------"
echo "Redis does not require schema initialization."
echo "Ensure Redis is running and accessible by the services."

echo ""
echo "🎉 All database setup steps finished."
