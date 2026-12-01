#!/usr/bin/env bash
# Restores PostgreSQL and Alert Service SQLite backups from BACKUP_DIR.
# Usage:
#   CONFIRM=1 ./scripts/db-restore.sh ./backups/20261201_100000

set -euo pipefail

BACKUP_DIR="${1:-${BACKUP_DIR:-}}"
CONFIRM="${CONFIRM:-0}"

if [ -z "$BACKUP_DIR" ] || [ ! -d "$BACKUP_DIR" ]; then
    echo "Usage: CONFIRM=1 $0 <backup-directory>" >&2
    exit 1
fi

if [ "$CONFIRM" != "1" ]; then
    echo "Refusing destructive restore without CONFIRM=1." >&2
    exit 1
fi

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
if [ -f "$PROJECT_ROOT/.env" ]; then
    set -a
    # shellcheck disable=SC1091
    source "$PROJECT_ROOT/.env"
    set +a
fi

PG_USER="${POSTGRES_USER:-observer}"
PG_DB="${POSTGRES_DB:-observer_auth}"

if [ -f "$BACKUP_DIR/postgres_${PG_DB}.sql.gz" ]; then
    echo "[Restore] Restoring PostgreSQL from $BACKUP_DIR/postgres_${PG_DB}.sql.gz..."
    gunzip -c "$BACKUP_DIR/postgres_${PG_DB}.sql.gz" | docker exec -i observer-postgres psql -v ON_ERROR_STOP=1 -U "$PG_USER" -d "$PG_DB"
    echo "[Restore] PostgreSQL restore complete."
fi

if [ -f "$BACKUP_DIR/alerts.db" ]; then
    echo "[Restore] Restoring Alert SQLite DB..."
    docker cp "$BACKUP_DIR/alerts.db" observer-alerts:/data/alerts.db
    docker restart observer-alerts
    echo "[Restore] Alert SQLite DB restore complete."
fi
