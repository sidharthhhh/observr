FROM golang:1.21-alpine AS builder

WORKDIR /app

RUN apk add --no-cache build-base

# Copy shared module first to allow caching
COPY shared /app/backend/shared

# Copy service module
COPY alert-service /app/backend/alert-service

# Setup workdir for build
WORKDIR /app/backend/alert-service

# Build
RUN go mod download
RUN CGO_ENABLED=1 go build -o main .

# Run stage
FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/backend/alert-service/main .

# Install necessary runtime deps (e.g., ca-certificates for SMTP TLS)
RUN apk --no-cache add ca-certificates sqlite

EXPOSE 8082

CMD ["./main"]
