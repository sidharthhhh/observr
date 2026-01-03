# System Design & Architecture

## Overview
Observr is a high-performance observability platform designed to ingest, process, and visualize HTTP metrics from microservices. It follows a decoupled microservices architecture to ensure scalability and reliability.

## Architecture Diagram

```mermaid
graph TD
    Client[Node.js SDK / Go SDK] -->|HTTP POST JSON| IngestionLB[Ingestion Service Load Balancer]
    IngestionLB --> Ingestion[Ingestion Service]
    
    subgraph Data Pipeline
        Ingestion -->|Writes| Redis[Redis Streams]
        Redis -->|Consumes| Worker[Worker Service]
        Worker -->|Batches Inserts| ClickHouse[ClickHouse DB]
    end
    
    subgraph Control Plane
        Frontend[React Dashboard] -->|Queries| QueryAPI[Query Service]
        QueryAPI -->|Reads| ClickHouse
        QueryAPI -->|Auth/Cache| Redis
        QueryAPI -->|RBAC| Postgres[Postgres Auth DB]
    end
    
    subgraph Alerting
        AlertService[Alert Service] -->|Polles| ClickHouse
        AlertService -->|Sends| Email[SMTP Server]
    end
```

## System Components

### 1. SDKs (Agents)
*   **Role**: Intercept HTTP requests in client applications (Node.js/Go) and collect telemetry data.
*   **Data**: Latency, Status Codes, Routes, Methods, Service Name, Environment.
*   **Mechanism**: Buffers metrics locally and pushes them asynchronously to the Ingestion Service to avoid blocking the main application flow.

### 2. Ingestion Service
*   **Stack**: Go (Golang)
*   **Role**: High-throughput entry point for metrics.
*   **Responsibility**:
    *   Validates API Keys.
    *   Accepts metric payloads.
    *   Immediately writes data to a **Redis Stream** (`observer_telemetry`) for asynchronous processing.
*   **Design Choice**: Using Redis Streams decouples ingestion from storage, allowing the ingestion service to handle spikes in traffic without waiting for database writes.

### 3. Redis (Message Broker & Cache)
*   **Role**: 
    *   **Buffer**: Temporary storage for raw metrics (Stream).
    *   **Cache**: Caching query results for the dashboard.
*   **Persistence**: AOF enabled for durability.

### 4. Worker Service
*   **Stack**: Go
*   **Role**: Background processor.
*   **Responsibility**:
    *   Consumes messages from Redis Streams via Consumer Groups.
    *   Batches records (e.g., 2000 records or 1-second interval).
    *   Bulk inserts data into **ClickHouse**.
*   **Scalability**: Can run multiple replicas to increase throughput.

### 5. ClickHouse (Storage Engine)
*   **Role**: Primary data store for observability data.
*   **Design Choice**: Columnar database optimized for OLAP (Online Analytical Processing) queries, making it ideal for aggregating millions of log lines/metrics for dashboards.

### 6. Query Service
*   **Stack**: Go
*   **Role**: Backend for the Frontend Dashboard.
*   **Responsibility**:
    *   Provides REST/GraphQL APIs for the UI.
    *   Translates UI filters into optimized ClickHouse SQL queries.
    *   Handles User Authentication and Role-Based Access Control (RBAC) using **Postgres**.

### 7. Postgres
*   **Role**: Relational database for metadata.
*   **Data**: Users, Organizations, API Keys, Permissions.

### 8. Frontend Dashboard
*   **Stack**: React, Vite, Tailwind CSS.
*   **Role**: User Interface for visualizing latency, error rates, and request volumes.

## Key Design Principles
1.  **Async Processing**: Critical path (Ingestion) is decoupled from Storage via Redis.
2.  **Batching**: Writes to ClickHouse are always batched to maximize insertion performance.
3.  **Columnar Storage**: Using ClickHouse allows for sub-second aggregations over massive datasets.
4.  **Stateless Services**: Ingestion and Query services are stateless and can be horizontally scaled.
