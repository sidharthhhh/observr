#!/bin/bash
# Database initialization script for Observr RBAC
# Creates the PostgreSQL database (if needed) and runs all migrations idempotently

set -e

POSTGRES_HOST=${POSTGRES_HOST:-"localhost"}
POSTGRES_PORT=${POSTGRES_PORT:-"5432"}
POSTGRES_USER=${POSTGRES_USER:-"observer"}
POSTGRES_PASSWORD=${POSTGRES_PASSWORD:-"observer123"}
POSTGRES_DB=${POSTGRES_DB:-"observer_auth"}
SCRIPT_DIR="$( cd "$( dirname "${BASH_SOURCE[0]}" )" && pwd )"

echo "Initializing Observr PostgreSQL database ($POSTGRES_DB)..."

if PGPASSWORD="$POSTGRES_PASSWORD" psql -h "$POSTGRES_HOST" -p "$POSTGRES_PORT" -U "$POSTGRES_USER" -lqt | cut -d \| -f 1 | grep -qw "$POSTGRES_DB"; then
    echo "Database '$POSTGRES_DB' already exists"
else
    echo "Creating database '$POSTGRES_DB'..."
    PGPASSWORD="$POSTGRES_PASSWORD" createdb -h "$POSTGRES_HOST" -p "$POSTGRES_PORT" -U "$POSTGRES_USER" "$POSTGRES_DB"
fi

for migration in "$SCRIPT_DIR"/migrations/*.sql; do
    if [ -f "$migration" ]; then
        echo "Applying $(basename "$migration")..."
        PGPASSWORD="$POSTGRES_PASSWORD" psql -v ON_ERROR_STOP=1 -h "$POSTGRES_HOST" -p "$POSTGRES_PORT" -U "$POSTGRES_USER" -d "$POSTGRES_DB" -f "$migration"
    fi
done

echo "Database initialization complete!"
