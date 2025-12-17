#!/bin/bash

# Bash Script to Generate Test Data for Observer Platform

set -e

echo "🧪 Generating Test Data for Observer Platform"
echo "============================================="
echo ""

INGEST_URL="http://localhost:8080/api/v1/ingest"
API_KEY="dev_api_key_insecure_change_in_production"

SERVICES=("user-service" "order-service" "payment-service" "notification-service")
ENVIRONMENTS=("production" "staging")
METHODS=("GET" "POST" "PUT" "DELETE")
ROUTES=(
    "/api/users/:id"
    "/api/users"
    "/api/orders/:id"
    "/api/orders"
    "/api/payments/:id"
    "/api/payments/process"
    "/api/notifications/send"
)

COUNT=1000
SUCCESS_COUNT=0
ERROR_COUNT=0

echo "Sending $COUNT test metrics..."
echo ""

for ((i=1; i<=COUNT; i++)); do
    # Random values
    SERVICE=${SERVICES[$RANDOM % ${#SERVICES[@]}]}
    ENVIRONMENT=${ENVIRONMENTS[$RANDOM % ${#ENVIRONMENTS[@]}]}
    METHOD=${METHODS[$RANDOM % ${#METHODS[@]}]}
    ROUTE=${ROUTES[$RANDOM % ${#ROUTES[@]}]}
    
    # Random latency (20-500ms, with some outliers)
    if [ $((RANDOM % 100)) -lt 10 ]; then
        LATENCY=$((500 + RANDOM % 1500))  # 10% slow requests
    else
        LATENCY=$((20 + RANDOM % 480))
    fi
    
    # Random status code (95% success)
    if [ $((RANDOM % 100)) -lt 95 ]; then
        STATUS_CODE=200
    else
        STATUS_CODES=(400 404 500 503)
        STATUS_CODE=${STATUS_CODES[$RANDOM % ${#STATUS_CODES[@]}]}
    fi
    
    IS_ERROR="false"
    ERROR_CLASS=""
    if [ $STATUS_CODE -ge 400 ]; then
        IS_ERROR="true"
        ERROR_CLASS="HTTP_ERROR"
    fi
    
    TIMESTAMP=$(date +%s%N)
    
    BODY=$(cat <<EOF
{
    "service": "$SERVICE",
    "environment": "$ENVIRONMENT",
    "timestamp": $TIMESTAMP,
    "latency_ms": $LATENCY,
    "http": {
        "method": "$METHOD",
        "route": "$ROUTE",
        "status_code": $STATUS_CODE
    },
    "error": {
        "is_error": $IS_ERROR,
        "error_class": "$ERROR_CLASS"
    }
}
EOF
)
    
    if curl -s -X POST "$INGEST_URL" \
        -H "Content-Type: application/json" \
        -H "X-Observer-API-Key: $API_KEY" \
        -d "$BODY" > /dev/null 2>&1; then
        ((SUCCESS_COUNT++))
        
        if [ $((i % 100)) -eq 0 ]; then
            echo "  Sent $i/$COUNT metrics..."
        fi
    else
        ((ERROR_COUNT++))
        if [ $ERROR_COUNT -eq 1 ]; then
            echo "  Warning: Failed to send metric. Continuing..."
        fi
    fi
    
    # Small delay
    sleep 0.01
done

echo ""
echo "============================================="
echo "✅ Test data generation complete!"
echo "============================================="
echo ""
echo "Summary:"
echo "  Successfully sent: $SUCCESS_COUNT metrics"
echo "  Failed: $ERROR_COUNT metrics"
echo ""
echo "View the data at: http://localhost:3000"
echo ""
echo "Note: It may take a few seconds for data to appear in the dashboard"
echo "due to the batch processing interval (default: 1 second)"
echo ""
