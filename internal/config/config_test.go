package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadDataDirDefault(t *testing.T) {
	t.Setenv("DATA_DIR", "")
	t.Setenv("DATABASE_PATH", "")
	cfg := Load()
	want := filepath.Join("data", defaultDBFile)
	if cfg.DataDir != "data" || cfg.DatabasePath != want {
		t.Fatalf("got data_dir=%q db=%q want data_dir=data db=%q", cfg.DataDir, cfg.DatabasePath, want)
	}
}

func TestLoadDatabasePathOverride(t *testing.T) {
	t.Setenv("DATABASE_PATH", "/tmp/custom.db")
	cfg := Load()
	if cfg.DatabasePath != "/tmp/custom.db" {
		t.Fatalf("db=%q", cfg.DatabasePath)
	}
}

func TestSecretFromEnvFile(t *testing.T) {
	f := filepath.Join(t.TempDir(), "webhook")
	if err := os.WriteFile(f, []byte("https://discord.com/api/webhooks/1/token\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DISCORD_WEBHOOK_URL", "")
	t.Setenv("DISCORD_WEBHOOK_URL_FILE", f)
	cfg := Load()
	if cfg.DiscordWebhookURL != "https://discord.com/api/webhooks/1/token" {
		t.Fatalf("DiscordWebhookURL=%q", cfg.DiscordWebhookURL)
	}
}