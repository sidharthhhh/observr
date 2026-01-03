# Deployment Guide: Local Production

This guide explains how to deploy the Observr stack on a local machine to act as a permanent monitoring server for other local development projects.

## Prerequisites
*   Docker & Docker Compose installed.
*   Git.
*   Ports `8080`, `8081`, `8082`, `3000`, `8123`, `9000` must be free.

## Deployment Steps

### 1. Clone & Setup
Clone the repository to a stable location on your machine.

```bash
git clone https://github.com/sidharthhhh/observr.git
cd observr
```

### 2. Configure Environment
For local production, the default configuration in `docker-compose.yml` is sufficient, but ensure:
*   **Persistence**: The `volumes` section ensures that ClickHouse and Redis data persist across restarts.
*   **Restart Policy**: Services are set to `restart: unless-stopped`, meaning they will auto-start if you reboot Docker or your machine.

### 3. Start the Stack
Run the following command to start all services in the background:

```bash
docker-compose up -d
```

Verify that all containers are running and healthy:

```bash
docker-compose ps
```

You should see `healthy` status for core services (ingestion, clickhouse, redis).

### 4. Accessing the Platform
*   **Dashboard**: [http://localhost:3000](http://localhost:3000)
*   **Ingestion Endpoint**: [http://localhost:8080](http://localhost:8080)

### 5. Integrating External Projects
To monitor *other* projects running on your local machine, you need to point their SDKs to this instance.

#### Node.js Projects
Install the SDK:
```bash
npm install observer-nodejs-sdk
```

Configure the client:
```typescript
import { ObserverClient } from 'observer-nodejs-sdk';

const observer = new ObserverClient({
  serviceName: 'my-other-project',
  environment: 'local',
  apiKey: 'dev_api_key_insecure_change_in_production', // Default key
  ingestionUrl: 'http://localhost:8080/api/v1/metrics' // Point to local Observr
});
```

**Note**: If your other project is *also* running in Docker, `localhost` might not work. Use `host.docker.internal` (Mac/Windows) or the host's IP address:
```typescript
ingestionUrl: 'http://host.docker.internal:8080/api/v1/metrics'
```

### 6. Maintenance
To stop the stack:
```bash
docker-compose down
```

To update the code and redeploy:
```bash
git pull
docker-compose up -d --build
```
