package main

import (
	"log"
	"net/http"

	"github.com/jaypyles/activity-monitor/internal/api"
	"github.com/jaypyles/activity-monitor/internal/config"
	"github.com/jaypyles/activity-monitor/internal/database"
	"github.com/jaypyles/activity-monitor/internal/discord"
	"github.com/jaypyles/activity-monitor/internal/mcpserver"
	"github.com/jaypyles/activity-monitor/internal/service"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
	cfg := config.Load()

	db, err := database.Open(cfg.DatabasePath)
	if err != nil {
		log.Fatalf("database: %v", err)
	}

	svc := service.NewDeliveryService(db, discord.NewClient(), cfg.DiscordWebhookURL)
	mcpServer := mcpserver.New(svc)
	mcpHandler := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server {
		return mcpServer
	}, &mcp.StreamableHTTPOptions{Stateless: true})

	handler := api.NewRouter(svc, cfg.MCPPath, mcpHandler)

	log.Printf("activity-monitor listening on %s (data_dir=%s, database=%s, mcp=%s)", cfg.Addr, cfg.DataDir, cfg.DatabasePath, cfg.MCPPath)
	if cfg.DiscordWebhookURL == "" {
		log.Printf("warning: DISCORD_WEBHOOK_URL unset; clients must pass webhook_url per request")
	}
	if err := http.ListenAndServe(cfg.Addr, handler); err != nil {
		log.Fatalf("server: %v", err)
	}
}