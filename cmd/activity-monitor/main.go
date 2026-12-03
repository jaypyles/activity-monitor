package main

import (
	"log"
	"net/http"

	"github.com/jaypyles/activity-monitor/internal/api"
	"github.com/jaypyles/activity-monitor/internal/config"
	"github.com/jaypyles/activity-monitor/internal/database"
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

	svc := service.NewActivityService(db)
	mcpServer := mcpserver.New(svc)
	mcpHandler := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server {
		return mcpServer
	}, &mcp.StreamableHTTPOptions{Stateless: true})

	handler := api.NewRouter(svc, cfg.MCPPath, mcpHandler)

	log.Printf("activity-monitor listening on %s (database=%s, mcp=%s)", cfg.Addr, cfg.DatabasePath, cfg.MCPPath)
	if err := http.ListenAndServe(cfg.Addr, handler); err != nil {
		log.Fatalf("server: %v", err)
	}
}