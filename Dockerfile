# github.com/mattn/go-sqlite3 requires CGO.
FROM golang:1.24-bookworm AS builder

ENV GOTOOLCHAIN=auto

RUN apt-get update && apt-get install -y --no-install-recommends \
    gcc libc6-dev libsqlite3-dev \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=1 GOOS=linux go build -ldflags="-s -w" -o /out/activity-monitor ./cmd/activity-monitor

FROM debian:bookworm-slim

RUN apt-get update && apt-get install -y --no-install-recommends \
    ca-certificates curl libsqlite3-0 \
    && rm -rf /var/lib/apt/lists/*

RUN useradd -r -u 10001 -m -d /data -s /usr/sbin/nologin app

COPY --from=builder /out/activity-monitor /usr/local/bin/activity-monitor

ENV ADDR=:8080 \
    DATABASE_PATH=/data/activity-monitor.db \
    MCP_PATH=/mcp

EXPOSE 8080

VOLUME ["/data"]

USER app
WORKDIR /data

HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD ["/usr/bin/curl", "-fsS", "http://127.0.0.1:8080/healthz"]

ENTRYPOINT ["/usr/local/bin/activity-monitor"]