# Observr — Multi-Tenant API Observability Platform

A self-hosted, multi-tenant API observability platform with Go microservices, ClickHouse OLAP analytics, Redis Streams buffering, PostgreSQL RBAC/auth, automated alerting, a React dashboard, and SDKs for Go, Node.js, and Python.

---

## Architecture

```text
Client Apps (Go / Node.js / Python SDKs)
   │  POST /api/v1/ingest (X-Observer-API-Key)
   ▼
Ingestion Service (:8080) ──► Redis cache + Postgres API key validation
   │  XADD observer_telemetry
   ▼
Redis Streams (:6379)
   │  XREADGROUP (consumer group: observer_workers_v2)
   ▼
Worker Service (batch processor, acks only after durable write)
   ├──► ClickHouse (:9000/:8123)  ──► api_metrics_raw (7-day TTL) + rollups
   └──► PostgreSQL (:5432)        ──► metric_archives + users/orgs/RBAC

React Dashboard (Nginx :3000)
   ├── /api/*          ──► Query Service (:8081) ──► ClickHouse + Postgres
   └── /api/v1/alerts* ──► Alert Service (:8082) ──► SQLite + ClickHouse + SMTP
```

---

## Quick Start (Docker Compose)

### 1. Configure Environment
```bash
cp .env.example .env
```
Edit `.env` and replace `JWT_SECRET` (`openssl rand -base64 48`), database passwords, and optional SMTP settings.

### 2. Start the Platform
```bash
docker compose up -d --build
```
On first boot:
- PostgreSQL runs all migrations in [backend/migrations/postgres/](file:///c:/Users/Sidharth/Desktop/Observr/backend/migrations/postgres) automatically.
- ClickHouse runs all migrations in [backend/migrations/clickhouse/](file:///c:/Users/Sidharth/Desktop/Observr/backend/migrations/clickhouse) automatically.
- `query-service` also runs idempotent embedded PostgreSQL migrations on startup (`AUTO_MIGRATE=true`).

To re-apply or verify database schemas manually at any time:
- Linux/macOS: `./scripts/setup_databases.sh`
- Windows: `.\scripts\setup_databases.ps1`

### 3. Verify with End-to-End Smoke Test
```bash
# Linux/macOS
./scripts/smoke-test.sh

# Windows PowerShell
.\scripts\smoke-test.ps1
```

### 4. Access Endpoints
| Service | URL | Purpose |
|---|---|---|
| **Dashboard (Nginx)** | `http://localhost:3000` | React SPA & API reverse proxy |
| **Ingestion API** | `http://localhost:8080` | Telemetry ingestion (`POST /api/v1/ingest`) |
| **Query API** | `http://localhost:8081` | Analytics, Auth, RBAC, Admin APIs |
| **Alert Service** | `http://localhost:8082` | Org-scoped alert rules & evaluator |
| **ClickHouse HTTP** | `http://localhost:8123` | OLAP HTTP interface |
| **PostgreSQL** | `localhost:5432` | Auth, RBAC, org metadata, archives |
| **Redis** | `localhost:6379` | Telemetry stream & API key cache |

---

## Automated Testing & CI

Every pull request and push to `main` or `feature` runs [ci.yml](file:///c:/Users/Sidharth/Desktop/Observr/.github/workflows/ci.yml):
1. **Go Backend Tests**: `go test -v -race ./...` and `go build ./...` across `shared`, `ingestion-service`, `worker-service`, `query-service`, `alert-service`, and `go-sdk`.
2. **Frontend Build & Lint**: `tsc --noEmit`, `npm run lint`, `npm run build`.
3. **SDK Tests**: Node.js (`npm test`) and Python (`python -m unittest`).
4. **Docker Smoke Test**: Full `docker compose up -d --build` + `./scripts/smoke-test.sh`.

See [documentation/testing_and_ci.md](file:///c:/Users/Sidharth/Desktop/Observr/documentation/testing_and_ci.md) and [documentation/branch_protection.md](file:///c:/Users/Sidharth/Desktop/Observr/documentation/branch_protection.md) for local commands and `main` branch protection setup.

---

## SDK Instrumentation

- **Go SDK**: [agents/go-sdk/README.md](file:///c:/Users/Sidharth/Desktop/Observr/agents/go-sdk/README.md) (`net/http`, Gin, Echo)
- **Node.js SDK**: [agents/nodejs-sdk/README.md](file:///c:/Users/Sidharth/Desktop/Observr/agents/nodejs-sdk/README.md) (Express, Fastify, NestJS)
- **Python SDK**: [agents/python-sdk/README.md](file:///c:/Users/Sidharth/Desktop/Observr/agents/python-sdk/README.md) (FastAPI, Flask, ASGI, WSGI)

---

## Documentation Index

- [Production Deployment Guide](file:///c:/Users/Sidharth/Desktop/Observr/documentation/deployment_guide.md)
- [Testing, Smoke Tests & CI](file:///c:/Users/Sidharth/Desktop/Observr/documentation/testing_and_ci.md)
- [Main Branch Protection Guide](file:///c:/Users/Sidharth/Desktop/Observr/documentation/branch_protection.md)
- [System Design](file:///c:/Users/Sidharth/Desktop/Observr/documentation/system_design.md)
- [Data Workflow & Schema](file:///c:/Users/Sidharth/Desktop/Observr/documentation/data_workflow.md)
- [Database Workflow Analysis](file:///c:/Users/Sidharth/Desktop/Observr/documentation/detailed_db_workflow_analysis.md)
- [Quick Start Guide](file:///c:/Users/Sidharth/Desktop/Observr/documentation/QUICKSTART.md)
- [Simple Local Setup](file:///c:/Users/Sidharth/Desktop/Observr/documentation/SIMPLE_SETUP.md)
- [RBAC Quick Start](file:///c:/Users/Sidharth/Desktop/Observr/documentation/rbac_quickstart.md)

### Component READMEs
- [Ingestion Service](file:///c:/Users/Sidharth/Desktop/Observr/backend/ingestion-service/README.md)
- [Worker Service](file:///c:/Users/Sidharth/Desktop/Observr/backend/worker-service/README.md)
- [Query Service](file:///c:/Users/Sidharth/Desktop/Observr/backend/query-service/README.md)
- [Frontend Dashboard](file:///c:/Users/Sidharth/Desktop/Observr/frontend/README.md)
