# github.com/mattn/go-sqlite3 requires CGO.
FROM golang:1.24-alpine AS builder

ENV GOTOOLCHAIN=auto

RUN apk add --no-cache gcc musl-dev sqlite-dev

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=1 GOOS=linux go build -ldflags="-s -w" -o /out/activity-monitor ./cmd/activity-monitor

FROM alpine:3.22

RUN apk add --no-cache ca-certificates curl sqlite-libs su-exec \
    && addgroup -g 1000 -S app \
    && adduser -S -D -u 1000 -G app -h /data app

ENV APP_UID=1000 \
    APP_GID=1000

COPY --from=builder /out/activity-monitor /usr/local/bin/activity-monitor
COPY docker-entrypoint.sh /usr/local/bin/docker-entrypoint.sh
RUN chmod +x /usr/local/bin/docker-entrypoint.sh

ENV ADDR=:8080 \
    DATA_DIR=/data \
    MCP_PATH=/mcp

EXPOSE 8080

VOLUME ["/data"]

WORKDIR /data

HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD ["/usr/bin/curl", "-fsS", "http://127.0.0.1:8080/healthz"]

ENTRYPOINT ["/usr/local/bin/docker-entrypoint.sh"]
CMD ["/usr/local/bin/activity-monitor"]