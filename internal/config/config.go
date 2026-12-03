package config

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const defaultDBFile = "activity-monitor.db"

// Config holds process-wide settings from the environment.
type Config struct {
	Addr              string
	DataDir           string
	DatabasePath      string // SQLite file inside DataDir unless DATABASE_PATH is set
	MCPPath           string
	DiscordWebhookURL string
}

// Load reads configuration from environment variables with sensible defaults.
func Load() Config {
	dataDir := getenv("DATA_DIR", "data")
	dbPath := os.Getenv("DATABASE_PATH")
	if dbPath == "" {
		dbPath = filepath.Join(dataDir, defaultDBFile)
	}
	return Config{
		Addr:              getenv("ADDR", ":8080"),
		DataDir:           dataDir,
		DatabasePath:      dbPath,
		MCPPath:           getenv("MCP_PATH", "/mcp"),
		DiscordWebhookURL: secretFromEnv("DISCORD_WEBHOOK_URL", "DISCORD_WEBHOOK_URL_FILE"),
	}
}

func secretFromEnv(valueKey, fileKey string) string {
	if v := strings.TrimSpace(os.Getenv(valueKey)); v != "" {
		return v
	}
	path := strings.TrimSpace(os.Getenv(fileKey))
	if path == "" {
		return ""
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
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