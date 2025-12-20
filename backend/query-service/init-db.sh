#!/bin/bash
# Database initialization script for Observr RBAC
# This script creates the PostgreSQL database and runs migrations

set -e

# Load environment variables
POSTGRES_URL=${POSTGRES_URL:-"postgresql://observer:observer123@localhost:5432/observer_auth?sslmode=disable"}
POSTGRES_HOST=${POSTGRES_HOST:-"localhost"}
POSTGRES_PORT=${POSTGRES_PORT:-"5432"}
POSTGRES_USER=${POSTGRES_USER:-"observer"}
POSTGRES_PASSWORD=${POSTGRES_PASSWORD:-"observer123"}
POSTGRES_DB=${POSTGRES_DB:-"observer_auth"}

echo "🔹 Initializing Observr RBAC database..."

# Check if database exists
if PGPASSWORD=$POSTGRES_PASSWORD psql -h $POSTGRES_HOST -p $POSTGRES_PORT -U $POSTGRES_USER -lqt | cut -d \| -f 1 | grep -qw $POSTGRES_DB; then
    echo "✅ Database '$POSTGRES_DB' already exists"
else
    echo "📝 Creating database '$POSTGRES_DB'..."
    PGPASSWORD=$POSTGRES_PASSWORD createdb -h $POSTGRES_HOST -p $POSTGRES_PORT -U $POSTGRES_USER $POSTGRES_DB
    echo "✅ Database created"
fi

# Run schema migration
echo "📝 Running schema migration..."
PGPASSWORD=$POSTGRES_PASSWORD psql -h $POSTGRES_HOST -p $POSTGRES_PORT -U $POSTGRES_USER -d $POSTGRES_DB -f migrations/001_initial_schema.sql
echo "✅ Schema created"

# Run seed data
echo "📝 Seeding default roles and permissions..."
PGPASSWORD=$POSTGRES_PASSWORD psql -h $POSTGRES_HOST -p $POSTGRES_PORT -U $POSTGRES_USER -d $POSTGRES_DB -f migrations/002_seed_data.sql
echo "✅ Seed data loaded"

echo "🎉 Database initialization complete!"
echo ""
echo "You can now start the query-service with:"
echo "  POSTGRES_URL=$POSTGRES_URL go run cmd/main.go"
