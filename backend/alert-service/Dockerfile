# Build stage
FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY shared/go.mod shared/go.sum ./backend/shared/
COPY alert-service/go.mod alert-service/go.sum ./backend/alert-service/

WORKDIR /app/backend/shared
RUN go mod download

WORKDIR /app/backend/alert-service
RUN go mod download

WORKDIR /app
COPY shared ./backend/shared
COPY alert-service ./backend/alert-service

WORKDIR /app/backend/alert-service
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o alert-service .

# Final stage
FROM alpine:3.20

RUN apk --no-cache add ca-certificates wget

RUN addgroup -g 1000 observer && \
    adduser -D -u 1000 -G observer observer

WORKDIR /app
RUN mkdir -p /data && chown -R observer:observer /app /data

COPY --from=builder /app/backend/alert-service/alert-service .
RUN chown observer:observer /app/alert-service

USER observer

EXPOSE 8082

HEALTHCHECK --interval=15s --timeout=5s --start-period=10s --retries=3 \
    CMD wget -qO- http://127.0.0.1:8082/health || exit 1

CMD ["./alert-service"]
