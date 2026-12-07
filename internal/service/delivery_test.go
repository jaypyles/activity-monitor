package service

import (
	"context"
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/jaypyles/activity-monitor/internal/database"
	"github.com/jaypyles/activity-monitor/internal/discord"
	"github.com/jaypyles/activity-monitor/internal/models"
)

func TestDeliveryDryRunPersists(t *testing.T) {
	dir := t.TempDir()
	db, err := database.Open(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	svc := NewDeliveryService(db, discord.NewClient(), "")
	row, err := svc.Send(context.Background(), SendInput{
		DryRun:  true,
		Payload: json.RawMessage(`{"embeds":[{"title":"stored"}]}`),
		Label:   "lab",
		WebhookURL: "https://discord.com/api/webhooks/1/token",
	})
	if err != nil {
		t.Fatal(err)
	}
	if row.Status != models.DeliveryStatusDryRun {
		t.Fatalf("status=%s", row.Status)
	}
	rows, err := svc.List(context.Background(), 10)
	if err != nil || len(rows) != 1 {
		t.Fatalf("list: %v len=%d", err, len(rows))
	}
}

func TestDeliveryNotifyFalsePersistsWithoutDiscord(t *testing.T) {
	dir := t.TempDir()
	db, err := database.Open(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	svc := NewDeliveryService(db, discord.NewClient(), "")
	row, err := svc.Send(context.Background(), SendInput{
		SkipNotify: true,
		Payload:    json.RawMessage(`{"embeds":[{"title":"audit only"}]}`),
		Label:      "n8n-silent",
	})
	if err != nil {
		t.Fatal(err)
	}
	if row.Status != models.DeliveryStatusSaved {
		t.Fatalf("status=%s", row.Status)
	}
	if row.WebhookURL != "" {
		t.Fatalf("webhook=%q", row.WebhookURL)
	}
	if row.DiscordStatus != 0 {
		t.Fatalf("discord_status=%d", row.DiscordStatus)
	}
}