#!/usr/bin/env bash
# Initializes .env from .env.example with freshly generated cryptographic secrets.
# Safe by default: does not overwrite an existing .env unless FORCE=1.

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
ENV_FILE="$PROJECT_ROOT/.env"
TEMPLATE_FILE="$PROJECT_ROOT/.env.example"
FORCE="${FORCE:-0}"
ROTATE_ONLY="${ROTATE_ONLY:-0}"

gen_secret() {
    local bytes="$1"
    openssl rand -base64 "$bytes" | tr -d '\n' | tr '+/' '-_' | tr -d '='
}

if [ ! -f "$TEMPLATE_FILE" ]; then
    echo "Error: $TEMPLATE_FILE not found." >&2
    exit 1
fi

if [ "$ROTATE_ONLY" = "1" ] && [ -f "$ENV_FILE" ]; then
    BACKUP="$ENV_FILE.bak.$(date +%Y%m%d_%H%M%S)"
    cp "$ENV_FILE" "$BACKUP"
    chmod 600 "$BACKUP"
    NEW_JWT="$(gen_secret 48)"
    if grep -q '^JWT_SECRET=' "$ENV_FILE"; then
        sed -i.tmp "s|^JWT_SECRET=.*|JWT_SECRET=${NEW_JWT}|" "$ENV_FILE"
        rm -f "$ENV_FILE.tmp"
    else
        printf '\nJWT_SECRET=%s\n' "$NEW_JWT" >> "$ENV_FILE"
    fi
    chmod 600 "$ENV_FILE"
    echo "Rotated JWT_SECRET in .env (backup saved to $(basename "$BACKUP"))."
    echo "Restart query-service and alert-service to apply: make restart"
    exit 0
fi

if [ -f "$ENV_FILE" ] && [ "$FORCE" != "1" ]; then
    echo ".env already exists; leaving untouched (use FORCE=1 to regenerate)."
    exit 0
fi

if [ -f "$ENV_FILE" ]; then
    cp "$ENV_FILE" "$ENV_FILE.bak.$(date +%Y%m%d_%H%M%S)"
fi

JWT_SECRET_VAL="$(gen_secret 48)"
PG_PASS_VAL="$(gen_secret 24)"
CH_PASS_VAL="$(gen_secret 24)"

cp "$TEMPLATE_FILE" "$ENV_FILE"
sed -i.tmp \
    -e "s|^JWT_SECRET=.*|JWT_SECRET=${JWT_SECRET_VAL}|" \
    -e "s|^POSTGRES_PASSWORD=.*|POSTGRES_PASSWORD=${PG_PASS_VAL}|" \
    -e "s|^POSTGRES_URL=.*|POSTGRES_URL=postgres://observer:${PG_PASS_VAL}@localhost:5432/observer_auth?sslmode=disable|" \
    -e "s|^CLICKHOUSE_PASSWORD=.*|CLICKHOUSE_PASSWORD=${CH_PASS_VAL}|" \
    "$ENV_FILE"
rm -f "$ENV_FILE.tmp"

chmod 600 "$ENV_FILE"
echo "Created .env with freshly generated JWT_SECRET, POSTGRES_PASSWORD, and CLICKHOUSE_PASSWORD."
echo "Note: Review FRONTEND_URL and SMTP_* in .env before production deployment."
