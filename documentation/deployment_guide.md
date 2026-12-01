# Observr End-to-End Production Deployment Guide

This guide covers everything required to deploy, secure, initialize, verify, scale, and operate Observr in production.

---

## 1. Prerequisites

- **Compute**: Linux host (Ubuntu 22.04/24.04 LTS recommended), 2+ vCPU, 8 GB+ RAM, 50 GB+ SSD
- **Software**: Docker Engine 24+ & Docker Compose v2+, `openssl`, `curl`, `python3` (for smoke tests)
- **Network / Firewall**:
  - Public (via TLS reverse proxy): `443` (Dashboard + `/api/*`), and optionally `8080` (if agents push over the public internet via TLS)
  - Private / Internal only: `5432` (PostgreSQL), `8123`/`9000` (ClickHouse), `6379` (Redis), `8081` (Query Service), `8082` (Alert Service)

---

## 2. Environment & Secrets Configuration

1. Create `.env` from the template:
   ```bash
   cp .env.example .env
   ```

2. Generate a strong `JWT_SECRET`:
   ```bash
   openssl rand -base64 48
   ```

3. Set production values in `.env`:
   - `GO_ENV=production`
   - `JWT_SECRET=<generated-secret>`
   - `POSTGRES_PASSWORD=<strong-password>`
   - `CLICKHOUSE_PASSWORD=<strong-password>`
   - `POSTGRES_URL=postgres://observer:<strong-password>@postgres:5432/observer_auth?sslmode=disable`
   - `FRONTEND_URL=https://observr.yourdomain.com`
   - `AUTO_MIGRATE=true`
   - `SMTP_HOST`, `SMTP_PORT`, `SMTP_USER`, `SMTP_PASS`, `SMTP_FROM` (required for user invite and alert emails)

Never commit `.env` to version control (`.env` is listed in `.gitignore`).

---

## 3. Automated Database Setup & Migrations

Observr provides two complementary automatic migration layers:

1. **Docker Init Scripts** (fresh volumes):
   - PostgreSQL mounts `./backend/migrations/postgres` to `/docker-entrypoint-initdb.d`.
   - ClickHouse mounts `./backend/migrations/clickhouse` to `/docker-entrypoint-initdb.d`.
2. **Application Startup Auto-Migration (`AUTO_MIGRATE=true`)**:
   - `query-service` embeds `backend/query-service/migrations/*.sql` and runs all migrations idempotently at startup after PostgreSQL becomes healthy.
3. **Manual / Upgrade Migration Scripts**:
   - Linux/macOS: `./scripts/setup_databases.sh`
   - Windows: `.\scripts\setup_databases.ps1`

### Initial Super Admin Bootstrap
Register your initial user account in the UI (`/register`) or via `POST /api/v1/auth/register`, then promote it to Super Admin in PostgreSQL:
```bash
docker exec -i observer-postgres psql -U observer -d observer_auth -c \
  "INSERT INTO admin_users (user_id, is_super_admin) SELECT id, TRUE FROM users WHERE email = 'you@yourdomain.com' ON CONFLICT (user_id) DO UPDATE SET is_super_admin = TRUE;"
```

---

## 4. Build & Start Production Stack

```bash
docker compose up -d --build
```

Verify all containers are running and healthy:
```bash
docker compose ps
```

All services (`clickhouse`, `redis`, `postgres`, `ingestion-service`, `worker-service`, `query-service`, `alert-service`, `frontend`) have healthchecks or restart policies configured in `docker-compose.yml`.

---

## 5. Verify End-to-End Pipeline (Smoke Test)

Run the automated smoke test against the live stack:
```bash
./scripts/smoke-test.sh
```

This verifies:
- `/health` on `ingestion-service`, `query-service`, `alert-service`, and `frontend`
- Organization registration, forced `basic` tier on public signup, and JWT issuance
- RBAC protection (system roles cannot be altered by org admins)
- Metric ingestion (`POST /api/v1/ingest`) → Redis Streams → Worker batch flush → ClickHouse → Query API via Nginx proxy
- Strict multi-tenant isolation on metrics and alert rules

---

## 6. TLS / Reverse Proxy Setup (Recommended)

In production, terminate HTTPS in front of `frontend` (`:3000`) and `ingestion-service` (`:8080`) using Nginx or Caddy, and restrict `docker-compose.yml` database ports to `127.0.0.1` or remove host port mappings for `5432`, `6379`, `8123`, `9000`.

Example Caddyfile:
```caddyfile
observr.yourdomain.com {
    reverse_proxy 127.0.0.1:3000
}

ingest.yourdomain.com {
    reverse_proxy 127.0.0.1:8080
}
```

---

## 7. Self-Instrumentation (Optional)

1. Log into the dashboard, open **Settings → Organization**, and copy your organization's API key (`obs_...`).
2. Set `OBSERVER_API_KEY=<your-org-api-key>` in `.env`.
3. Restart `query-service`:
   ```bash
   docker compose up -d query-service
   ```

---

## 8. Operations, Backups & Scaling

### Backups
- **PostgreSQL**:
  ```bash
  docker exec observer-postgres pg_dump -U observer observer_auth > backup_pg_$(date +%F).sql
  ```
- **ClickHouse**: Snapshot the `clickhouse-data` volume or export partitions with `clickhouse-client`.
- **Alert Rules (SQLite)**: Back up the `alert-data` volume (`/data/alerts.db`).

### Scaling
- **Ingestion & Query Services**: Stateless; run multiple replicas behind a load balancer.
- **Worker Service**: Scale horizontally (`docker compose up -d --scale worker-service=3`); all replicas share Redis consumer group `observer_workers_v2` and only `XAck` messages after ClickHouse + Postgres batch writes succeed.

### Upgrading
```bash
git pull origin main
docker compose up -d --build
./scripts/setup_databases.sh
./scripts/smoke-test.sh
```
