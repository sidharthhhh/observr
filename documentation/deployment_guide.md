# Deployment Guide: Local & Server Production

This guide explains how to deploy the Observr stack.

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
For local production, the default configuration in `docker-compose.yml` is sufficient.

For **Server Deployment**, ensure you update the environment variables (especially specific passwords and secrets) in `docker-compose.yml` or use a `.env` file.

**Important:** Update the `JWT_SECRET` in `query-service` environment variables for production.

### 3. Start the Stack
Run the following command to start all services in the background:

```bash
docker-compose up -d
```

### 4. Database Setup
The standard `docker-compose` setup automatically initializes the databases using the scripts in `backend/migrations`.

**If you are deploying manually (without Docker Compose) or need to reset/re-init databases:**
You can use the provided helper script:

```bash
# Ensure you have psql and clickhouse-client installed
./scripts/setup_databases.sh
```

### 5. Super Admin Access
A default Super Admin user is created automatically:
*   **Email**: `admin@gmail.com`
*   **Password**: `admin@123`
*   **Role**: Super Admin (Full Access)

**Security Note**: Change this password immediately after first login via the Settings page.

### 6. Accessing the Platform
*   **Dashboard**: [http://localhost:3000](http://localhost:3000)
*   **Ingestion Endpoint**: [http://localhost:8080](http://localhost:8080)

### 7. Integrating External Projects
To monitor *other* projects, point their SDKs to this instance.

#### Node.js Projects
Install the SDK:
```bash
npm install @sidharthhhh/nodejs-sdk
```

Configure the client:
```typescript
import { ObserverClient } from '@sidharthhhh/nodejs-sdk';

const observer = new ObserverClient({
  serviceName: 'my-other-project',
  environment: 'production',
  apiKey: 'YOUR_ORG_API_KEY', // Get this from Admin > Settings
  ingestUrl: 'http://localhost:8080' // Or your server IP
});
```

### 8. Maintenance
To stop the stack:
```bash
docker-compose down
```

To update the code and redeploy:
```bash
git pull
# Rebuild services to apply code changes
docker-compose up -d --build
```
