# Observr Production Deployment Guide

This guide provides step-by-step instructions for deploying the Observr SaaS platform to a production server.

## 1. Server Prerequisites

Ensure your server meets the following requirements:
*   **OS**: Linux (Ubuntu 20.04/22.04 LTS recommended)
*   **CPU**: 2+ Cores
*   **RAM**: 8GB+ (ClickHouse and multiple services require memory)
*   **Disk**: 50GB+ SSD
*   **Software**:
    *   [Docker Engine](https://docs.docker.com/engine/install/)
    *   [Docker Compose](https://docs.docker.com/compose/install/)

## 2. Configuration (`.env`)

Create a `.env` file in the project root to store sensitive configuration. **Do not commit this file to version control.**

```bash
# General
SERVER_PORT=8080
LOG_LEVEL=info

# Database Credentials
# Change these for production!
POSTGRES_USER=observer
POSTGRES_PASSWORD=strong_postgres_password
POSTGRES_DB=observer_auth

CLICKHOUSE_USER=observer
CLICKHOUSE_PASSWORD=strong_clickhouse_password
CLICKHOUSE_DB=observer

# Redis
REDIS_PASSWORD=strong_redis_password

# Authentication
# Generate a random string: openssl rand -base4 32
JWT_SECRET=your_production_jwt_secret_key

# Email (SMTP) - Required for User Invites
SMTP_HOST=smtp.gmail.com
SMTP_PORT=587
SMTP_USER=your_email@gmail.com
SMTP_PASS=your_app_specific_password

# Frontend
VITE_API_URL=https://observr.yourdomain.com
```

## 3. Production `docker-compose.yml` Adjustments

Update your `docker-compose.yml` to use these environment variables and restart policies.

### Key Changes for Production:
1.  **Passwords**: Use `${VARIABLE}` syntax to pull from `.env`.
2.  **Ports**: Only expose the Ingestion Service (8080) and Frontend (80/443 via reverse proxy) to the internet. Keep Database ports (5432, 8123, 6379) closed or restricted to localhost.
3.  **Volumes**: Ensure volumes are persistent (already configured).

## 4. Deployment Steps

1.  **Clone the Repository**:
    ```bash
    git clone https://github.com/your-repo/observr.git
    cd observr
    ```

2.  **Set Environment Variables**:
    Create the `.env` file as described above.

3.  **Build and Run**:
    ```bash
    docker-compose up -d --build
    ```

4.  **Verify Services**:
    ```bash
    docker-compose ps
    ```
    Ensure all containers (`ingestion`, `worker`, `query`, `frontend`, databases) are "Up" and healthy.

5.  **Initialize Data**:
    *   The migrations should run automatically.
    *   Create the initial Admin account directly in the database or via a registration script if public registration is enabled.

## 5. Integrating User Backends (Client Configuration)

Users who want to monitor their applications using Observr need to configure their SDKs to point to your production server.

### Go SDK Example

```go
package main

import (
	"github.com/observer/go-sdk/observer"
	"time"
)

func main() {
	// Configure the SDK to point to your production ingestion URL
	cfg := observer.Config{
		ServiceName:    "my-production-app",
		ServiceVersion: "1.0.0",
		APIKey:         "pk_prod_1234567890", // API Key from Observr Dashboard
		// IMPORTANT: Point to your production server address
		IngestionURL:   "https://observr.yourdomain.com/api/v1/ingest", 
		BatchSize:      100,
		FlushInterval:  5 * time.Second,
	}

	// Initialize the SDK
	if err := observer.Init(cfg); err != nil {
		panic(err)
	}
	
	// ... your application code ...
}
```

### Node.js SDK Example

```javascript
const observer = require('observer-node-sdk');

observer.init({
  serviceName: 'my-production-app',
  apiKey: 'pk_prod_1234567890', // API Key from Observr Dashboard
  // IMPORTANT: Point to your production server address
  ingestionUrl: 'https://observr.yourdomain.com/api/v1/ingest',
});

// ... your application code ...
```

## 6. Security Checks

*   **SSL/TLS**: Use a reverse proxy like **Nginx** or **Caddy** to handle HTTPS/SSL termination. Never expose HTTP directly in production.
*   **Firewall**: Configure `ufw` or your cloud provider's firewall to allow only ports 80, 443, and 22 (SSH). Block external access to ports 5432, 8123, 9000, 6379.
*   **Backups**: Set up regular backups for the `postgres-data` and `clickhouse-data` Docker volumes.
