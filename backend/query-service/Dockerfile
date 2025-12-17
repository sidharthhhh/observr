# Build stage
FROM golang:1.21-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git

WORKDIR /app

# Copy necessary directories
COPY backend/shared backend/shared
COPY agents/go-sdk agents/go-sdk
COPY backend/query-service backend/query-service

# Download shared dependencies
WORKDIR /app/backend/shared
RUN go mod tidy && go mod download

# Download agent dependencies
WORKDIR /app/agents/go-sdk
RUN go mod tidy && go mod download

# Build query service
WORKDIR /app/backend/query-service
RUN go mod tidy && go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o query-service ./cmd/main.go

# Final stage
FROM alpine:latest

# Install ca-certificates and wget for health checks
RUN apk --no-cache add ca-certificates wget

# Create non-root user
RUN addgroup -g 1000 observer && \
    adduser -D -u 1000 -G observer observer

WORKDIR /app

# Copy binary from builder
COPY --from=builder /app/backend/query-service/query-service .

# Change ownership
RUN chown -R observer:observer /app

# Switch to non-root user
USER observer

EXPOSE 8081

# Run the binary
CMD ["./query-service"]
