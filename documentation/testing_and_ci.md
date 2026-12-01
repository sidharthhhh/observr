# Testing, Smoke Tests & CI Guide

## Runtime Targets

CI and Docker images target **Go 1.25**, **Node.js 24**, and **Python 3.13** (with SDK compatibility for Node.js `>=20`, Python `>=3.10`, and Go `>=1.21`).

## 1. Automated Unit & SDK Tests

### Go Services & Go SDK
Run unit tests with the race detector across every Go module:
```bash
for dir in backend/shared agents/go-sdk backend/ingestion-service backend/worker-service backend/query-service backend/alert-service; do
  (cd "$dir" && go test -v -race ./... && go build ./...)
done
```

### Frontend (TypeScript, ESLint, Vite Build)
```bash
cd frontend
npm ci
npx tsc --noEmit
npm run lint
npm run build
```

### Node.js SDK
```bash
cd agents/nodejs-sdk
npm ci
npm test
```

### Python SDK
```bash
cd agents/python-sdk
pip install -r requirements.txt
python -m unittest discover -s tests -v
```

---

## 2. End-to-End Smoke Test

With the full Docker stack running (`docker compose up -d --build`):

- **Linux/macOS**: `./scripts/smoke-test.sh`
- **Windows PowerShell**: `.\scripts\smoke-test.ps1`

The smoke test exercises real HTTP traffic across Nginx, Query Service, Ingestion Service, Redis Streams, Worker Service, ClickHouse, PostgreSQL, and Alert Service, verifying multi-tenant isolation and RBAC enforcement.

---

## 3. GitHub Actions CI

Workflow definition: [.github/workflows/ci.yml](file:///c:/Users/Sidharth/Desktop/Observr/.github/workflows/ci.yml)

Jobs executed on every push (`main`, `feature`) and PR (`main`):
1. `Go Backend Tests` (`backend-tests`)
2. `Frontend Build & Lint` (`frontend-checks`)
3. `SDK Tests` (`sdk-tests`)
4. `Docker Smoke Test` (`docker-smoke-test`, depends on all three above)
