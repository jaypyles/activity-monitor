# activity-monitor

Single Go binary exposing a REST API and an MCP (Model Context Protocol) server over HTTP, backed by SQLite via [GORM](https://gorm.io).

## Run

```bash
go run ./cmd/activity-monitor
```

### Docker

```bash
docker build -t activity-monitor .
docker run --rm -p 8080:8080 -v activity-monitor-data:/data activity-monitor
```

Published images: `ghcr.io/jaypyles/activity-monitor` (see GitHub Actions on `main`).

```bash
docker run --rm -p 8080:8080 -v activity-monitor-data:/data ghcr.io/jaypyles/activity-monitor:latest
```

Environment variables:

| Variable | Default | Description |
|----------|---------|-------------|
| `ADDR` | `:8080` | HTTP listen address |
| `DATABASE_PATH` | `activity-monitor.db` | SQLite file path |
| `MCP_PATH` | `/mcp` | Streamable HTTP MCP endpoint |

## REST API

- `GET /healthz` — liveness
- `GET /api/v1/activities?limit=50` — list activities
- `GET /api/v1/activities/{id}` — get one
- `POST /api/v1/activities` — create (`title` required; optional `description`, `kind`, `started_at` RFC3339)
- `DELETE /api/v1/activities/{id}` — delete

Example:

```bash
curl -s -X POST localhost:8080/api/v1/activities \
  -H 'Content-Type: application/json' \
  -d '{"title":"Deep work","kind":"work"}'
```

## MCP

Streamable HTTP at `http://localhost:8080/mcp` (override with `MCP_PATH`).

Tools (same SQLite data as the REST API):

- `list_activities`
- `get_activity`
- `create_activity`
- `delete_activity`

### Cursor / Claude Desktop (stdio bridge)

For editors that expect a stdio MCP, use a small proxy or point the client at Streamable HTTP if supported. Example **mcp-remote** style config (client-dependent):

```json
{
  "mcpServers": {
    "activity-monitor": {
      "url": "http://127.0.0.1:8080/mcp"
    }
  }
}
```

## Layout

```
cmd/activity-monitor/     main
internal/api/             REST handlers (chi)
internal/mcpserver/       MCP tools
internal/service/         shared business logic
internal/database/        GORM + SQLite
internal/models/          GORM models
```