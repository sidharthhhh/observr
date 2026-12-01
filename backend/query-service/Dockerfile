# Build stage
FROM golang:1.23-alpine AS builder

WORKDIR /app

# Copy module manifests first for dependency caching
COPY backend/shared/go.mod backend/shared/go.sum ./backend/shared/
COPY agents/go-sdk/go.mod agents/go-sdk/go.sum ./agents/go-sdk/
COPY backend/query-service/go.mod backend/query-service/go.sum ./backend/query-service/

WORKDIR /app/backend/shared
RUN go mod download

WORKDIR /app/agents/go-sdk
RUN go mod download

WORKDIR /app/backend/query-service
RUN go mod download

# Copy full source code and build
WORKDIR /app
COPY backend/shared ./backend/shared
COPY agents/go-sdk ./agents/go-sdk
COPY backend/query-service ./backend/query-service

WORKDIR /app/backend/query-service
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o query-service ./cmd/main.go

# Final stage
FROM alpine:3.20

RUN apk --no-cache add ca-certificates wget

RUN addgroup -g 1000 observer && \
    adduser -D -u 1000 -G observer observer

WORKDIR /app

COPY --from=builder /app/backend/query-service/query-service .
RUN chown -R observer:observer /app

USER observer

EXPOSE 8081

HEALTHCHECK --interval=15s --timeout=5s --start-period=15s --retries=3 \
    CMD wget -qO- http://127.0.0.1:8081/health || exit 1

CMD ["./query-service"]
