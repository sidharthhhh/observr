#!/usr/bin/env bash
# Backs up PostgreSQL, Alert SQLite DB, and ClickHouse metadata/schema.
# Retention: removes backup directories older than RETENTION_DAYS (default: 7).

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

if [ -f "$PROJECT_ROOT/.env" ]; then
    set -a
    # shellcheck disable=SC1091
    source "$PROJECT_ROOT/.env"
    set +a
fi

BACKUP_ROOT="${BACKUP_ROOT:-$PROJECT_ROOT/backups}"
RETENTION_DAYS="${RETENTION_DAYS:-7}"
TIMESTAMP="$(date +%Y%m%d_%H%M%S)"
BACKUP_DIR="$BACKUP_ROOT/$TIMESTAMP"

PG_USER="${POSTGRES_USER:-observer}"
PG_DB="${POSTGRES_DB:-observer_auth}"
CH_USER="${CLICKHOUSE_USER:-observer}"
CH_PASS="${CLICKHOUSE_PASSWORD:-observer123}"
CH_DB="${CLICKHOUSE_DATABASE:-observer}"

mkdir -p "$BACKUP_DIR"

echo "=== Observr Backup ($TIMESTAMP) ==="

if docker ps --format '{{.Names}}' | grep -q '^observer-postgres$'; then
    echo "[Backup] Dumping PostgreSQL ($PG_DB)..."
    docker exec observer-postgres pg_dump -U "$PG_USER" "$PG_DB" | gzip > "$BACKUP_DIR/postgres_${PG_DB}.sql.gz"
else
    echo "[Backup] Warning: observer-postgres container is not running; skipped Postgres dump." >&2
fi

if docker ps --format '{{.Names}}' | grep -q '^observer-alerts$'; then
    echo "[Backup] Copying Alert Service SQLite DB..."
    docker cp observer-alerts:/data/alerts.db "$BACKUP_DIR/alerts.db" 2>/dev/null || echo "[Backup] No alerts.db found yet."
fi

if docker ps --format '{{.Names}}' | grep -q '^observer-clickhouse$'; then
    echo "[Backup] Exporting ClickHouse table DDLs and recent metrics (JSONEachRow.gz)..."
    docker exec observer-clickhouse clickhouse-client --user "$CH_USER" --password "$CH_PASS" \
        --database "$CH_DB" --query "SHOW CREATE TABLE api_metrics_raw" > "$BACKUP_DIR/clickhouse_schema.sql" || true
    docker exec observer-clickhouse clickhouse-client --user "$CH_USER" --password "$CH_PASS" \
        --database "$CH_DB" --query "SELECT * FROM api_metrics_raw FORMAT JSONEachRow" | gzip > "$BACKUP_DIR/clickhouse_api_metrics_raw.jsonl.gz" || true
fi

if [ "$RETENTION_DAYS" -gt 0 ]; then
    find "$BACKUP_ROOT" -mindepth 1 -maxdepth 1 -type d -mtime +"$RETENTION_DAYS" -exec rm -rf {} + 2>/dev/null || true
fi

echo "Backup saved to: $BACKUP_DIR"
