SHELL := /usr/bin/env bash
.SHELLFLAGS := -euo pipefail -c
.DEFAULT_GOAL := help

COMPOSE := $(shell docker compose version >/dev/null 2>&1 && echo "docker compose" || echo "docker-compose")
COMPOSE_DEV := $(COMPOSE) -f docker-compose.simple.yml

GO_MODULES := backend/shared agents/go-sdk backend/ingestion-service backend/worker-service backend/query-service backend/alert-service

.PHONY: help check check-dev env rotate-secrets server-bootstrap \
	run deploy dev build up down down-volumes restart ps logs health \
	db-setup db-status db-backup db-restore db-promote-admin \
	test test-backend test-frontend test-sdks smoke-test clean

help: ## Show available Make targets
	@echo "Observr Platform - Production Operations & Dev Makefile"
	@echo ""
	@awk 'BEGIN {FS = ":.*##"; printf "Usage:\n  make \033[36m<target>\033[0m\n\nTargets:\n"} /^[a-zA-Z0-9_-]+:.*?##/ { printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2 }' $(MAKEFILE_LIST)

# -----------------------------------------------------------------------------
# Preflight, Environment & Linux Server Bootstrap
# -----------------------------------------------------------------------------

check: ## Check required host software, Docker daemon, disk, RAM, ports, and .env
	@chmod +x scripts/*.sh
	@./scripts/preflight-check.sh

check-dev: ## Check Docker + local Go, Node.js, and Python toolchains
	@chmod +x scripts/*.sh
	@MODE=dev ./scripts/preflight-check.sh

env: ## Create .env from .env.example with fresh cryptographic secrets (safe if .env exists)
	@chmod +x scripts/init-env.sh
	@./scripts/init-env.sh

rotate-secrets: ## Rotate JWT_SECRET in .env (creates timestamped backup)
	@chmod +x scripts/init-env.sh
	@ROTATE_ONLY=1 ./scripts/init-env.sh

server-bootstrap: ## Provision a Linux server (Docker, Compose, sysctl, UFW firewall, systemd) [requires sudo]
	@chmod +x scripts/linux-server-setup.sh
	@sudo ./scripts/linux-server-setup.sh

# -----------------------------------------------------------------------------
# Full Lifecycle & Docker Operations
# -----------------------------------------------------------------------------

run: check env build up wait-healthy db-setup smoke-test ## End-to-end setup & run (preflight -> env -> build -> up -> DB migrations -> smoke test)
	@echo ""
	@echo "Observr is up and verified!"
	@echo "  Dashboard: http://localhost:$${FRONTEND_PORT:-3000}"
	@echo "  Ingestion: http://localhost:$${INGESTION_SERVER_PORT:-8080}"
	@echo "  Query API: http://localhost:$${QUERY_SERVER_PORT:-8081}"
	@echo "  Alerts:    http://localhost:$${ALERT_SERVER_PORT:-8082}"

deploy: ## Strict production deploy (requires non-default secrets in .env)
	@chmod +x scripts/*.sh
	@STRICT_ENV=1 ./scripts/preflight-check.sh
	@$(COMPOSE) build --pull
	@$(COMPOSE) up -d --remove-orphans
	@$(MAKE) wait-healthy
	@$(MAKE) db-setup
	@$(MAKE) smoke-test

dev: check-dev env ## Start infrastructure (ClickHouse, Redis, Postgres) and apply DB migrations for local dev
	@$(COMPOSE_DEV) up -d
	@$(MAKE) wait-infra
	@$(MAKE) db-setup
	@echo "Infrastructure ready. Run backend services & frontend locally (see documentation/SIMPLE_SETUP.md)."

build: ## Build all Docker images
	@$(COMPOSE) build

up: ## Start full Docker Compose stack in background
	@$(COMPOSE) up -d

down: ## Stop all containers (preserves persistent volumes)
	@$(COMPOSE) down

down-volumes: ## Stop containers and DELETE persistent data volumes (requires CONFIRM=1)
	@if [ "$${CONFIRM:-0}" != "1" ]; then echo "Refusing to delete volumes without CONFIRM=1" >&2; exit 1; fi
	@$(COMPOSE) down -v

restart: ## Restart all containers (or SERVICE=<name>)
	@$(COMPOSE) restart $(SERVICE)

ps: ## Show container status
	@$(COMPOSE) ps

logs: ## Follow container logs (optional SERVICE=<name>)
	@$(COMPOSE) logs -f --tail=100 $(SERVICE)

wait-healthy: ## Wait for core application containers to report healthy
	@echo "Waiting for Observr services to become healthy..."
	@for svc in observer-clickhouse observer-redis observer-postgres observer-ingestion observer-query observer-alerts observer-frontend; do \
		for i in $$(seq 1 45); do \
			status=$$(docker inspect --format='{{if .State.Health}}{{.State.Health.Status}}{{else}}{{.State.Status}}{{end}}' $$svc 2>/dev/null || echo "missing"); \
			if [ "$$status" = "healthy" ]; then \
				echo "  [OK] $$svc is healthy"; \
				break; \
			fi; \
			if [ "$$i" -eq 45 ]; then \
				echo "  [FAIL] $$svc did not become healthy (status=$$status)" >&2; \
				$(COMPOSE) logs --tail=50 $$svc || true; \
				exit 1; \
			fi; \
			sleep 2; \
		done; \
	done

wait-infra: ## Wait for ClickHouse, Redis, and Postgres to report healthy
	@for svc in observer-clickhouse observer-redis observer-postgres; do \
		for i in $$(seq 1 30); do \
			status=$$(docker inspect --format='{{if .State.Health}}{{.State.Health.Status}}{{else}}{{.State.Status}}{{end}}' $$svc 2>/dev/null || echo "missing"); \
			if [ "$$status" = "healthy" ]; then \
				echo "  [OK] $$svc is healthy"; \
				break; \
			fi; \
			[ "$$i" -eq 30 ] && exit 1; \
			sleep 2; \
		done; \
	done

health: ## Check HTTP /health endpoints on running services
	@curl -fsS "http://localhost:$${INGESTION_SERVER_PORT:-8080}/health" && echo ""
	@curl -fsS "http://localhost:$${QUERY_SERVER_PORT:-8081}/health" && echo ""
	@curl -fsS "http://localhost:$${ALERT_SERVER_PORT:-8082}/health" && echo ""
	@curl -fsS "http://localhost:$${FRONTEND_PORT:-3000}/nginx-health"

# -----------------------------------------------------------------------------
# Database Operations
# -----------------------------------------------------------------------------

db-setup: ## Apply idempotent PostgreSQL & ClickHouse migrations
	@chmod +x scripts/setup_databases.sh
	@./scripts/setup_databases.sh

db-status: ## Inspect PostgreSQL & ClickHouse tables and row counts
	@set -a; [ -f .env ] && source .env; set +a; \
	echo "=== PostgreSQL Tables ==="; \
	docker exec observer-postgres psql -U "$${POSTGRES_USER:-observer}" -d "$${POSTGRES_DB:-observer_auth}" -c "\dt"; \
	echo "=== ClickHouse Tables & Counts ==="; \
	docker exec observer-clickhouse clickhouse-client --user "$${CLICKHOUSE_USER:-observer}" --password "$${CLICKHOUSE_PASSWORD:-observer123}" --database "$${CLICKHOUSE_DATABASE:-observer}" --query "SELECT table, sum(rows) AS rows FROM system.parts WHERE active AND database = currentDatabase() GROUP BY table FORMAT Pretty"

db-backup: ## Backup PostgreSQL, Alert SQLite DB, and ClickHouse data into ./backups/<timestamp>
	@chmod +x scripts/db-backup.sh
	@./scripts/db-backup.sh

db-restore: ## Restore DBs from BACKUP_DIR=<path> (requires CONFIRM=1)
	@chmod +x scripts/db-restore.sh
	@CONFIRM="$${CONFIRM:-0}" ./scripts/db-restore.sh "$(BACKUP_DIR)"

db-promote-admin: ## Promote a registered user to Super Admin (usage: make db-promote-admin EMAIL=user@domain.com)
	@if [ -z "$${EMAIL:-}" ]; then echo "Usage: make db-promote-admin EMAIL=you@yourdomain.com" >&2; exit 1; fi
	@set -a; [ -f .env ] && source .env; set +a; \
	docker exec -i observer-postgres psql -v ON_ERROR_STOP=1 -U "$${POSTGRES_USER:-observer}" -d "$${POSTGRES_DB:-observer_auth}" \
		-c "INSERT INTO admin_users (user_id, is_super_admin) SELECT id, TRUE FROM users WHERE email = '$(EMAIL)' ON CONFLICT (user_id) DO UPDATE SET is_super_admin = TRUE;"

# -----------------------------------------------------------------------------
# Testing & Quality
# -----------------------------------------------------------------------------

test: test-backend test-sdks test-frontend ## Run all unit tests, SDK tests, and frontend lint/build checks

test-backend: ## Run Go tests with -race and build all Go services
	@for dir in $(GO_MODULES); do \
		echo "=== Testing $$dir ==="; \
		(cd "$$dir" && go test -v -race ./... && go build ./...); \
	done

test-sdks: ## Run Node.js and Python SDK tests
	@echo "=== Testing Node.js SDK ==="
	@(cd agents/nodejs-sdk && npm ci && npm test)
	@echo "=== Testing Python SDK ==="
	@(cd agents/python-sdk && python3 -m pip install -r requirements.txt && python3 -m unittest discover -s tests -v)

test-frontend: ## Run frontend TypeScript check, ESLint, and production Vite build
	@(cd frontend && npm ci && npx tsc --noEmit && npm run lint && npm run build)

smoke-test: ## Run end-to-end smoke test against running Observr stack
	@chmod +x scripts/smoke-test.sh
	@./scripts/smoke-test.sh

clean: ## Clean local build outputs (does not remove DB volumes)
	@rm -rf frontend/dist agents/nodejs-sdk/dist
	@find . -name "__pycache__" -type d -exec rm -rf {} + 2>/dev/null || true
