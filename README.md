# Observr — Multi-Tenant API Observability Platform

A self-hosted, multi-tenant API observability platform with Go microservices, ClickHouse OLAP analytics, Redis Streams buffering, PostgreSQL RBAC/auth, automated alerting, a React dashboard, and SDKs for Go, Node.js, and Python.

Supports two independent deployment modes:
- **Docker Compose + `Makefile`** (single-host Linux servers & local development)
- **Kubernetes via Helm + ArgoCD** (local `k3s` with `observr.local` Traefik Ingress or production clusters)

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

## Prerequisites

| Stack / Mode | Required Versions / Tools |
|---|---|
| **Docker / Linux Server** | Docker Engine, Docker Compose v2, `make`, `curl`, `openssl`, `python3` |
| **Kubernetes / k3s** | `k3s` (Traefik + `local-path`) or any K8s cluster, `kubectl`, `helm` v3, `docker` (and ArgoCD for GitOps) |
| **Local Builds / Tests** | Go `1.25+`, Node.js `>= 24` (`npm >= 10`), Python `3.13+` |

---

## Option 1 — Docker Compose / Linux Server (`Makefile`)

### 1. Bootstrap a Fresh Linux Server (one-time, optional)
```bash
sudo make server-bootstrap
```
Installs Docker Engine + Compose plugin, configures `vm.overcommit_memory=1` / socket/fd limits, enables UFW (`22`, `80`, `443` open; database ports kept internal), and installs `observr.service` for systemd auto-start. *(Log out and back in if added to the `docker` group.)*

### 2. Configure Environment & Secrets
```bash
make env
```
Generates `.env` from `.env.example` with random `JWT_SECRET`, `POSTGRES_PASSWORD`, and `CLICKHOUSE_PASSWORD`. Update `FRONTEND_URL` and `SMTP_*` values in `.env` before production deployment. Rotate credentials anytime with `make rotate-secrets`.

### 3. Build, Migrate, Start & Verify
```bash
# Development / first-time automated run (check -> env -> build -> up -> db-setup -> smoke-test)
make run

# Strict production deployment (rejects placeholder/default secrets via STRICT_ENV=1)
make deploy
```

### Key `Makefile` Operations
| Command | Purpose |
|---|---|
| `make help` | List all targets and options |
| `make check` / `make check-dev` | Preflight OS, port, secret, and toolchain checks |
| `make db-setup` / `make db-status` | Apply PostgreSQL + ClickHouse migrations idempotently / verify tables |
| `make db-backup` | Dump Postgres (`.sql.gz`), ClickHouse (`JSONEachRow.gz`), and Alert SQLite |
| `make db-restore BACKUP_DIR=... CONFIRM=1` | Restore from a backup snapshot |
| `make db-promote-admin EMAIL=<email>` | Promote a registered user to platform Super Admin |
| `make smoke-test` | Run end-to-end ingestion → worker → query → alert verification |

### Docker Access Endpoints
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

## Option 2 — Kubernetes (Helm + local k3s) & ArgoCD

Kubernetes deployment is fully isolated in `deploy/` and does not alter the Docker Compose setup. See [documentation/kubernetes_argocd_guide.md](documentation/kubernetes_argocd_guide.md) for full instructions.

### 1. Prepare Local k3s & Domains
```bash
export KUBECONFIG=/etc/rancher/k3s/k3s.yaml
echo "127.0.0.1 observr.local ingest.observr.local" | sudo tee -a /etc/hosts

chmod +x scripts/k3s-load-images.sh
./scripts/k3s-load-images.sh
```

### 2. Deploy via Helm (standalone)
```bash
helm upgrade --install observr ./deploy/helm/observr \
  --namespace observr \
  --create-namespace \
  -f ./deploy/helm/observr/values-k3s.yaml
```

### 3. Or Maintain Services via ArgoCD (GitOps)
[deploy/argocd/application.yaml](deploy/argocd/application.yaml) configures ArgoCD strictly to sync and self-heal the Observr Helm chart:
```bash
kubectl apply -f deploy/argocd/application.yaml
```
> Set `databases.enabled=false` + `secrets.existingSecret=observr-secrets` in `deploy/argocd/application.yaml` if PostgreSQL, ClickHouse, and Redis are managed outside ArgoCD.

