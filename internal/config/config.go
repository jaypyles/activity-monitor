package config

import (
	"os"
	"strconv"
)

// Config holds process-wide settings from the environment.
type Config struct {
	Addr               string
	DatabasePath       string
	MCPPath            string
	DiscordWebhookURL  string
}

// Load reads configuration from environment variables with sensible defaults.
func Load() Config {
	return Config{
		Addr:         getenv("ADDR", ":8080"),
		DatabasePath: getenv("DATABASE_PATH", "activity-monitor.db"),
		MCPPath:             getenv("MCP_PATH", "/mcp"),
		DiscordWebhookURL:   os.Getenv("DISCORD_WEBHOOK_URL"),
	}
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// ParseLimit parses a positive list limit, defaulting when empty or invalid.
func ParseLimit(raw string, defaultLimit int) int {
	if raw == "" {
		return defaultLimit
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n <= 0 {
		return defaultLimit
	}
	if n > 500 {
		return 500
	}
	return n
}