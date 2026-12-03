package discord

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Client posts arbitrary JSON bodies to Discord webhook URLs.
type Client struct {
	http *http.Client
}

// NewClient builds a Discord webhook HTTP client.
func NewClient() *Client {
	return &Client{
		http: &http.Client{Timeout: 30 * time.Second},
	}
}

// SendOptions tune the webhook execute request.
type SendOptions struct {
	Wait     bool
	ThreadID string
}

// SendResult captures Discord's HTTP response for persistence.
type SendResult struct {
	StatusCode int
	Body       string
}

// Send posts payload verbatim to webhookURL.
func (c *Client) Send(ctx context.Context, webhookURL string, payload []byte, opts SendOptions) (SendResult, error) {
	if err := validateWebhookURL(webhookURL); err != nil {
		return SendResult{}, err
	}
	u, err := url.Parse(webhookURL)
	if err != nil {
		return SendResult{}, fmt.Errorf("parse webhook url: %w", err)
	}
	q := u.Query()
	if opts.Wait {
		q.Set("wait", "true")
	}
	if opts.ThreadID != "" {
		q.Set("thread_id", opts.ThreadID)
	}
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u.String(), bytes.NewReader(payload))
	if err != nil {
		return SendResult{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "activity-monitor (https://github.com/jaypyles/activity-monitor)")

	resp, err := c.http.Do(req)
	if err != nil {
		return SendResult{}, fmt.Errorf("discord webhook request: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	result := SendResult{StatusCode: resp.StatusCode, Body: string(body)}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return result, fmt.Errorf("discord returned %d: %s", resp.StatusCode, trimBody(result.Body))
	}
	return result, nil
}

func validateWebhookURL(raw string) error {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return fmt.Errorf("webhook url is required")
	}
	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("invalid webhook url: %w", err)
	}
	if u.Scheme != "https" {
		return fmt.Errorf("webhook url must use https")
	}
	host := strings.ToLower(u.Host)
	if !strings.HasSuffix(host, "discord.com") && !strings.HasSuffix(host, "discordapp.com") {
		return fmt.Errorf("webhook url host must be discord.com or discordapp.com")
	}
	if !strings.Contains(u.Path, "/api/webhooks/") {
		return fmt.Errorf("webhook url path must contain /api/webhooks/")
	}
	return nil
}

func trimBody(s string) string {
	const max = 512
	if len(s) <= max {
		return s
	}
	return s[:max] + "…"
}

// MaskWebhookURL redacts the webhook token for API responses.
func MaskWebhookURL(raw string) string {
	raw = strings.TrimSpace(raw)
	u, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	path := u.EscapedPath()
	if path == "" {
		path = u.Path
	}
	i := strings.LastIndex(path, "/")
	if i < 0 {
		return raw
	}
	return u.Scheme + "://" + u.Host + path[:i+1] + "***"
}