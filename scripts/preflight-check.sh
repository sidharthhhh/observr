#!/usr/bin/env bash
# Preflight environment, dependency, resource, and configuration checker for Observr.
# Usage:
#   ./scripts/preflight-check.sh            # Runtime/Docker mode (default)
#   MODE=dev ./scripts/preflight-check.sh   # Also checks Go, Node.js, Python toolchains
#   STRICT_ENV=1 ./scripts/preflight-check.sh # Fails if .env has default/weak secrets

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
MODE="${MODE:-prod}"
STRICT_ENV="${STRICT_ENV:-0}"

ERRORS=0
WARNINGS=0

info()  { printf '[CHECK] %s\n' "$*"; }
ok()    { printf '[ OK  ] %s\n' "$*"; }
warn()  { printf '[WARN ] %s\n' "$*"; WARNINGS=$((WARNINGS + 1)); }
err()   { printf '[FAIL ] %s\n' "$*" >&2; ERRORS=$((ERRORS + 1)); }

version_ge() {
    # Returns 0 if $1 >= $2 (semver major.minor)
    local v1="$1" v2="$2"
    printf '%s\n%s\n' "$v2" "$v1" | sort -V -C
}

info "Running Observr preflight checks (MODE=$MODE, STRICT_ENV=$STRICT_ENV)..."

# 1. Core CLI utilities
for cmd in curl openssl python3; do
    if command -v "$cmd" >/dev/null 2>&1; then
        ok "$cmd found: $(command -v "$cmd")"
    else
        err "Missing required utility: $cmd"
    fi
done

# 2. Docker & Docker Compose
if command -v docker >/dev/null 2>&1; then
    ok "docker found: $(docker --version)"
    if docker info >/dev/null 2>&1; then
        ok "Docker daemon is reachable"
    else
        err "Docker daemon is not running or current user lacks permission (run: sudo usermod -aG docker \$USER)"
    fi
else
    err "Docker is not installed. Run 'make server-bootstrap' on Linux or install Docker Engine."
fi

if docker compose version >/dev/null 2>&1; then
    ok "docker compose plugin found: $(docker compose version)"
elif command -v docker-compose >/dev/null 2>&1; then
    ok "docker-compose found: $(docker-compose --version)"
else
    err "Docker Compose is not installed (docker compose v2 plugin or docker-compose required)"
fi

# 3. Optional/dev toolchains when MODE=dev or MODE=test
if [ "$MODE" = "dev" ] || [ "$MODE" = "test" ]; then
    if command -v go >/dev/null 2>&1; then
        GO_VER=$(go version | awk '{print $3}' | sed 's/go//')
        if version_ge "$GO_VER" "1.21"; then
            ok "Go $GO_VER (>= 1.21)"
        else
            err "Go $GO_VER is too old; require >= 1.21 (1.25+ recommended)"
        fi
    else
        err "Go is required for MODE=$MODE"
    fi

    if command -v node >/dev/null 2>&1; then
        NODE_VER=$(node -v | sed 's/^v//')
        if version_ge "$NODE_VER" "20.0.0"; then
            ok "Node.js v$NODE_VER (>= 20; 24+ recommended)"
        else
            err "Node.js v$NODE_VER is too old; require >= 20 (24+ recommended)"
        fi
    else
        err "Node.js is required for MODE=$MODE"
    fi

    if command -v npm >/dev/null 2>&1; then
        ok "npm $(npm -v)"
    else
        err "npm is required for MODE=$MODE"
    fi
fi

# 4. System resources (Linux)
if [ -r /proc/meminfo ]; then
    MEM_KB=$(awk '/MemTotal/ {print $2}' /proc/meminfo)
    MEM_GB=$((MEM_KB / 1024 / 1024))
    if [ "$MEM_GB" -lt 4 ]; then
        warn "System RAM is ${MEM_GB}GB; 8GB+ recommended for ClickHouse + Postgres + Redis + Go services"
    else
        ok "System RAM: ${MEM_GB}GB"
    fi
fi

AVAIL_KB=$(df -Pk "$PROJECT_ROOT" | awk 'NR==2 {print $4}')
AVAIL_GB=$((AVAIL_KB / 1024 / 1024))
if [ "$AVAIL_GB" -lt 3 ]; then
    err "Insufficient free disk space (${AVAIL_GB}GB available, need >= 3GB)"
elif [ "$AVAIL_GB" -lt 10 ]; then
    warn "Low disk space (${AVAIL_GB}GB available; >= 20GB recommended for production)"
else
    ok "Free disk space: ${AVAIL_GB}GB"
fi

# 5. Environment file (.env) validation
ENV_FILE="$PROJECT_ROOT/.env"
if [ ! -f "$ENV_FILE" ]; then
    if [ "$STRICT_ENV" = "1" ]; then
        err ".env file is missing. Run 'make env' (or copy .env.example to .env) first."
    else
        warn ".env file not found yet (will be generated automatically by 'make env' or 'make run')."
    fi
else
    ok ".env file exists"
    set -a
    # shellcheck disable=SC1090
    source "$ENV_FILE"
    set +a

    if [ -z "${JWT_SECRET:-}" ] || [[ "${JWT_SECRET}" == *"change_this"* ]] || [[ "${JWT_SECRET}" == *"default-secret"* ]]; then
        if [ "$STRICT_ENV" = "1" ]; then
            err "JWT_SECRET in .env is missing or still uses a placeholder value"
        else
            warn "JWT_SECRET uses a placeholder value; rotate before production ('make rotate-secrets')"
        fi
    elif [ "${#JWT_SECRET}" -lt 32 ]; then
        warn "JWT_SECRET is shorter than 32 characters"
    else
        ok "JWT_SECRET configured (length ${#JWT_SECRET})"
    fi

    if [ "${POSTGRES_PASSWORD:-}" = "observer123" ] || [ "${CLICKHOUSE_PASSWORD:-}" = "observer123" ]; then
        if [ "$STRICT_ENV" = "1" ]; then
            err "Database passwords still use default 'observer123'. Rotate in .env before production."
        else
            warn "Database passwords use local default 'observer123'"
        fi
    fi

    if [ -z "${SMTP_HOST:-}" ] || [ -z "${SMTP_USER:-}" ] || [ -z "${SMTP_PASS:-}" ]; then
        warn "SMTP_* settings are empty; user invite and alert emails will be skipped/fail until configured"
    else
        ok "SMTP configuration present ($SMTP_HOST)"
    fi
fi

# 6. Check critical host port conflicts (only if not already bound by observr containers)
check_port() {
    local port="$1"
    if command -v ss >/dev/null 2>&1; then
        if ss -lnt 2>/dev/null | awk '{print $4}' | grep -qE "[:.]${port}$"; then
            if docker ps --format '{{.Names}} {{.Ports}}' 2>/dev/null | grep -q "observer-.*:${port}->"; then
                ok "Port $port is already bound by an Observr container"
            else
                warn "Port $port is already in use on the host"
            fi
        else
            ok "Port $port is free"
        fi
    fi
}

for p in "${FRONTEND_PORT:-3000}" "${INGESTION_SERVER_PORT:-8080}" "${QUERY_SERVER_PORT:-8081}" "${ALERT_SERVER_PORT:-8082}"; do
    check_port "$p"
done

echo "----------------------------------------"
if [ "$ERRORS" -gt 0 ]; then
    printf 'Preflight failed: %d error(s), %d warning(s).\n' "$ERRORS" "$WARNINGS" >&2
    exit 1
fi
printf 'Preflight passed: 0 errors, %d warning(s).\n' "$WARNINGS"
