# Worker Service

The Worker Service consumes metric events from Redis Streams, batches them, and writes to ClickHouse for storage and aggregation.

## Architecture

```
Redis Streams → Worker Pool → Batch Processor → ClickHouse
```

## Features

- ✅ **Consumer Group**: Uses Redis consumer groups for distributed processing
- ✅ **Worker Pool**: Multiple workers process events concurrently
- ✅ **Batching**: Accumulates events and flushes based on size or time
- ✅ **Automatic Acknowledgment**: Acknowledges messages after successful write
- ✅ **Graceful Shutdown**: Flushes remaining events before exit
- ✅ **Error Handling**: Logs failed events for debugging
- ✅ **Connection Pooling**: Reuses ClickHouse connections

## Configuration

Environment variables:
- `REDIS_URL`: Redis connection URL
- `REDIS_STREAM_NAME`: Stream name to consume from (default: observer_telemetry)
- `REDIS_CONSUMER_GROUP`: Consumer group name (default: observer_workers)
- `CLICKHOUSE_URL`: ClickHouse HTTP endpoint
- `CLICKHOUSE_DATABASE`: Database name (default: observer)
- `CLICKHOUSE_USER`: Database user
- `CLICKHOUSE_PASSWORD`: Database password
- `BATCH_SIZE`: Maximum batch size (default: 1000)
- `FLUSH_INTERVAL_MS`: Flush interval in milliseconds (default: 1000)
- `WORKER_COUNT`: Number of worker goroutines (default: 4)
- `LOG_LEVEL`: Logging level (debug, info, warn, error)

## Running Locally

```bash
# Set environment variables
export REDIS_URL=redis://localhost:6379
export CLICKHOUSE_URL=http://localhost:8123
export CLICKHOUSE_USER=observer
export CLICKHOUSE_PASSWORD=observer123
export WORKER_COUNT=4
export BATCH_SIZE=1000
export LOG_LEVEL=info

# Run the service
go run cmd/main.go
```

## Docker

```bash
# Build
docker build -t observer/worker-service .

# Run
docker run \
  -e REDIS_URL=redis://redis:6379 \
  -e CLICKHOUSE_URL=http://clickhouse:8123 \
  -e CLICKHOUSE_USER=observer \
  -e CLICKHOUSE_PASSWORD=observer123 \
  observer/worker-service
```

## How It Works

### 1. Consumer Group
Workers join a Redis consumer group to distribute work. Each message is processed by only one worker.

### 2. Event Reading
Each worker reads up to 100 messages at a time from the stream using `XREADGROUP`.

### 3. Batching
Events are accumulated in a batch. The batch flushes when either:
- Batch size reaches `BATCH_SIZE` (e.g., 1000 events)
- Flush interval expires (e.g., 1 second)

### 4. Writing
Batches are written to ClickHouse using batch inserts for efficiency.

### 5. Acknowledgment
Messages are acknowledged (`XACK`) after successful write.

### 6. Error Handling
Failed messages are logged. Future enhancement: Dead letter queue.

## File Structure

```
worker-service/
├── cmd/
│   └── main.go              # Entry point
├── internal/
│   ├── consumer/
│   │   └── consumer.go      # Redis Stream consumer
│   ├── processor/
│   │   ├── batch.go         # Batch processor
│   │   └── transformer.go   # Event transformer
│   └── storage/
│       ├── writer.go        # Writer interface
│       └── clickhouse.go    # ClickHouse implementation
├── Dockerfile
├── go.mod
└── README.md
```

## Performance

- **Throughput**: 50,000+ events/second (4 workers, batch size 1000)
- **Latency**: ~ 1 second (due to batch flush interval)
- **Memory**: ~100MB base + ~1KB per queued event

## Scaling

### Horizontal Scaling
Deploy multiple instances. Redis consumer groups ensure each message is processed once.

```bash
# Scale to 3 instances
docker-compose up -d --scale worker-service=3
```

### Vertical Scaling
Increase `WORKER_COUNT` to use more CPU cores within a single instance.

## Monitoring

### Logs
Structured JSON logs include:
- Batch size
- Write duration
- Error messages
- Worker IDs

### Metrics (Future)
- Events processed per second
- Batch write latency
- Queue lag (pending messages)
- Error rate

## Troubleshooting

### Worker not consuming messages
- Check Redis connectivity: `redis-cli PING`
- Verify consumer group exists: `XINFO GROUPS observer_telemetry`
- Check stream has messages: `XLEN observer_telemetry`

### ClickHouse write failures
- Check ClickHouse connectivity
- Verify table exists: `SHOW TABLES FROM observer`
- Check disk space on ClickHouse server

### High memory usage
- Reduce `BATCH_SIZE`
- Reduce `FLUSH_INTERVAL_MS` to flush more frequently
- Reduce `WORKER_COUNT`

## Development

```bash
# Run tests
go test ./...

# Run with debug logging
LOG_LEVEL=debug go run cmd/main.go

# Check ClickHouse writes
clickhouse-client --query "SELECT count() FROM observer.api_metrics_raw"
```
