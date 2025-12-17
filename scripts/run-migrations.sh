#!/bin/bash

# Observer Platform - ClickHouse Migration Runner
# Executes all SQL migration files in order

set -e

# Configuration
CLICKHOUSE_HOST="${CLICKHOUSE_HOST:-localhost}"
CLICKHOUSE_PORT="${CLICKHOUSE_PORT:-8123}"
CLICKHOUSE_USER="${CLICKHOUSE_USER:-observer}"
CLICKHOUSE_PASSWORD="${CLICKHOUSE_PASSWORD:-observer123}"
MIGRATIONS_DIR="$(dirname "$0")/../backend/migrations/clickhouse"

echo "🚀 Observer ClickHouse Migration Runner"
echo "========================================"
echo "Host: $CLICKHOUSE_HOST:$CLICKHOUSE_PORT"
echo "User: $CLICKHOUSE_USER"
echo ""

# Wait for ClickHouse to be ready
echo "⏳ Waiting for ClickHouse to be ready..."
MAX_RETRIES=30
RETRY_COUNT=0

until curl -s "http://$CLICKHOUSE_HOST:$CLICKHOUSE_PORT/ping" > /dev/null; do
    RETRY_COUNT=$((RETRY_COUNT + 1))
    if [ $RETRY_COUNT -ge $MAX_RETRIES ]; then
        echo "❌ ClickHouse is not ready after $MAX_RETRIES attempts"
        exit 1
    fi
    echo "   Attempt $RETRY_COUNT/$MAX_RETRIES..."
    sleep 2
done

echo "✅ ClickHouse is ready!"
echo ""

# Run migrations
echo "📦 Running migrations..."
for migration_file in "$MIGRATIONS_DIR"/*.sql; do
    if [ -f "$migration_file" ]; then
        filename=$(basename "$migration_file")
        echo "   Executing: $filename"
        
        cat "$migration_file" | curl -s \
            "http://$CLICKHOUSE_HOST:$CLICKHOUSE_PORT/?user=$CLICKHOUSE_USER&password=$CLICKHOUSE_PASSWORD" \
            --data-binary @- > /dev/null
        
        if [ $? -eq 0 ]; then
            echo "   ✅ $filename completed"
        else
            echo "   ❌ $filename failed"
            exit 1
        fi
    fi
done

echo ""
echo "🎉 All migrations completed successfully!"
echo ""

# Verify schema
echo "📊 Verifying schema..."
TABLES=$(curl -s "http://$CLICKHOUSE_HOST:$CLICKHOUSE_PORT/?user=$CLICKHOUSE_USER&password=$CLICKHOUSE_PASSWORD&query=SHOW+TABLES+FROM+observer")

echo "Created tables:"
echo "$TABLES" | while read -r table; do
    echo "   ✓ $table"
done

echo ""
echo "✨ Migration complete!"
