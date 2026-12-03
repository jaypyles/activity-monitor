package mcpserver

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jaypyles/activity-monitor/internal/models"
	"github.com/jaypyles/activity-monitor/internal/service"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// New builds an MCP server that exposes activity tools backed by svc.
func New(svc *service.ActivityService) *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{
		Name:    "activity-monitor",
		Version: "0.1.0",
	}, nil)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_activities",
		Description: "List recent activities stored in the activity monitor database",
	}, listActivitiesTool(svc))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "get_activity",
		Description: "Get a single activity by numeric id",
	}, getActivityTool(svc))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "create_activity",
		Description: "Create a new activity record",
	}, createActivityTool(svc))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "delete_activity",
		Description: "Delete an activity by numeric id",
	}, deleteActivityTool(svc))

	return server
}

type listActivitiesParams struct {
	Limit int `json:"limit" jsonschema:"Maximum number of activities to return (default 50, max 500)"`
}

type listActivitiesOutput struct {
	Activities []activityView `json:"activities"`
}

func listActivitiesTool(svc *service.ActivityService) mcp.ToolHandlerFor[listActivitiesParams, listActivitiesOutput] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, params listActivitiesParams) (*mcp.CallToolResult, listActivitiesOutput, error) {
		limit := params.Limit
		if limit <= 0 {
			limit = 50
		}
		rows, err := svc.List(ctx, limit)
		if err != nil {
			return nil, listActivitiesOutput{}, err
		}
		out := listActivitiesOutput{Activities: toViews(rows)}
		return textResult("listed %d activities", len(rows)), out, nil
	}
}

type getActivityParams struct {
	ID uint `json:"id" jsonschema:"Activity id"`
}

type getActivityOutput struct {
	Activity activityView `json:"activity"`
}

func getActivityTool(svc *service.ActivityService) mcp.ToolHandlerFor[getActivityParams, getActivityOutput] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, params getActivityParams) (*mcp.CallToolResult, getActivityOutput, error) {
		if params.ID == 0 {
			return nil, getActivityOutput{}, errors.New("id is required")
		}
		row, err := svc.Get(ctx, params.ID)
		if errors.Is(err, service.ErrNotFound) {
			return nil, getActivityOutput{}, err
		}
		if err != nil {
			return nil, getActivityOutput{}, err
		}
		out := getActivityOutput{Activity: toView(row)}
		return textResult("activity %d", row.ID), out, nil
	}
}

type createActivityParams struct {
	Title       string `json:"title" jsonschema:"Short title for the activity"`
	Description string `json:"description" jsonschema:"Optional longer description"`
	Kind        string `json:"kind" jsonschema:"Category such as work, exercise, or general"`
	StartedAt   string `json:"started_at" jsonschema:"RFC3339 timestamp; defaults to now"`
}

type createActivityOutput struct {
	Activity activityView `json:"activity"`
}

func createActivityTool(svc *service.ActivityService) mcp.ToolHandlerFor[createActivityParams, createActivityOutput] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, params createActivityParams) (*mcp.CallToolResult, createActivityOutput, error) {
		in := service.CreateInput{
			Title:       params.Title,
			Description: params.Description,
			Kind:        params.Kind,
		}
		if params.StartedAt != "" {
			t, err := time.Parse(time.RFC3339, params.StartedAt)
			if err != nil {
				return nil, createActivityOutput{}, fmt.Errorf("started_at must be RFC3339: %w", err)
			}
			in.StartedAt = t
		}
		row, err := svc.Create(ctx, in)
		if err != nil {
			return nil, createActivityOutput{}, err
		}
		out := createActivityOutput{Activity: toView(row)}
		return textResult("created activity %d", row.ID), out, nil
	}
}

type deleteActivityParams struct {
	ID uint `json:"id" jsonschema:"Activity id"`
}

type deleteActivityOutput struct {
	Deleted bool `json:"deleted"`
}

func deleteActivityTool(svc *service.ActivityService) mcp.ToolHandlerFor[deleteActivityParams, deleteActivityOutput] {
	return func(ctx context.Context, _ *mcp.CallToolRequest, params deleteActivityParams) (*mcp.CallToolResult, deleteActivityOutput, error) {
		if params.ID == 0 {
			return nil, deleteActivityOutput{}, errors.New("id is required")
		}
		if err := svc.Delete(ctx, params.ID); err != nil {
			return nil, deleteActivityOutput{}, err
		}
		out := deleteActivityOutput{Deleted: true}
		return textResult("deleted activity %d", params.ID), out, nil
	}
}

type activityView struct {
	ID          uint   `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Kind        string `json:"kind"`
	StartedAt   string `json:"started_at"`
}

func toViews(rows []models.Activity) []activityView {
	out := make([]activityView, len(rows))
	for i, r := range rows {
		out[i] = toView(r)
	}
	return out
}

func toView(a models.Activity) activityView {
	return activityView{
		ID:          a.ID,
		Title:       a.Title,
		Description: a.Description,
		Kind:        a.Kind,
		StartedAt:   a.StartedAt.UTC().Format(time.RFC3339),
	}
}

func textResult(format string, args ...any) *mcp.CallToolResult {
	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf(format, args...)}},
	}
}