#!/bin/bash

# Observer Platform - Development Environment Setup
# Sets up the complete development environment

set -e

echo "🚀 Observer Platform - Development Setup"
echo "=========================================="
echo ""

# Check prerequisites
echo "📋 Checking prerequisites..."
command -v docker >/dev/null 2>&1 || { echo "❌ Docker is required but not installed. Aborting." >&2; exit 1; }
command -v docker-compose >/dev/null 2>&1 || { echo "❌ Docker Compose is required but not installed. Aborting." >&2; exit 1; }
echo "✅ Docker and Docker Compose found"
echo ""

# Create data directories
echo "📁 Creating data directories..."
mkdir -p data/clickhouse
mkdir -p data/redis
echo "✅ Data directories created"
echo ""

# Copy environment file
if [ ! -f .env ]; then
    echo "📝 Creating .env file from template..."
    cp .env.example .env
    echo "✅ .env file created (please update with your values)"
    echo ""
else
    echo "ℹ️  .env file already exists, skipping"
    echo ""
fi

# Start infrastructure services
echo "🐳 Starting infrastructure services (ClickHouse & Redis)..."
docker-compose up -d clickhouse redis
echo ""

# Wait for services to be healthy
echo "⏳ Waiting for services to be healthy..."
sleep 5
echo ""

# Run migrations
echo "📦 Running database migrations..."
bash scripts/run-migrations.sh
echo ""

# Print status
echo "📊 Service status:"
docker-compose ps
echo ""

# Print next steps
echo "✨ Development environment setup complete!"
echo ""
echo "📝 Next steps:"
echo "   1. Start backend services:"
echo "      cd backend/ingestion-service && go run cmd/main.go"
echo "      cd backend/worker-service && go run cmd/main.go"
echo "      cd backend/query-service && go run cmd/main.go"
echo ""
echo "   2. Start frontend:"
echo "      cd frontend && npm install && npm run dev"
echo ""
echo "   3. Test with example agent:"
echo "      cd agents/go-sdk/examples/nethttp && go run main.go"
echo ""
echo "   4. Access dashboard:"
echo "      http://localhost:3000"
echo ""
echo "Happy observing! 🎉"
