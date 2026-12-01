#!/usr/bin/env bash
# Observer Platform - Development Environment Setup
# Delegates to preflight checks, env initialization, simple infra compose, and DB setup.

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
cd "$PROJECT_ROOT"

echo "=== Observer Platform - Development Setup ==="

chmod +x scripts/*.sh

MODE=dev ./scripts/preflight-check.sh
./scripts/init-env.sh

mkdir -p data/clickhouse data/redis backups

echo "Starting infrastructure services (ClickHouse, Redis, PostgreSQL)..."
if docker compose version >/dev/null 2>&1; then
    docker compose -f docker-compose.simple.yml up -d
else
    docker-compose -f docker-compose.simple.yml up -d
fi

echo "Waiting for infrastructure health..."
for svc in observer-clickhouse observer-redis observer-postgres; do
    for i in $(seq 1 30); do
        status=$(docker inspect --format='{{if .State.Health}}{{.State.Health.Status}}{{else}}{{.State.Status}}{{end}}' "$svc" 2>/dev/null || echo "missing")
        if [ "$status" = "healthy" ]; then
            echo "  [OK] $svc is healthy"
            break
        fi
        [ "$i" -eq 30 ] && { echo "Timed out waiting for $svc" >&2; exit 1; }
        sleep 2
    done
done

./scripts/setup_databases.sh

echo ""
echo "Development infrastructure is ready!"
echo "See documentation/SIMPLE_SETUP.md to run backend services and frontend locally."
