# activity-monitor

Open-schema **Discord webhook** sender with a **SQLite** audit log. POST arbitrary JSON that matches [Discord’s Execute Webhook](https://discord.com/developers/docs/resources/webhook#execute-webhook) body (`content`, `embeds`, `components`, `flags`, …). Every attempt is stored in the database. Exposed as **HTTP** and **MCP** in one binary.

## Run

```bash
export DISCORD_WEBHOOK_URL='https://discord.com/api/webhooks/…'   # optional default
go run ./cmd/activity-monitor
```

### Docker

Runtime user **1000:1000**; entrypoint `chown`s `DATA_DIR` so bind mounts match homelab volumes.

```bash
docker build -t activity-monitor .
docker run --rm -p 8080:8080 \
  -e DISCORD_WEBHOOK_URL='https://discord.com/api/webhooks/…' \
  -v /path/on/host/data:/data \
  activity-monitor
```

SQLite: only one process should write the DB at a time; additional containers should mount the same path as **1000:1000** and open read-only if possible.

GHCR: `ghcr.io/jaypyles/activity-monitor:latest`

## Environment

| Variable | Default | Description |
|----------|---------|-------------|
| `ADDR` | `:8080` | HTTP listen address |
| `DATA_DIR` | `data` | App data directory (SQLite file lives here) |
| `DATABASE_PATH` | `{DATA_DIR}/activity-monitor.db` | Optional override for the SQLite file path |
| `MCP_PATH` | `/mcp` | Streamable HTTP MCP endpoint |
| `DISCORD_WEBHOOK_URL` | _(empty)_ | Default webhook when requests omit `webhook_url` |

## REST API

| Method | Path | Action |
|--------|------|--------|
| `GET` | `/healthz` | Liveness |
| `POST` | `/api/v1/deliveries` | Send + persist |
| `GET` | `/api/v1/deliveries` | List history (`?limit=50`) |
| `GET` | `/api/v1/deliveries/{id}` | One record (full payload) |
| `POST` | `/api/v1/deliveries/{id}/resend` | Send stored payload again |
| `DELETE` | `/api/v1/deliveries/{id}` | Delete DB row only |

### Open schema (two shapes)

**Wrapped** — explicit `payload` object:

```json
{
  "label": "deploy",
  "wait": true,
  "payload": {
    "username": "Bot",
    "embeds": [
      {
        "title": "Shipped",
        "description": "Any embed fields Discord supports",
        "color": 5814783,
        "fields": [{ "name": "env", "value": "prod" }]
      }
    ]
  }
}
```

**Flat** — Discord fields at the top level (meta keys stripped):

```json
{
  "content": "fallback text",
  "embeds": [{ "title": "Hi" }]
}
```

Meta keys (never sent to Discord): `webhook_url`, `label`, `wait`, `thread_id`, `dry_run`, `notify`, `payload`.

Set `"notify": false` to **persist only** (SQLite status `saved`) without calling Discord. Webhook is optional in that mode. `dry_run` still requires a webhook and records `dry_run` status for test sends.

- `webhook_url` — overrides `DISCORD_WEBHOOK_URL`
- `dry_run: true` — SQLite only, no HTTP call to Discord
- `wait: true` — sets Discord `?wait=true` (returns message JSON when accepted)

```bash
curl -s -X POST localhost:8080/api/v1/deliveries \
  -H 'Content-Type: application/json' \
  -d '{"embeds":[{"title":"Hello from activity-monitor"}]}'
```

Failed Discord responses are still stored (`status: "failed"`); HTTP status **502** with the saved record body.

Stored webhook URLs are returned **token-masked** in API/MCP responses.

## MCP

Streamable HTTP at `http://localhost:8080/mcp`.

Tools: `send_discord_webhook`, `list_deliveries`, `get_delivery`, `resend_delivery`, `delete_delivery`

```json
{
  "mcpServers": {
    "activity-monitor": {
      "url": "http://127.0.0.1:8080/mcp"
    }
  }
}
```

## Claude Code skill

Project skill: [.claude/skills/activity-monitor/SKILL.md](.claude/skills/activity-monitor/SKILL.md). Symlink or copy into `~/.claude/skills/` to use globally, or invoke from this repo when Claude Code loads project skills.

## Layout

```
cmd/activity-monitor/     main
internal/api/             REST
internal/discord/         webhook client
internal/mcpserver/       MCP tools
internal/service/         send + persistence
internal/database/        GORM + SQLite
internal/models/          deliveries table
```