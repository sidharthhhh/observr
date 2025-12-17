# Build stage
FROM golang:1.21-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git

WORKDIR /app

# Copy all source code
COPY . .

# First download shared dependencies
WORKDIR /app/shared
RUN go mod tidy && go mod download

# Then download and build worker service
WORKDIR /app/worker-service
RUN go mod tidy && go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o worker-service ./cmd/main.go

# Final stage
FROM alpine:latest

# Install ca-certificates for HTTPS
RUN apk --no-cache add ca-certificates

# Create non-root user
RUN addgroup -g 1000 observer && \
    adduser -D -u 1000 -G observer observer

WORKDIR /app

# Copy binary from builder
COPY --from=builder /app/worker-service/worker-service .

# Change ownership
RUN chown -R observer:observer /app

# Switch to non-root user
USER observer

# Run the binary
CMD ["./worker-service"]
