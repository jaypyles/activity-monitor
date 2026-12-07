package mcpserver

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jaypyles/activity-monitor/internal/discord"
	"github.com/jaypyles/activity-monitor/internal/models"
	"github.com/jaypyles/activity-monitor/internal/service"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// New builds an MCP server for Discord webhook delivery and history.
func New(svc *service.DeliveryService) *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{
		Name:    "activity-monitor",
		Version: "0.2.0",
	}, nil)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "send_discord_webhook",
		Description: "Send an open-schema Discord webhook payload (embeds, content, components, etc.) and persist it to SQLite",
	}, sendDiscordTool(svc))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_deliveries",
		Description: "List recent Discord webhook deliveries saved in SQLite",
	}, listDeliveriesTool(svc))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_delivery",
		Description: "Get one stored delivery by id",
	}, getDeliveryTool(svc))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "resend_delivery",
		Description: "Re-send a stored payload to its webhook",
	}, resendDeliveryTool(svc))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "delete_delivery",
		Description: "Delete a stored delivery record (does not delete Discord messages)",
	}, deleteDeliveryTool(svc))

	return server
}

type sendDiscordParams struct {
	WebhookURL string          `json:"webhook_url" jsonschema:"Discord webhook URL; optional if DISCORD_WEBHOOK_URL is set"`
	Label      string          `json:"label" jsonschema:"Optional label stored in SQLite only"`
	Wait       bool            `json:"wait" jsonschema:"If true, Discord returns the created message (wait=true)"`
	ThreadID   string          `json:"thread_id" jsonschema:"Optional forum/thread id query parameter"`
	DryRun     bool            `json:"dry_run" jsonschema:"If true, only persist without calling Discord"`
	Notify     *bool           `json:"notify,omitempty" jsonschema:"If false, persist without calling Discord (default true)"`
	Payload    json.RawMessage `json:"payload" jsonschema:"Required JSON object forwarded verbatim to Discord (content, embeds, components, flags, …)"`
}

type sendDiscordOutput struct {
	Delivery deliveryView `json:"delivery"`
}

func sendDiscordTool(svc *service.DeliveryService) mcp.ToolHandlerFor[sendDiscordParams, sendDiscordOutput] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, params sendDiscordParams) (*mcp.CallToolResult, sendDiscordOutput, error) {
		skipNotify := false
		if params.Notify != nil && !*params.Notify {
			skipNotify = true
		}
		row, err := svc.Send(ctx, service.SendInput{
			WebhookURL: params.WebhookURL,
			Label:      params.Label,
			Wait:       params.Wait,
			ThreadID:   params.ThreadID,
			DryRun:     params.DryRun,
			SkipNotify: skipNotify,
			Payload:    params.Payload,
		})
		out := sendDiscordOutput{Delivery: toView(row)}
		if errors.Is(err, service.ErrInvalidInput) {
			return nil, out, err
		}
		if err != nil {
			return textResult("delivery %d saved with status %s: %v", row.ID, row.Status, err), out, nil
		}
		if row.Status == models.DeliveryStatusSaved {
			return textResult("delivery %d saved (notify=false)", row.ID), out, nil
		}
		return textResult("delivery %d sent", row.ID), out, nil
	}
}

type listDeliveriesParams struct {
	Limit int `json:"limit" jsonschema:"Max rows (default 50)"`
}

type listDeliveriesOutput struct {
	Deliveries []deliveryView `json:"deliveries"`
}

func listDeliveriesTool(svc *service.DeliveryService) mcp.ToolHandlerFor[listDeliveriesParams, listDeliveriesOutput] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, params listDeliveriesParams) (*mcp.CallToolResult, listDeliveriesOutput, error) {
		limit := params.Limit
		if limit <= 0 {
			limit = 50
		}
		rows, err := svc.List(ctx, limit)
		if err != nil {
			return nil, listDeliveriesOutput{}, err
		}
		out := listDeliveriesOutput{Deliveries: toViews(rows)}
		return textResult("listed %d deliveries", len(rows)), out, nil
	}
}

type getDeliveryParams struct {
	ID uint `json:"id" jsonschema:"Delivery id"`
}

type getDeliveryOutput struct {
	Delivery deliveryView `json:"delivery"`
}

func getDeliveryTool(svc *service.DeliveryService) mcp.ToolHandlerFor[getDeliveryParams, getDeliveryOutput] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, params getDeliveryParams) (*mcp.CallToolResult, getDeliveryOutput, error) {
		if params.ID == 0 {
			return nil, getDeliveryOutput{}, errors.New("id is required")
		}
		row, err := svc.Get(ctx, params.ID)
		if err != nil {
			return nil, getDeliveryOutput{}, err
		}
		out := getDeliveryOutput{Delivery: toView(row)}
		return textResult("delivery %d", row.ID), out, nil
	}
}

type resendDeliveryParams struct {
	ID uint `json:"id" jsonschema:"Delivery id"`
}

type resendDeliveryOutput struct {
	Delivery deliveryView `json:"delivery"`
}

func resendDeliveryTool(svc *service.DeliveryService) mcp.ToolHandlerFor[resendDeliveryParams, resendDeliveryOutput] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, params resendDeliveryParams) (*mcp.CallToolResult, resendDeliveryOutput, error) {
		if params.ID == 0 {
			return nil, resendDeliveryOutput{}, errors.New("id is required")
		}
		row, err := svc.Resend(ctx, params.ID)
		out := resendDeliveryOutput{Delivery: toView(row)}
		if err != nil {
			return textResult("resend delivery %d: %v", row.ID, err), out, nil
		}
		return textResult("resent delivery %d", row.ID), out, nil
	}
}

type deleteDeliveryParams struct {
	ID uint `json:"id" jsonschema:"Delivery id"`
}

type deleteDeliveryOutput struct {
	Deleted bool `json:"deleted"`
}

func deleteDeliveryTool(svc *service.DeliveryService) mcp.ToolHandlerFor[deleteDeliveryParams, deleteDeliveryOutput] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, params deleteDeliveryParams) (*mcp.CallToolResult, deleteDeliveryOutput, error) {
		if params.ID == 0 {
			return nil, deleteDeliveryOutput{}, errors.New("id is required")
		}
		if err := svc.Delete(ctx, params.ID); err != nil {
			return nil, deleteDeliveryOutput{}, err
		}
		return textResult("deleted delivery %d", params.ID), deleteDeliveryOutput{Deleted: true}, nil
	}
}

type deliveryView struct {
	ID         uint                  `json:"id"`
	Label      string                `json:"label,omitempty"`
	WebhookURL string                `json:"webhook_url"`
	Status     models.DeliveryStatus `json:"status"`
	Error      string                `json:"error,omitempty"`
	SentAt     string                `json:"sent_at"`
}

func toViews(rows []models.Delivery) []deliveryView {
	out := make([]deliveryView, len(rows))
	for i, r := range rows {
		out[i] = toView(r)
	}
	return out
}

func toView(row models.Delivery) deliveryView {
	return deliveryView{
		ID:         row.ID,
		Label:      row.Label,
		WebhookURL: discord.MaskWebhookURL(row.WebhookURL),
		Status:     row.Status,
		Error:      row.Error,
		SentAt:     row.SentAt.UTC().Format("2006-01-02T15:04:05Z07:00"),
	}
}

func textResult(format string, args ...any) *mcp.CallToolResult {
	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf(format, args...)}},
	}
}