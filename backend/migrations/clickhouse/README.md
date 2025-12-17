# ClickHouse Migrations

This directory contains SQL migration files for the Observer platform's ClickHouse database schema.

## Migration Files

Migrations are numbered sequentially and execute in order:

1. **001_initial_schema.sql** - Creates base tables (api_metrics_raw, api_keys)
2. **002_materialized_views.sql** - Creates pre-aggregation views for fast queries

## Running Migrations

### Using Docker Compose

Migrations run automatically when the ClickHouse container starts:

```bash
docker-compose up -d clickhouse
```

### Manual Execution

```bash
# Using clickhouse-client
clickhouse-client --host localhost --port 9000 --user observer --password observer123 < 001_initial_schema.sql
clickhouse-client --host localhost --port 9000 --user observer --password observer123 < 002_materialized_views.sql

# Or using HTTP interface
cat 001_initial_schema.sql | curl 'http://localhost:8123/?user=observer&password=observer123' --data-binary @-
cat 002_materialized_views.sql | curl 'http://localhost:8123/?user=observer&password=observer123' --data-binary @-
```

### Using the migration script

```bash
./scripts/run-migrations.sh
```

## Schema Overview

### Raw Metrics Table
- **api_metrics_raw**: Stores individual API request metrics
  - Partitioned by day
  - 7-day retention
  - Ordered by (service, http_route, timestamp)

### Aggregated Tables
- **api_metrics_1min**: Pre-aggregated metrics per minute
  - Includes request count, error count, latency percentiles
  - 30-day retention
  
- **service_metrics_1min**: Service-level aggregations
  - Useful for service overview dashboard
  
- **route_stats_24h**: Route statistics for last 24 hours
  - For slow API detection

### Supporting Tables
- **api_keys**: Valid API keys for agent authentication

## Adding New Migrations

1. Create a new file with the next sequential number: `00X_description.sql`
2. Use `IF NOT EXISTS` clauses to make migrations idempotent
3. Add comments explaining the purpose of each object
4. Test locally before committing

## Rollback

ClickHouse doesn't support transactional DDL. To rollback:

1. Drop the created objects manually
2. Re-run previous migrations if needed

```sql
DROP TABLE IF EXISTS api_metrics_1min;
DROP VIEW IF EXISTS api_metrics_1min_mv;
-- etc.
```
