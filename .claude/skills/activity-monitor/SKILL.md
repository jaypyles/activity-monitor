---
name: activity-monitor
description: >-
  Operate the activity-monitor service — open-schema Discord webhook delivery
  with SQLite history via REST or MCP. Use when sending Discord embeds/messages
  through this repo, configuring DISCORD_WEBHOOK_URL, calling /api/v1/deliveries,
  wiring MCP to localhost, dry-run testing, resending stored payloads, or running
  the Docker/GHCR image.
when_to_use: >-
  User mentions activity-monitor, Discord webhook embeds with persistence, MCP
  send_discord_webhook, deliveries API, ghcr.io/jaypyles/activity-monitor, or
  wants agents to post structured Discord notifications via this app.
---

# activity-monitor

Single Go binary: **forward arbitrary Discord Execute Webhook JSON** to a webhook, **persist every attempt** in SQLite. Surfaces: **REST** (`/api/v1/deliveries`) and **MCP** (streamable HTTP).

Repo: https://github.com/jaypyles/activity-monitor

## What this is (and is not)

| In scope | Out of scope |
|----------|--------------|
| Webhook `POST` with `content`, `embeds`, `components`, `flags`, etc. | Discord Bot token / gateway APIs |
| Audit log in SQLite (`deliveries` table) | Editing or deleting messages already in Discord |
| Default webhook via env or per-request override | Guessing or inventing webhook URLs/tokens |

Treat webhook URLs as secrets. Never log or echo full tokens; API responses mask the token segment.

## Quick start

**Local**

```bash
export DISCORD_WEBHOOK_URL='https://discord.com/api/webhooks/ID/TOKEN'
go run ./cmd/activity-monitor
```

**Container**

```bash
docker run --rm -p 8080:8080 \
  -e DISCORD_WEBHOOK_URL="$DISCORD_WEBHOOK_URL" \
  -v activity-monitor-data:/data \
  ghcr.io/jaypyles/activity-monitor:latest
```

**MCP (Claude Code / Cursor)** — server must be running; add to MCP config:

```json
{
  "mcpServers": {
    "activity-monitor": {
      "url": "http://127.0.0.1:8080/mcp"
    }
  }
}
```

Health: `GET http://127.0.0.1:8080/healthz` → `{"status":"ok"}`

## Environment

| Variable | Default | Meaning |
|----------|---------|---------|
| `ADDR` | `:8080` | Listen address |
| `DATA_DIR` | `data` | App data folder; DB defaults to `{DATA_DIR}/activity-monitor.db` |
| `MCP_PATH` | `/mcp` | MCP streamable HTTP path |
| `DISCORD_WEBHOOK_URL` | empty | Default webhook if request omits `webhook_url` |

If neither env nor request provides a webhook, send fails with `invalid input`.

## Open schema (critical)

Meta fields are **stripped** and never sent to Discord:

`webhook_url`, `label`, `wait`, `thread_id`, `dry_run`, `notify`, `payload`

`notify: false` → save to SQLite with status `saved`, no Discord call (webhook optional). Unlike `dry_run`, meant for production audit trails (e.g. n8n workflows that should not ping Discord).

Two valid REST body shapes:

1. **Wrapped** — Discord JSON under `payload`:

```json
{
  "label": "deploy",
  "wait": true,
  "payload": {
    "embeds": [{ "title": "Shipped", "color": 5814783 }]
  }
}
```

2. **Flat** — Discord fields at top level; meta keys removed, remainder forwarded:

```json
{
  "content": "optional fallback",
  "embeds": [{ "title": "Hi", "description": "…" }]
}
```

| Meta | Effect |
|------|--------|
| `dry_run: true` | SQLite only; no HTTP to Discord — use for tests |
| `wait: true` | Discord `?wait=true` |
| `thread_id` | Discord `thread_id` query param |
| `webhook_url` | Overrides `DISCORD_WEBHOOK_URL` |

Payload must be a **non-empty JSON object**. Use [Discord Execute Webhook](https://discord.com/developers/docs/resources/webhook#execute-webhook) field names.

## REST API

| Method | Path | Purpose |
|--------|------|---------|
| `POST` | `/api/v1/deliveries` | Send (+ save) |
| `GET` | `/api/v1/deliveries?limit=50` | List history |
| `GET` | `/api/v1/deliveries/{id}` | Full record + payload |
| `POST` | `/api/v1/deliveries/{id}/resend` | Re-send stored JSON |
| `DELETE` | `/api/v1/deliveries/{id}` | Delete DB row only |

**Success:** `POST` → `201` + delivery object (`status`: `sent` | `dry_run`).

**Discord rejected:** row still saved with `status: failed`; HTTP **502** + same body — read `error` / `discord_response`.

**Example (live send)**

```bash
curl -sS -X POST "http://127.0.0.1:8080/api/v1/deliveries" \
  -H 'Content-Type: application/json' \
  -d '{"embeds":[{"title":"Hello","color":5814783}]}'
```

**Example (safe test)**

```bash
curl -sS -X POST "http://127.0.0.1:8080/api/v1/deliveries" \
  -H 'Content-Type: application/json' \
  -d '{"dry_run":true,"label":"preview","payload":{"embeds":[{"title":"Preview"}]}}'
```

## MCP tools

Prefer MCP when the client already connects to `activity-monitor`:

| Tool | Use |
|------|-----|
| `send_discord_webhook` | `payload` (required object), optional `webhook_url`, `label`, `wait`, `thread_id`, `dry_run` |
| `list_deliveries` | `limit` (default 50) |
| `get_delivery` | `id` |
| `resend_delivery` | `id` |
| `delete_delivery` | `id` |

`send_discord_webhook` requires `payload` as a JSON object (not wrapped in REST meta — pass Discord fields inside `payload`).

## Agent workflow

1. Confirm server up (`/healthz` or MCP connect).
2. Confirm webhook: env `DISCORD_WEBHOOK_URL` or explicit `webhook_url` (ask user if missing).
3. **`dry_run: true`** when validating shape; then send without `dry_run`.
4. Build embeds per Discord limits (e.g. max 10 embeds, field value length).
5. On failure: `GET /api/v1/deliveries/{id}` or `get_delivery` — inspect `error`, `discord_response`.
6. Retry same content: `resend_delivery` or `POST .../resend`.

## Code map (when changing this repo)

```
cmd/activity-monitor/main.go   wiring
internal/api/deliveries.go   open-schema parse + REST
internal/service/delivery.go send + SQLite
internal/discord/webhook.go  HTTP to Discord
internal/mcpserver/          MCP tools
internal/models/delivery.go  GORM model
```

Extend behavior in `DeliveryService` + API/MCP together; keep REST and MCP parity.

## More examples

See [examples.md](examples.md) for embed patterns (fields, author, footer, components note).