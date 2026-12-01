#!/usr/bin/env bash
# End-to-end smoke test for the Observr platform (Docker Compose or local stack).
# Verifies health checks, auth/RBAC, multi-tenant isolation, ingestion -> worker -> ClickHouse
# pipeline, Nginx frontend proxy, and alert-service CRUD.

set -euo pipefail

INGEST_URL="${INGEST_URL:-http://localhost:8080}"
QUERY_URL="${QUERY_URL:-http://localhost:8081}"
ALERT_URL="${ALERT_URL:-http://localhost:8082}"
FRONTEND_URL="${FRONTEND_URL:-http://localhost:3000}"

RUN_ID="$(date +%s)-$RANDOM"
ORG_A_EMAIL="smoke-a-${RUN_ID}@observr.test"
ORG_B_EMAIL="smoke-b-${RUN_ID}@observr.test"
PASS="SmokePass123!"

log() { echo "[SMOKE] $*"; }
fail() { echo "[SMOKE FAIL] $*" >&2; exit 1; }

wait_for_http() {
    local url="$1"
    local name="$2"
    for i in $(seq 1 30); do
        if curl -fsS "$url" >/dev/null 2>&1; then
            log "$name healthy ($url)"
            return 0
        fi
        sleep 2
    done
    fail "$name did not become healthy at $url"
}

json_get() {
    python3 -c "import json,sys; d=json.load(sys.stdin); print(eval('d'+sys.argv[1]))" "$1"
}

log "1. Checking service health endpoints..."
wait_for_http "$INGEST_URL/health" "ingestion-service"
wait_for_http "$QUERY_URL/health" "query-service"
wait_for_http "$ALERT_URL/health" "alert-service"
wait_for_http "$FRONTEND_URL" "frontend"

log "2. Registering Org A and Org B..."
REG_A=$(curl -fsS -X POST "$QUERY_URL/api/v1/auth/register" \
    -H "Content-Type: application/json" \
    -d "{\"org_name\":\"Smoke Org A ${RUN_ID}\",\"email\":\"${ORG_A_EMAIL}\",\"password\":\"${PASS}\",\"full_name\":\"Smoke Admin A\",\"tier\":\"premium\"}")

TOKEN_A=$(printf '%s' "$REG_A" | python3 -c "import json,sys; print(json.load(sys.stdin)['token'])")
API_KEY_A=$(printf '%s' "$REG_A" | python3 -c "import json,sys; print(json.load(sys.stdin)['user']['organization']['api_key'])")
TIER_A=$(printf '%s' "$REG_A" | python3 -c "import json,sys; print(json.load(sys.stdin)['user']['organization']['tier'])")

if [ "$TIER_A" != "basic" ]; then
    fail "Expected self-registered tier to be forced to 'basic', got '$TIER_A'"
fi

REG_B=$(curl -fsS -X POST "$QUERY_URL/api/v1/auth/register" \
    -H "Content-Type: application/json" \
    -d "{\"org_name\":\"Smoke Org B ${RUN_ID}\",\"email\":\"${ORG_B_EMAIL}\",\"password\":\"${PASS}\",\"full_name\":\"Smoke Admin B\"}")
TOKEN_B=$(printf '%s' "$REG_B" | python3 -c "import json,sys; print(json.load(sys.stdin)['token'])")

log "3. Verifying RBAC protection on system roles..."
STATUS_SYS=$(curl -s -o /dev/null -w "%{http_code}" -X PUT "$QUERY_URL/api/v1/roles/1/permissions" \
    -H "Authorization: Bearer $TOKEN_A" \
    -H "Content-Type: application/json" \
    -d '{"permission_ids":[1]}')
if [ "$STATUS_SYS" != "403" ]; then
    fail "Expected 403 when mutating system role permissions, got $STATUS_SYS"
fi

