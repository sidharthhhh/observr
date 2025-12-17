# Observer Python SDK

The official Python SDK for the Observer API observability platform. Lightweight, non-intrusive instrumentation for Python web applications.

## Features

- ✅ **Python 3.8+**: Modern Python with type hints
- ✅ **Zero Performance Impact**: Async background processing with threading
- ✅ **Fail-Open Design**: Never crashes your application
- ✅ **Framework Support**: FastAPI, Flask, Django, Starlette
- ✅ **Auto Route Normalization**: `/users/123` → `/users/:id`
- ✅ **Thread-Safe**: Safe for concurrent requests
- ✅ **Context Manager**: Clean resource management

## Installation

```bash
pip install observer-sdk
```

With framework extras:
```bash
# For FastAPI
pip install observer-sdk[fastapi]

# For Flask
pip install observer-sdk[flask]

# For Django
pip install observer-sdk[django]
```

## Quick Start

### FastAPI

```python
from fastapi import FastAPI
from observer import ObserverClient, ObserverConfig
from observer.middleware.fastapi import ObserverFastAPIMiddleware

# Create Observer client
config = ObserverConfig(
    ingest_url="http://localhost:8080",
    api_key="your-api-key",
    service_name="my-service",
    environment="production",
)

client = ObserverClient(config)

# Create FastAPI app
app = FastAPI()

# Add Observer middleware
app.add_middleware(ObserverFastAPIMiddleware, client=client)

@app.get("/users/{user_id}")
async def get_user(user_id: int):
    return {"user_id": user_id}

# Run with: uvicorn main:app
```

### Flask

```python
from flask import Flask
from observer import ObserverClient, ObserverConfig
from observer.middleware.flask import observer_flask_middleware

config = ObserverConfig(
    ingest_url="http://localhost:8080",
    api_key="your-api-key",
    service_name="my-service",
    environment="production",
)

client = ObserverClient(config)

app = Flask(__name__)
observer_flask_middleware(app, client)

@app.route("/users/<int:user_id>")
def get_user(user_id):
    return {"user_id": user_id}

# Run with: python main.py
if __name__ == "__main__":
    try:
        app.run()
    finally:
        client.close()
```

### ASGI (Starlette, Quart, etc.)

```python
from observer.middleware.asgi import ObserverASGIMiddleware

app = ObserverASGIMiddleware(app, client)
```

### WSGI (Django, Bottle, etc.)

```python
from observer.middleware.wsgi import ObserverWSGIMiddleware

application = ObserverWSGIMiddleware(application, client)
```

## Configuration

### Full Configuration

```python
from observer import ObserverClient, ObserverConfig

config = ObserverConfig(
    # Required
    ingest_url="http://localhost:8080",
    api_key="your-api-key",
    service_name="my-service",
    environment="production",
    
    # Optional
    buffer_size=2000,              # Default: 1000
    flush_interval_seconds=2.0,    # Default: 1.0
    max_retries=5,                 # Default: 3
    timeout_seconds=10.0,          # Default: 5.0
    enabled=True,                  # Default: True
    on_error=lambda e: print(f"Error: {e}"),
)

client = ObserverClient(config)
```

## Configuration Options

| Option | Type | Default | Description |
|--------|------|---------|-------------|
| `ingest_url` | str | required | URL of Observer ingestion service |
| `api_key` | str | required | API key for authentication |
| `service_name` | str | required | Name of your service |
| `environment` | str | required | Environment (production, staging, etc.) |
| `buffer_size` | int | 1000 | Max events to buffer before dropping |
| `flush_interval_seconds` | float | 1.0 | How often to send events (seconds) |
| `max_retries` | int | 3 | Max retry attempts for failed requests |
| `timeout_seconds` | float | 5.0 | HTTP request timeout (seconds) |
| `enabled` | bool | True | Enable/disable instrumentation |
| `on_error` | callable | None | Custom error handler |

## Context Manager

Use the client as a context manager for automatic cleanup:

```python
with ObserverClient(config) as client:
    # Use client
    pass
# Automatically flushes and closes
```

## Manual Tracking

Track custom events manually:

```python
client.track("GET", "/custom/endpoint", 200, 45.2)

# With error information
client.track_with_error("POST", "/users", 500, 152.3, "DatabaseError")
```

## How It Works

### 1. Request Tracking

The middleware:
- Records start time before request
- Executes your handler
- Records end time and status code
- Normalizes route path
- Sends event to Observer (async, non-blocking)

### 2. Route Normalization

Dynamic paths are automatically normalized:

```
/users/123          → /users/:id
/posts/abc-def-123  → /posts/:id
/items/550e8400-... → /items/:id (UUIDs)
```

### 3. Background Processing

Events are buffered in memory and flushed:
- Every 1 second (default)
- Or when buffer reaches 1000 events (default)
- Uses a background daemon thread

### 4. Fail-Open Design

If something goes wrong:
- Never raises exceptions in your handlers
- Drops metrics instead of consuming memory
- Continues accepting requests even if Observer is down

## Examples

See the [`examples/`](examples/) directory for complete working examples:

- [`examples/fastapi/`](examples/fastapi/) - FastAPI example
- [`examples/flask/`](examples/flask/) - Flask example

## Performance

- **Overhead**: Minimal (background thread)
- **Memory**: ~50MB base + buffer
- **CPU**: Minimal (daemon thread)
- **Network**: Batched requests every 1s

## Type Hints

This SDK includes full type hints for better IDE support:

```python
from observer import ObserverClient, ObserverConfig

config: ObserverConfig = ObserverConfig(
    ingest_url="http://localhost:8080",
    api_key="your-api-key",
    service_name="my-service",
    environment="production",
)

client: ObserverClient = ObserverClient(config)
```

## Troubleshooting

### Events not appearing in dashboard

1. Check `ingest_url` is correct
2. Verify `api_key` is valid
3. Check network connectivity
4. Look for errors (use `on_error` callback)

### High memory usage

- Reduce `buffer_size`
- Reduce `flush_interval_seconds` to flush more frequently

### Disable instrumentation

```python
config = ObserverConfig(
    # ...
    enabled=False,
)
```

Or use environment variable:
```python
import os
config = ObserverConfig(
    # ...
    enabled=os.getenv("OBSERVER_ENABLED") == "true",
)
```

## License

MIT License - see [LICENSE](LICENSE) for details.

## Support

- GitHub Issues: [Report a bug](https://github.com/observer/python-sdk/issues)
- Documentation: [docs/](docs/)
