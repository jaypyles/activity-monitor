package config

import (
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