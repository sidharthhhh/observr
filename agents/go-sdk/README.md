# Observer Go SDK

The official Go SDK for the Observer API observability platform. Lightweight, non-intrusive instrumentation for Go web applications.

## Features

- ✅ **Zero Performance Impact**: < 1ms overhead, async background processing
- ✅ **Fail-Open Design**: Never crashes your application
- ✅ **Framework Support**: net/http, Gin, Echo
- ✅ **Auto Route Normalization**: `/users/123` → `/users/:id`
- ✅ **Ring Buffer**: Drops old events instead of consuming memory
- ✅ **Configurable**: Flexible configuration with sensible defaults
- ✅ **Thread-Safe**: Safe for concurrent use

## Installation

```bash
go get github.com/observer/go-sdk
```

## Quick Start

### net/http

```go
package main

import (
    "net/http"
    "github.com/observer/go-sdk/observer"
    "github.com/observer/go-sdk/observer/middleware"
)

func main() {
    // Create Observer client
    config := observer.DefaultConfig(
        "http://localhost:8080",      // Ingestion URL
        "your-api-key",                // API key
        "my-service",                  // Service name
        "production",                  // Environment
    )
    
    client, _ := observer.New(config)
    defer client.Close()
    
    // Create your handler
    mux := http.NewServeMux()
    mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
        w.Write([]byte("Hello!"))
    })
    
    // Wrap with Observer middleware
    handler := middleware.NetHTTP(client)(mux)
    
    http.ListenAndServe(":8080", handler)
}
```

### Gin

```go
package main

import (
    "github.com/gin-gonic/gin"
    "github.com/observer/go-sdk/observer"
    "github.com/observer/go-sdk/observer/middleware"
)

func main() {
    config := observer.DefaultConfig(
        "http://localhost:8080",
        "your-api-key",
        "my-service",
        "production",
    )
    
    client, _ := observer.New(config)
    defer client.Close()
    
    r := gin.Default()
    r.Use(middleware.Gin(client))
    
    r.GET("/users/:id", func(c *gin.Context) {
        c.JSON(200, gin.H{"id": c.Param("id")})
    })
    
    r.Run(":8080")
}
```

### Echo

```go
package main

import (
    "github.com/labstack/echo/v4"
    "github.com/observer/go-sdk/observer"
    "github.com/observer/go-sdk/observer/middleware"
)

func main() {
    config := observer.DefaultConfig(
        "http://localhost:8080",
        "your-api-key",
        "my-service",
        "production",
    )
    
    client, _ := observer.New(config)
    defer client.Close()
    
    e := echo.New()
    e.Use(middleware.Echo(client))
    
    e.GET("/users/:id", func(c echo.Context) error {
        return c.JSON(200, map[string]string{"id": c.Param("id")})
    })
    
    e.Start(":8080")
}
```

## Configuration

### Default Configuration

```go
config := observer.DefaultConfig(
    "http://localhost:8080",  // ingestURL
    "your-api-key",           // apiKey
    "my-service",             // serviceName
    "production",             // environment
)
```

### Custom Configuration

```go
config := observer.Config{
    IngestURL:     "http://observer-ingestion:8080",
    APIKey:        "your-api-key",
    ServiceName:   "my-service",
    Environment:   "production",
    BufferSize:    2000,              // Default: 1000
    FlushInterval: 2 * time.Second,   // Default: 1s
    MaxRetries:    5,                 // Default: 3
    Timeout:       10 * time.Second,  // Default: 5s
    Enabled:       true,              // Default: true
    OnError: func(err error) {
        log.Printf("Observer error: %v", err)
    },
}

client, err := observer.New(config)
```

## Configuration Options

| Option | Type | Default | Description |
|--------|------|---------|-------------|
| `IngestURL` | string | required | URL of Observer ingestion service |
| `APIKey` | string | required | API key for authentication |
| `ServiceName` | string | required | Name of your service |
| `Environment` | string | required | Environment (production, staging, etc.) |
| `BufferSize` | int | 1000 | Max events to buffer before dropping |
| `FlushInterval` | duration | 1s | How often to send events |
| `MaxRetries` | int | 3 | Max retry attempts for failed requests |
| `Timeout` | duration | 5s | HTTP request timeout |
| `Enabled` | bool | true | Enable/disable instrumentation |
| `OnError` | func(error) | nil | Custom error handler |

## How It Works

### 1. Request Tracking

When a request comes in, the middleware:
- Records start time
- Executes your handler
- Records end time and status code
- Normalizes the route path
- Sends event to Observer (async, non-blocking)

### 2. Route Normalization

Dynamic paths are automatically normalized to prevent high cardinality:

```
/users/123          → /users/:id
/posts/abc-def-123  → /posts/:id
/items/550e8400-... → /items/:id (UUIDs)
```

### 3. Async Processing

Events are buffered in memory and flushed periodically:
- Every 1 second (default)
- Or when buffer reaches 1000 events (default)

### 4. Fail-Open Design

If something goes wrong:
- Never panics your application
- Drops metrics instead of consuming memory
- Continues accepting requests even if Observer is down

## Manual Tracking

You can also track custom events:

```go
client.Track("GET", "/custom/endpoint", 200, 45.2)

// With error information
client.TrackWithError("POST", "/users", 500, 152.3, "DatabaseError")
```

## Performance

- **Overhead**: < 1ms per request
- **Memory**: ~50MB base + ~1KB per buffered event
- **CPU**: Minimal (background goroutine)
- **Network**: Batched requests every 1s

## Examples

See the [`examples/`](examples/) directory for complete working examples:

- [`examples/nethttp/`](examples/nethttp/) - net/http example
- [`examples/gin/`](examples/gin/) - Gin framework example
- [`examples/echo/`](examples/echo/) - Echo framework example

## Troubleshooting

### Events not appearing in dashboard

1. Check ingestion URL is correct
2. Verify API key is valid
3. Check network connectivity to ingestion service
4. Look for errors in logs (if `OnError` callback is set)

### High memory usage

- Reduce `BufferSize` (default: 1000)
- Reduce `FlushInterval` to flush more frequently

### Disable instrumentation

```go
config.Enabled = false
```

Or use environment variable:
```go
config.Enabled = os.Getenv("OBSERVER_ENABLED") == "true"
```

## License

MIT License - see [LICENSE](LICENSE) for details.

## Support

- GitHub Issues: [Report a bug](https://github.com/observer/go-sdk/issues)
- Documentation: [docs/](docs/)
