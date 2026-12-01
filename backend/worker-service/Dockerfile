# Build stage
FROM golang:1.23-alpine AS builder

WORKDIR /app

# Copy module manifests first for dependency caching
COPY shared/go.mod shared/go.sum ./shared/
COPY worker-service/go.mod worker-service/go.sum ./worker-service/

WORKDIR /app/shared
RUN go mod download

WORKDIR /app/worker-service
RUN go mod download

# Copy source code and build
WORKDIR /app
COPY shared ./shared
COPY worker-service ./worker-service

WORKDIR /app/worker-service
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o worker-service ./cmd/main.go

# Final stage
FROM alpine:3.20

RUN apk --no-cache add ca-certificates

RUN addgroup -g 1000 observer && \
    adduser -D -u 1000 -G observer observer

WORKDIR /app

COPY --from=builder /app/worker-service/worker-service .
RUN chown -R observer:observer /app

USER observer

CMD ["./worker-service"]
