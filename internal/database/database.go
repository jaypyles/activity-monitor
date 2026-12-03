package database

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/jaypyles/activity-monitor/internal/models"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Open ensures the parent directory exists, connects to SQLite, and migrates.
func Open(path string) (*gorm.DB, error) {
	dir := filepath.Dir(path)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("create data dir %q: %w", dir, err)
		}
		if err := dirWritable(dir); err != nil {
			return nil, err
		}
	}
	db, err := gorm.Open(sqlite.Open(path), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		return nil, fmt.Errorf("open sqlite %q: %w", path, err)
	}
	if err := db.AutoMigrate(&models.Delivery{}); err != nil {
		return nil, fmt.Errorf("auto-migrate: %w", err)
	}
	return db, nil
}

func dirWritable(dir string) error {
	test := filepath.Join(dir, ".write_test")
	if err := os.WriteFile(test, []byte("1"), 0o644); err != nil {
		return fmt.Errorf("data dir %q is not writable (bind mount ownership?): %w", dir, err)
	}
	_ = os.Remove(test)
	return nil
}