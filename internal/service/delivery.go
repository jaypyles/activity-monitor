package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jaypyles/activity-monitor/internal/discord"
	"github.com/jaypyles/activity-monitor/internal/models"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// DeliveryService sends Discord webhook payloads and stores every attempt.
type DeliveryService struct {
	db             *gorm.DB
	discord        *discord.Client
	defaultWebhook string
}

// NewDeliveryService constructs DeliveryService.
func NewDeliveryService(db *gorm.DB, discordClient *discord.Client, defaultWebhook string) *DeliveryService {
	return &DeliveryService{
		db:             db,
		discord:        discordClient,
		defaultWebhook: stringsTrim(defaultWebhook),
	}
}

// SendInput is the open-schema webhook send request.
type SendInput struct {
	WebhookURL string
	Label      string
	Wait       bool
	ThreadID   string
	DryRun     bool
	SkipNotify bool
	Payload    json.RawMessage
}

// Send forwards payload to Discord (unless DryRun), then persists a Delivery row.
func (s *DeliveryService) Send(ctx context.Context, in SendInput) (models.Delivery, error) {
	payload, err := normalizePayload(in.Payload)
	if err != nil {
		return models.Delivery{}, fmt.Errorf("%w: %v", ErrInvalidInput, err)
	}
	webhook := stringsTrim(in.WebhookURL)
	if webhook == "" {
		webhook = s.defaultWebhook
	}
	if webhook == "" && !in.SkipNotify {
		return models.Delivery{}, fmt.Errorf("%w: set webhook_url or DISCORD_WEBHOOK_URL", ErrInvalidInput)
	}

	now := time.Now().UTC()
	row := models.Delivery{
		Label:      in.Label,
		WebhookURL: webhook,
		Payload:    datatypes.JSON(payload),
		Wait:       in.Wait,
		ThreadID:   in.ThreadID,
		SentAt:     now,
	}

	if in.SkipNotify {
		row.Status = models.DeliveryStatusSaved
		if err := s.db.WithContext(ctx).Create(&row).Error; err != nil {
			return models.Delivery{}, fmt.Errorf("save delivery: %w", err)
		}
		return row, nil
	}

	if in.DryRun {
		row.Status = models.DeliveryStatusDryRun
		if err := s.db.WithContext(ctx).Create(&row).Error; err != nil {
			return models.Delivery{}, fmt.Errorf("save delivery: %w", err)
		}
		return row, nil
	}

	result, sendErr := s.discord.Send(ctx, webhook, payload, discord.SendOptions{
		Wait:     in.Wait,
		ThreadID: in.ThreadID,
	})
	row.DiscordStatus = result.StatusCode
	row.DiscordBody = result.Body
	if sendErr != nil {
		row.Status = models.DeliveryStatusFailed
		row.Error = sendErr.Error()
		if err := s.db.WithContext(ctx).Create(&row).Error; err != nil {
			return models.Delivery{}, fmt.Errorf("save failed delivery: %w", err)
		}
		return row, sendErr
	}

	row.Status = models.DeliveryStatusSent
	if err := s.db.WithContext(ctx).Create(&row).Error; err != nil {
		return models.Delivery{}, fmt.Errorf("save delivery: %w", err)
	}
	return row, nil
}

// List returns recent deliveries newest first.
func (s *DeliveryService) List(ctx context.Context, limit int) ([]models.Delivery, error) {
	var rows []models.Delivery
	q := s.db.WithContext(ctx).Order("sent_at desc, id desc")
	if limit > 0 {
		q = q.Limit(limit)
	}
	if err := q.Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("list deliveries: %w", err)
	}
	return rows, nil
}

// Get loads one delivery or ErrNotFound.
func (s *DeliveryService) Get(ctx context.Context, id uint) (models.Delivery, error) {
	var row models.Delivery
	err := s.db.WithContext(ctx).First(&row, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return models.Delivery{}, ErrNotFound
	}
	if err != nil {
		return models.Delivery{}, fmt.Errorf("get delivery %d: %w", id, err)
	}
	return row, nil
}

// Resend re-executes a stored delivery's payload to the same webhook.
func (s *DeliveryService) Resend(ctx context.Context, id uint) (models.Delivery, error) {
	prev, err := s.Get(ctx, id)
	if err != nil {
		return models.Delivery{}, err
	}
	return s.Send(ctx, SendInput{
		WebhookURL: prev.WebhookURL,
		Label:      prev.Label,
		Wait:       prev.Wait,
		ThreadID:   prev.ThreadID,
		Payload:    json.RawMessage(prev.Payload),
	})
}

// Delete removes a stored delivery record (does not unsend Discord messages).
func (s *DeliveryService) Delete(ctx context.Context, id uint) error {
	res := s.db.WithContext(ctx).Delete(&models.Delivery{}, id)
	if res.Error != nil {
		return fmt.Errorf("delete delivery %d: %w", id, res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func normalizePayload(raw json.RawMessage) ([]byte, error) {
	raw = bytesTrimSpace(raw)
	if len(raw) == 0 {
		return nil, errors.New("payload is required and must be a JSON object")
	}
	if !json.Valid(raw) {
		return nil, errors.New("payload must be valid JSON")
	}
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(raw, &obj); err != nil {
		return nil, errors.New("payload must be a JSON object")
	}
	if len(obj) == 0 {
		return nil, errors.New("payload object is empty")
	}
	return json.Marshal(obj)
}

func stringsTrim(s string) string {
	for len(s) > 0 && (s[0] == ' ' || s[0] == '\t' || s[0] == '\n') {
		s = s[1:]
	}
	for len(s) > 0 && (s[len(s)-1] == ' ' || s[len(s)-1] == '\t' || s[len(s)-1] == '\n') {
		s = s[:len(s)-1]
	}
	return s
}

func bytesTrimSpace(b []byte) []byte {
	return []byte(stringsTrim(string(b)))
}

// ErrNotFound indicates the delivery id does not exist.
var ErrNotFound = errors.New("delivery not found")

// ErrInvalidInput indicates validation failed before send.
var ErrInvalidInput = errors.New("invalid input")