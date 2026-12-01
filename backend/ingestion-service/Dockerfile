# Build stage
FROM golang:1.25-alpine AS builder

WORKDIR /app

# Copy module manifests first for dependency caching
COPY shared/go.mod shared/go.sum ./shared/
COPY ingestion-service/go.mod ingestion-service/go.sum ./ingestion-service/

WORKDIR /app/shared
RUN go mod download

WORKDIR /app/ingestion-service
RUN go mod download

# Copy source code and build
WORKDIR /app
COPY shared ./shared
COPY ingestion-service ./ingestion-service

WORKDIR /app/ingestion-service
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o ingestion-service ./cmd/main.go

# Final stage
FROM alpine:3.20

RUN apk --no-cache add ca-certificates wget

RUN addgroup -g 1000 observer && \
    adduser -D -u 1000 -G observer observer

WORKDIR /app

COPY --from=builder /app/ingestion-service/ingestion-service .
RUN chown -R observer:observer /app

USER observer

EXPOSE 8080

HEALTHCHECK --interval=15s --timeout=5s --start-period=10s --retries=3 \
    CMD wget -qO- http://127.0.0.1:8080/health || exit 1

CMD ["./ingestion-service"]