### Kubernetes Local Endpoints
- **Dashboard UI & Query/Alert Proxy:** `http://observr.local`
- **Ingestion Endpoint:** `http://ingest.observr.local` (or `http://observr.local/api/v1/ingest`)

---

## Manual Production Steps Checklist

1. **Domain & HTTPS:** Configure DNS and terminate TLS in a reverse proxy (Nginx/Caddy/Traefik); keep database ports (`5432`, `6379`, `8123`, `9000`) closed to the public internet.
2. **Secrets & Mail:** Set real `FRONTEND_URL`, `SMTP_*`, and secret credentials (`.env` for Docker, or `secrets.existingSecret` Kubernetes Secret for Helm/ArgoCD). Never commit secrets to Git.
3. **First Super Admin:** Register your initial user in the UI, then promote them via `make db-promote-admin EMAIL=<email>` (Docker) or `kubectl exec` into Postgres (K8s).
4. **Automated Backups:** Schedule `make db-backup` via cron/systemd timer and replicate `backups/` off-host.
5. **Branch Protection:** Enable `main` branch protection via GitHub Settings or `./scripts/protect-main-branch.sh`.

---

## Repository Structure

```text
├── agents/             # Go, Node.js (>=24), and Python (3.13+) SDKs
├── backend/            # ingestion-service, worker-service, query-service, alert-service, shared, migrations
├── deploy/
│   ├── argocd/         # Minimal ArgoCD Application for Observr services
│   └── helm/observr/   # Production & k3s Helm chart
├── documentation/      # Deployment, K8s/ArgoCD, CI, RBAC, and architecture docs
├── frontend/           # React + TypeScript dashboard + Nginx reverse proxy
├── scripts/            # Preflight, env/secret init, DB backup/restore, k3s loader, smoke tests
├── Makefile            # Production Linux & Docker orchestration
└── docker-compose.yml  # Full containerized stack
```

---

## Automated Testing & CI

Every pull request and push to `main` or `feature` runs [.github/workflows/ci.yml](.github/workflows/ci.yml):
1. **Go Backend Tests:** `go test -v -race ./...` and `go build ./...` across `shared`, `ingestion-service`, `worker-service`, `query-service`, `alert-service`, and `go-sdk`.
2. **Frontend Build & Lint:** `npx tsc --noEmit`, `npm run lint`, `npm run build` (Node.js 24).
3. **SDK Tests:** Node.js (`npm test` on Node.js 24) and Python (`python -m unittest` on Python 3.13).
4. **Docker Smoke Test:** `docker compose up -d --build` + `./scripts/smoke-test.sh`.

Run all local checks with `make test` (or individually via `make test-backend`, `make test-frontend`, `make test-sdks`, `make smoke-test`).

---

## SDK Instrumentation

To instrument an application, register an organization in Observr, copy its `X-Observer-API-Key` from **Settings / Admin**, and follow the SDK guide:
- **Go SDK:** [agents/go-sdk/README.md](agents/go-sdk/README.md) (`net/http`, Gin, Echo)
- **Node.js SDK:** [agents/nodejs-sdk/README.md](agents/nodejs-sdk/README.md) (Express, Fastify, NestJS — Node.js >= 24)
- **Python SDK:** [agents/python-sdk/README.md](agents/python-sdk/README.md) (FastAPI, Flask, ASGI, WSGI — Python 3.13+)

---

## Documentation Index

- [Production Deployment Guide (Docker & Linux)](documentation/deployment_guide.md)
- [Kubernetes (Helm + k3s) & ArgoCD Guide](documentation/kubernetes_argocd_guide.md)
- [Testing, Smoke Tests & CI](documentation/testing_and_ci.md)
- [Main Branch Protection Guide](documentation/branch_protection.md)
- [System Design](documentation/system_design.md)
- [Data Workflow & Schema](documentation/data_workflow.md)
- [Database Workflow Analysis](documentation/detailed_db_workflow_analysis.md)
- [Quick Start Guide](documentation/QUICKSTART.md)
- [Simple Local Setup](documentation/SIMPLE_SETUP.md)
- [RBAC Quick Start](documentation/rbac_quickstart.md)

### Component READMEs
- [Ingestion Service](backend/ingestion-service/README.md)
- [Worker Service](backend/worker-service/README.md)
- [Query Service](backend/query-service/README.md)
- [Frontend Dashboard](frontend/README.md)
