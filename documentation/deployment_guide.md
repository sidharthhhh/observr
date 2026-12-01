# Observr End-to-End Production Deployment Guide

This guide covers everything required to provision a Linux server, configure secrets, initialize databases automatically, deploy Observr with `make`, verify via smoke tests, and manage backups/operations.

---

## 1. Prerequisites

- **OS**: Linux host (Ubuntu 22.04/24.04 LTS or Debian/RHEL family)
- **Compute**: 2+ vCPU, 8 GB+ RAM (minimum 4 GB), 20 GB+ SSD (50 GB+ recommended)
- **Software** (installed automatically by `sudo make server-bootstrap`):
  - Docker Engine 24+ & Docker Compose v2 plugin
  - `make`, `curl`, `openssl`, `python3`, `git`, `ufw`
  - *(For local non-Docker dev/tests only)*: Go 1.25+ (`>=1.21`), Node.js 24+ (`>=20`)

---

## 2. One-Command Linux Server Bootstrap

On a fresh Linux server:
```bash
git clone https://github.com/sidharthhhh/observr.git
cd observr
sudo make server-bootstrap
newgrp docker   # or log out and back in
```

`scripts/linux-server-setup.sh` performs:
1. Installs Docker Engine, Docker Compose v2, `make`, `curl`, `openssl`, `python3`, `git`, `ufw`.
2. Enables `docker.service` and adds your user to the `docker` group.
3. Applies sysctl tuning (`/etc/sysctl.d/99-observr.conf`: `vm.overcommit_memory=1`, `net.core.somaxconn=4096`, `fs.file-max=2097152`).
4. Configures UFW firewall (`22/tcp`, `80/tcp`, `443/tcp` allowed; pass `ALLOW_DIRECT_PORTS=1` only if exposing `3000`/`8080` directly without a reverse proxy; `5432`, `6379`, `8123`, `9000` remain internal).
5. Installs and enables `observr.service` systemd unit for automatic startup on server reboot.

---

## 3. Environment & Secrets Setup

Generate `.env` with freshly randomized cryptographic `JWT_SECRET`, `POSTGRES_PASSWORD`, and `CLICKHOUSE_PASSWORD`:
```bash
make env
chmod 600 .env
```

Verify environment & host readiness:
```bash
STRICT_ENV=1 make check
```

---

## 4. Automated Build, DB Setup & Deployment

### First-Time Automated Run
```bash
make run
```
`make run` executes in order:
1. `check` — verifies tools, Docker daemon, RAM/disk, ports, and `.env`
2. `env` — generates `.env` if missing
3. `build` — builds all container images
4. `up` — starts ClickHouse, Redis, PostgreSQL, Ingestion, Worker, Query, Alert, and Nginx Frontend
5. `wait-healthy` — waits for every container healthcheck to pass
6. `db-setup` — applies idempotent PostgreSQL & ClickHouse migrations (`scripts/setup_databases.sh`)
7. `smoke-test` — runs end-to-end API, pipeline, multi-tenant isolation, RBAC, and alert CRUD tests (`scripts/smoke-test.sh`)

### Production Redeploy / Upgrade
```bash
git pull origin main
make deploy
```
*(Note: `make deploy` runs with `STRICT_ENV=1`, failing fast if `.env` is missing or still uses placeholder credentials.)*

---

## 5. Manual Steps Required After Automated Setup

Automating infrastructure cannot safely guess your domain, TLS certificates, external email credentials, or initial admin identity. Complete these **manual steps** before opening production traffic:

1. **Configure Domain & SMTP in `.env`**:
   - Set `FRONTEND_URL=https://observr.yourdomain.com` (used in user invitation links).
   - Set `SMTP_HOST`, `SMTP_PORT`, `SMTP_USER`, `SMTP_PASS`, `SMTP_FROM` if you want user invite emails and alert emails delivered.
   - Restart affected services after editing `.env`: `make restart SERVICE="query-service alert-service"`.
2. **Configure TLS / Reverse Proxy & DNS**:
   - Point your DNS `A`/`AAAA` records to the server.
   - Terminate HTTPS in front of `127.0.0.1:3000` (Dashboard + `/api/*`) and `127.0.0.1:8080` (SDK Ingestion) using **Caddy** or **Nginx + Certbot**:
     ```caddyfile
     observr.yourdomain.com {
         reverse_proxy 127.0.0.1:3000
     }

     ingest.yourdomain.com {
         reverse_proxy 127.0.0.1:8080
     }
     ```
   - In production, bind database ports in `docker-compose.yml` to `127.0.0.1` or remove public port mappings for `5432`, `6379`, `8123`, `9000`.
3. **Bootstrap Your First Super Admin User**:
   - Register your admin user at `https://observr.yourdomain.com/register` (starts on `basic` tier).
   - Promote that user to Platform Super Admin:
     ```bash
     make db-promote-admin EMAIL=you@yourdomain.com
     ```
   - Log out and log back in so your profile reflects Super Admin privileges.
4. **Configure Self-Instrumentation Key (Optional)**:
   - Copy your organization's `obs_...` API key from **Settings → Organization**, set `OBSERVER_API_KEY=<key>` in `.env`, and run `docker compose up -d query-service`.
5. **Schedule Automated Backups (Cron)**:
   - Add a daily cron job (as your deploy user):
     ```cron
     0 2 * * * cd /path/to/observr && /usr/bin/make db-backup >> /var/log/observr-backup.log 2>&1
     ```
6. **Enable GitHub `main` Branch Protection**:
   - Run `./scripts/protect-main-branch.sh sidharthhhh/observr main` with an authenticated `gh` CLI (see [documentation/branch_protection.md](file:///c:/Users/Sidharth/Desktop/Observr/documentation/branch_protection.md)).

---

## 6. Database & Operations Reference (`make` Targets)

| Command | Description |
|---|---|
| `make check` / `make check-dev` | Verify software, Docker, resources, ports, `.env` |
| `make db-setup` | Idempotently run all Postgres & ClickHouse migrations |
| `make db-status` | Inspect Postgres tables and ClickHouse row counts |
| `make db-backup` | Dump Postgres, Alert SQLite, and ClickHouse to `./backups/` (7-day retention) |
| `CONFIRM=1 make db-restore BACKUP_DIR=...` | Restore Postgres & Alert SQLite from a backup directory |
| `make rotate-secrets` | Rotate `JWT_SECRET` in `.env` with backup |
| `make test` | Run Go (`-race`), Node/Python SDK, and Frontend checks |
| `make smoke-test` | Run end-to-end smoke test against the live stack |
| `make logs SERVICE=worker-service` | Tail logs for a specific service |
| `make health` | Probe `/health` on all HTTP services |
