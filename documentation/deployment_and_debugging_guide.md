# Observr - Deployment & Debugging Guide

This guide outlines the steps to deploy the Observr platform in a production environment and provides a detailed troubleshooting playbook for resolving common data pipeline issues.

## 🚀 Production Deployment

### Prerequisites
- Docker Engine & Docker Compose
- Minimum 4GB RAM recommended for the full stack (ClickHouse + Redis require significant memory)

### 1. Configuration
Ensure your `docker-compose.yml` (or Kubernetes manifests) is configured with appropriate production values.

**Critical Environment Variables:**

| Service | Variable | Recommended Prod Value | Description |
|---------|----------|------------------------|-------------|
| **Worker** | `BATCH_SIZE` | `1000` or higher | High throughput batching. **Note:** In low-traffic dev, use `10` to avoid data appearing "stuck". |
| **Worker** | `FLUSH_INTERVAL_MS` | `1000` (1s) | Max time to buffer data before writing. |
| **Worker** | `CLICKHOUSE_URL` | `clickhouse:9000` | Internal Docker network address. |
| **Ingestion** | `LOG_LEVEL` | `info` or `warn` | Reduce log volume in production. |
| **Redis** | `REDIS_URL` | `redis://redis:6379` | Persistence layer for the queue. |

### 2. Deploy Services
Run the following command to build and start the entire stack:
```bash
docker-compose up -d --build
```

### 3. Verify Health
Check that all containers are healthy:
```bash
docker ps
```
You should see `(healthy)` status for `clickhouse`, `redis`, and confirmed `Up` status for `ingestion-service`, `worker-service`, and `query-service`.

---

## 🔧 Debugging Playbook

If metrics are not appearing on the dashboard, follow this step-by-step verification process to trace the data flow.

### Phase 1: Verify Ingestion (SDK -> Ingestion Service)
**Symptom:** No data at all, or 500/400 errors in your application.

1. **Check Ingestion Logs:**
   Ensure the service is receiving requests and returning `202 Accepted`.
   ```bash
   docker logs --tail 50 -f observer-ingestion
   ```
   *Success:* `POST /api/v1/ingest status=202`

2. **Manual Test (Bypass SDK):**
   Send a manual payload to rule out SDK misconfiguration.
   ```powershell
   # Windows PowerShell
   $ts = [DateTimeOffset]::Now.ToUnixTimeMilliseconds() * 1000000
   curl.exe -v -X POST http://localhost:8080/api/v1/ingest `
     -H "Content-Type: application/json" `
     -H "X-Observer-API-Key: dev_api_key_insecure_change_in_production" `
     -d "{\`"service\`":\`"debug-test\`",\`"environment\`":\`"prod\`",\`"timestamp\`":$ts,\`"latency_ms\`":50,\`"http\`":{\`"method\`":\`"GET\`",\`"route\`":\`"\/health\`",\`"status_code\`":200},\`"error\`":{\`"is_error\`":false}}"
   ```

### Phase 2: Verify Queue (Ingestion -> Redis)
**Symptom:** Ingestion logs 202, but Worker is silent.

1. **Check Redis Stream Status:**
   See if messages are piling up (`lag` > 0 means Worker is stuck/slow).
   ```bash
   docker exec observer-redis redis-cli XINFO GROUPS observer_telemetry
   ```
   *Look for:*
   - `entries-read`: Should be increasing.
   - `lag`: Should be near `0`. If high, workers are down or crashing.

2. **Inspect Raw Data in Redis:**
   Verify the message content isn't malformed.
   ```bash
   docker exec observer-redis redis-cli XREVRANGE observer_telemetry + - COUNT 5
   ```

### Phase 3: Verify Processing (Redis -> Worker -> ClickHouse)
**Symptom:** Redis Lag is 0, but no data in Dashboard. **(Most Common)**

1. **Check Worker Logs:**
   ```bash
   docker logs --tail 100 -f observer-worker
   ```
   *Look for:* `Batch written successfully` or `Failed to write batch`.
   *Issue:* If logs are completely silent but traffic is low, data is likely **buffered**.
   *Fix:* Reduce `BATCH_SIZE` (e.g., to 10) or `FLUSH_INTERVAL_MS` in `docker-compose.yml`.

2. **Restart Worker:**
   Sometimes required if config changes didn't propagate or connection to ClickHouse stalled.
   ```bash
   docker restart observer-worker
   ```

### Phase 4: Verify Persistence (ClickHouse)
**Symptom:** Worker says "Batch written", but Query Service returns empty.

1. **Check Row Count for Service:**
   Confirm data physically exists in the database.
   ```bash
   docker exec observer-clickhouse clickhouse-client --query "SELECT count(*) FROM observer.api_metrics_raw WHERE service='your-service-name'"
   ```

2. **Check Recent Data (Timestamp Issues):**
   If row count > 0 but dashboard is empty, check time alignment.
   ```bash
   docker exec observer-clickhouse clickhouse-client --query "SELECT service, timestamp, ingestion_timestamp FROM observer.api_metrics_raw ORDER BY timestamp DESC LIMIT 5 FORMAT Pretty"
   ```
   *Verification:* Ensure `timestamp` is valid (e.g., `2025-12-17...`). If year is `1970`, SDK is sending milliseconds instead of nanoseconds.

3. **Check System Parts (Data Partitions):**
   Verify ClickHouse isn't merging/mutating data unexpectedly.
   ```bash
   docker exec observer-clickhouse clickhouse-client --query "SELECT partition, name, rows FROM system.parts WHERE table='api_metrics_raw'"
   ```

### Phase 5: Verify Query Service
**Symptom:** ClickHouse has data, but Frontend shows nothing.

1. **Test Query API:**
   ```bash
   curl http://localhost:8081/api/services
   ```
   Should return list of services including yours.

2. **Check Time Range Defaults:**
   The dashboard defaults to "Last 1 Hour". If your data is old (from a load test yesterday), change the time picker to "Last 24 Hours".

---

## 🆘 Common Issues & Solutions

| Issue | Diagnosis | Solution |
|-------|-----------|----------|
| **Missing Data (Low Traffic)** | Worker logs silent, Redis lag 0. | **Buffering.** Lower `BATCH_SIZE` to 10 or 1. |
| **Missing Data (High Traffic)** | Worker logs "Failed to write". | **DB Error.** Check `docker logs observer-clickhouse`. |
| **Stale Data** | Dashboard empty, DB has rows. | **Time Sync.** Check SDK timestamp units (needs ns) or dashboard time range. |
| **Worker Not Starting** | Logs "connection refused". | **Startup Race.** Worker started before ClickHouse/Redis. It auto-restarts usually. |
