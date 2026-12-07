package models

import (
	"time"

	"gorm.io/datatypes"
)

// DeliveryStatus records whether Discord accepted the webhook call.
type DeliveryStatus string

const (
	DeliveryStatusSent   DeliveryStatus = "sent"
	DeliveryStatusFailed DeliveryStatus = "failed"
	DeliveryStatusDryRun DeliveryStatus = "dry_run"
	DeliveryStatusSaved  DeliveryStatus = "saved"
)

// Delivery is one Discord webhook attempt and its persisted payload.
type Delivery struct {
	ID            uint           `gorm:"primaryKey" json:"id"`
	Label         string         `json:"label,omitempty"`
	WebhookURL    string         `gorm:"not null" json:"webhook_url"`
	Payload       datatypes.JSON `gorm:"type:json;not null" json:"payload"`
	Status        DeliveryStatus `gorm:"not null;index" json:"status"`
	DiscordStatus int            `json:"discord_status,omitempty"`
	DiscordBody   string         `gorm:"type:text" json:"discord_response,omitempty"`
	Error         string         `gorm:"type:text" json:"error,omitempty"`
	Wait          bool           `json:"wait"`
	ThreadID      string         `json:"thread_id,omitempty"`
	SentAt        time.Time      `json:"sent_at"`
	CreatedAt     time.Time      `json:"created_at"`
}