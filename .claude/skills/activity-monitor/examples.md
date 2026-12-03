# activity-monitor examples

Copy-paste payloads for `POST /api/v1/deliveries` or MCP `send_discord_webhook.payload`.

## Rich embed + label

```json
{
  "label": "incident-42",
  "webhook_url": "https://discord.com/api/webhooks/…",
  "payload": {
    "username": "Monitor",
    "embeds": [
      {
        "title": "Elevated error rate",
        "description": "5xx > 2% for 5m",
        "color": 15158332,
        "timestamp": "2026-12-03T20:00:00Z",
        "fields": [
          { "name": "Service", "value": "api", "inline": true },
          { "name": "Region", "value": "us-east", "inline": true }
        ],
        "footer": { "text": "activity-monitor" }
      }
    ]
  }
}
```

## Flat body (no `payload` wrapper)

```json
{
  "content": "@here rollback candidate",
  "embeds": [
    {
      "title": "v1.2.3 deployed",
      "url": "https://github.com/jaypyles/activity-monitor/commit/…",
      "color": 3066993
    }
  ]
}
```

## MCP `send_discord_webhook` arguments

```json
{
  "label": "nightly",
  "dry_run": false,
  "wait": false,
  "payload": {
    "embeds": [
      {
        "title": "Daily summary",
        "description": "All checks passed."
      }
    ]
  }
}
```

## Inspect after send

```bash
curl -sS "http://127.0.0.1:8080/api/v1/deliveries?limit=5"
curl -sS "http://127.0.0.1:8080/api/v1/deliveries/1"
```

Resend:

```bash
curl -sS -X POST "http://127.0.0.1:8080/api/v1/deliveries/1/resend"
```

## Discord limits (common failures)

- Max **10** embeds per message
- Embed **title** ≤ 256 chars; **description** ≤ 4096
- **field value** ≤ 1024; max **25** fields per embed
- Invalid `color` (use 0–16777215 decimal)

On 400 from Discord, fix payload and send a new delivery; use stored id only for debugging/resend.