log "4. Testing ingestion validation and API key auth..."
STATUS_BAD_KEY=$(curl -s -o /dev/null -w "%{http_code}" -X POST "$INGEST_URL/api/v1/ingest" \
    -H "Content-Type: application/json" \
    -H "X-Observer-API-Key: invalid_key" \
    -d '{"service":"smoke-svc","environment":"production","timestamp":1700000000000000000,"latency_ms":10,"http":{"method":"GET","route":"/health","status_code":200}}')
if [ "$STATUS_BAD_KEY" != "401" ]; then
    fail "Expected 401 for invalid API key, got $STATUS_BAD_KEY"
fi

NOW_NS=$(python3 -c "import time; print(int(time.time() * 1_000_000_000))")
for route in "/api/orders/:id" "/api/orders/:id" "/api/users/:id"; do
    STATUS_OK=$(curl -s -o /dev/null -w "%{http_code}" -X POST "$INGEST_URL/api/v1/ingest" \
        -H "Content-Type: application/json" \
        -H "X-Observer-API-Key: $API_KEY_A" \
        -d "{\"service\":\"smoke-api\",\"environment\":\"production\",\"timestamp\":${NOW_NS},\"latency_ms\":42.5,\"http\":{\"method\":\"GET\",\"route\":\"${route}\",\"status_code\":200},\"error\":{\"is_error\":false}}")
    if [ "$STATUS_OK" != "202" ]; then
        fail "Expected 202 Accepted from ingestion, got $STATUS_OK"
    fi
done

log "5. Waiting for Worker -> ClickHouse -> Query pipeline (via Frontend proxy)..."
FOUND=0
for i in $(seq 1 30); do
    OVERVIEW_A=$(curl -fsS "$FRONTEND_URL/api/overview" -H "Authorization: Bearer $TOKEN_A" || true)
    TOTAL_A=$(printf '%s' "$OVERVIEW_A" | python3 -c "import json,sys; d=json.load(sys.stdin); print(d.get('data',{}).get('total_requests',0))" 2>/dev/null || echo 0)
    if [ "$TOTAL_A" -ge 3 ]; then
        FOUND=1
        break
    fi
    sleep 2
done
if [ "$FOUND" -ne 1 ]; then
    fail "Metrics did not appear in ClickHouse/Query Service within 60s"
fi
log "Pipeline verified: Org A total_requests=$TOTAL_A"

log "6. Verifying Org B isolation and zero-data JSON safety..."
OVERVIEW_B=$(curl -fsS "$QUERY_URL/api/overview" -H "Authorization: Bearer $TOKEN_B")
TOTAL_B=$(printf '%s' "$OVERVIEW_B" | python3 -c "import json,sys; d=json.load(sys.stdin); print(d['data']['total_requests'])")
if [ "$TOTAL_B" != "0" ]; then
    fail "Multi-tenant isolation failed: Org B saw total_requests=$TOTAL_B"
fi

log "7. Verifying authenticated & isolated Alert Service CRUD..."
ALERT_CREATE=$(curl -fsS -X POST "$FRONTEND_URL/api/v1/alerts" \
    -H "Authorization: Bearer $TOKEN_A" \
    -H "Content-Type: application/json" \
    -d "{\"name\":\"Smoke Latency\",\"query\":\"LATENCY_HIGH\",\"threshold\":500,\"duration\":\"5m\",\"email\":\"${ORG_A_EMAIL}\"}")
ALERT_ID=$(printf '%s' "$ALERT_CREATE" | python3 -c "import json,sys; print(json.load(sys.stdin)['id'])")

ALERTS_B=$(curl -fsS "$FRONTEND_URL/api/v1/alerts" -H "Authorization: Bearer $TOKEN_B")
COUNT_B=$(printf '%s' "$ALERTS_B" | python3 -c "import json,sys; print(len(json.load(sys.stdin)))")
if [ "$COUNT_B" != "0" ]; then
    fail "Alert isolation failed: Org B saw $COUNT_B alerts"
fi

curl -fsS -X DELETE "$FRONTEND_URL/api/v1/alerts/$ALERT_ID" -H "Authorization: Bearer $TOKEN_A" >/dev/null
log "All smoke tests passed!"
