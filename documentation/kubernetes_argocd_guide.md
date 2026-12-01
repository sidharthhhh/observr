# Kubernetes (Helm + k3s) & ArgoCD Deployment Guide

Observr supports Kubernetes deployment as a **standalone deployment option** alongside Docker Compose. Your existing `docker-compose.yml` and `Makefile` workflows remain completely untouched.

- **Helm Chart:** `deploy/helm/observr/`
- **k3s Values:** `deploy/helm/observr/values-k3s.yaml`
- **ArgoCD Service Manifest:** `deploy/argocd/application.yaml` (manages Observr services only)
- **Local k3s Image Builder:** `scripts/k3s-load-images.sh`

---

## Architecture Overview

- **Application Services (managed by Helm & ArgoCD):**
  - `ingestion-service` (`:8080`, `/health`)
  - `worker-service` (background Redis Streams consumer)
  - `query-service` (`:8081`, `/health`, auto-migrates PostgreSQL when `AUTO_MIGRATE=true`)
  - `alert-service` (`:8082`, `/health`, PVC `/data/alerts.db` with `fsGroup: 1000`)
  - `frontend` (`:3000`, `/nginx-health`, proxies `/api/` and `/api/v1/alerts`)
  - `Ingress` (Traefik):
    - `http://observr.local` → Dashboard UI + `/api/*` + `/api/v1/ingest`
    - `http://ingest.observr.local` → Direct ingestion endpoint
- **Data Stores (`databases.enabled: true` by default):**
  - PostgreSQL (`5432`), ClickHouse (`8123` / `9000`, auto-initialized via `files/clickhouse/*.sql`), Redis (`6379`).
  - Set `databases.enabled: false` + `externalDatabases.*` if databases are hosted externally.

---

## 1. Local k3s Setup

1. Ensure `k3s` (with default **Traefik** ingress and **local-path** storage), `docker`, `kubectl`, and `helm` are installed on the Linux host.
2. Point `KUBECONFIG` to k3s (if not already exported):
   ```bash
   export KUBECONFIG=/etc/rancher/k3s/k3s.yaml
   ```
3. Map local domains in `/etc/hosts`:
   ```bash
   echo "127.0.0.1 observr.local ingest.observr.local" | sudo tee -a /etc/hosts
   ```
4. Build and import the Observr images into local k3s containerd (no registry needed):
   ```bash
   chmod +x scripts/k3s-load-images.sh
   ./scripts/k3s-load-images.sh
   ```

---

## 2. Option A — Deploy Directly with Helm

```bash
helm upgrade --install observr ./deploy/helm/observr \
  --namespace observr \
  --create-namespace \
  -f ./deploy/helm/observr/values-k3s.yaml
```

For production/custom secrets (recommended instead of inline values), pre-create the Secret and pass `secrets.existingSecret`:

```bash
kubectl create namespace observr --dry-run=client -o yaml | kubectl apply -f -
kubectl create secret generic observr-secrets -n observr \
  --from-literal=JWT_SECRET="$(openssl rand -base64 48)" \
  --from-literal=POSTGRES_PASSWORD="$(openssl rand -hex 24)" \
  --from-literal=CLICKHOUSE_PASSWORD="$(openssl rand -hex 24)" \
  --from-literal=SMTP_PASSWORD="" \
  --from-literal=OBSERVER_API_KEY="" \
  --from-literal=POSTGRES_URL="postgres://observer:<pg_pass>@observr-postgres:5432/observer_auth?sslmode=disable"

helm upgrade --install observr ./deploy/helm/observr \
  -n observr -f ./deploy/helm/observr/values-k3s.yaml \
  --set secrets.existingSecret=observr-secrets
```

---

## 3. Option B — Maintain Services via ArgoCD

ArgoCD is scoped strictly to maintaining the Observr services via `deploy/argocd/application.yaml` (automated sync, prune, self-heal).

1. Ensure ArgoCD is installed in the `argocd` namespace of your cluster (for local k3s: `kubectl create namespace argocd && kubectl apply -n argocd -f https://raw.githubusercontent.com/argoproj/argo-cd/stable/manifests/install.yaml`).
2. Apply the Observr `Application` manifest (set `spec.source.targetRevision` in `deploy/argocd/application.yaml` if testing from a branch other than `main`):
   ```bash
   kubectl apply -f deploy/argocd/application.yaml
   ```
3. Check sync status:
   ```bash
   kubectl get applications -n argocd
   kubectl get pods -n observr
   ```

> **Note:** To have ArgoCD maintain *only* the stateless application services while using pre-existing external databases, uncomment the `databases.enabled: "false"` and `secrets.existingSecret` parameters in `deploy/argocd/application.yaml`.

---

## 4. Verify & Smoke Test

```bash
kubectl rollout status deployment/observr-query-service -n observr
curl -fsS http://observr.local/nginx-health
curl -fsS http://observr.local/api/overview -o /dev/null -w "%{http_code}\n"   # 401 expected (unauthenticated)
curl -fsS http://ingest.observr.local/health
```

---

## 5. Manual Steps Checklist

- Add `observr.local` and `ingest.observr.local` to `/etc/hosts` (or configure local DNS).
- For production/ArgoCD, create `observr-secrets` in the `observr` namespace and set `secrets.existingSecret`.
- On multi-node or remote clusters, push images to a container registry and override `*.image.repository` / `*.image.tag`.
- Register your first user at `http://observr.local` and promote Super Admin via `kubectl exec` into the PostgreSQL pod if platform-wide admin access is needed.
