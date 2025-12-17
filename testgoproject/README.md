# Test Go Project for Observr

This is a simple Go backend service instrumented with the Observr Go SDK. It serves as a verification tool to ensure the Observr platform is correctly ingesting and processing metrics from Go applications.

## Project Structure

- `main.go`: Contains the HTTP server, Observr SDK initialization, and a background load generator.
- `go.mod`: Go module definition.

## Setup & Running

1. **Prerequisites**:
   - Go 1.21+ installed.
   - Observr platform running locally (Ingestion Service at port 8080).

2. **Initialize Dependencies**:
   The project is configured to use the local SDK path.
   ```bash
   go mod tidy
   ```

3. **Run the Service**:
   ```bash
   go run main.go
   ```
   This will:
   - Start the HTTP server on port `8082`.
   - Start a background goroutine that sends 500 requests to itself.
   - Log progress to the console.

## Debugging

If you don't see data in the Observr Dashboard:

1. **Verify Ingestion**:
   Check the console logs of `go run main.go`. You should see "Sent X requests".
   If SDK fails, it will log "Observer SDK Error".

2. **Check ClickHouse**:
   Run the following command to verify data reached the database:
   ```bash
   docker exec observer-clickhouse clickhouse-client --query "SELECT count(*) FROM observer.api_metrics_raw WHERE service='test-go-service'"
   ```
