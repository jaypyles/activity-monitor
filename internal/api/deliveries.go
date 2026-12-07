package api

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/jaypyles/activity-monitor/internal/config"
	"github.com/jaypyles/activity-monitor/internal/discord"
	"github.com/jaypyles/activity-monitor/internal/models"
	"github.com/jaypyles/activity-monitor/internal/service"
)

// DeliveryHandler exposes REST endpoints for Discord webhook delivery + history.
type DeliveryHandler struct {
	svc *service.DeliveryService
}

// NewDeliveryHandler wires the delivery service.
func NewDeliveryHandler(svc *service.DeliveryService) *DeliveryHandler {
	return &DeliveryHandler{svc: svc}
}

var sendMetaKeys = map[string]struct{}{
	"webhook_url": {},
	"label":       {},
	"wait":        {},
	"thread_id":   {},
	"dry_run":     {},
	"notify":      {},
	"payload":     {},
}

func (h *DeliveryHandler) send(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 2<<20))
	if err != nil {
		writeError(w, http.StatusBadRequest, "failed to read body")
		return
	}
	in, err := parseSendInput(body)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	row, err := h.svc.Send(r.Context(), in)
	if errors.Is(err, service.ErrInvalidInput) {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err != nil {
		// Discord rejected the webhook but we stored the row.
		writeJSON(w, http.StatusBadGateway, toDeliveryView(row))
		return
	}
	writeJSON(w, http.StatusCreated, toDeliveryView(row))
}

func (h *DeliveryHandler) list(w http.ResponseWriter, r *http.Request) {
	limit := config.ParseLimit(r.URL.Query().Get("limit"), 50)
	rows, err := h.svc.List(r.Context(), limit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	out := make([]deliveryView, len(rows))
	for i, row := range rows {
		out[i] = toDeliveryView(row)
	}
	writeJSON(w, http.StatusOK, map[string]any{"deliveries": out})
}

func (h *DeliveryHandler) get(w http.ResponseWriter, r *http.Request) {
	id, err := urlID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	row, err := h.svc.Get(r.Context(), id)
	if errors.Is(err, service.ErrNotFound) {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, toDeliveryView(row))
}

func (h *DeliveryHandler) resend(w http.ResponseWriter, r *http.Request) {
	id, err := urlID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	row, err := h.svc.Resend(r.Context(), id)
	if errors.Is(err, service.ErrNotFound) {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	if errors.Is(err, service.ErrInvalidInput) {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err != nil {
		writeJSON(w, http.StatusBadGateway, toDeliveryView(row))
		return
	}
	writeJSON(w, http.StatusCreated, toDeliveryView(row))
}

func (h *DeliveryHandler) delete(w http.ResponseWriter, r *http.Request) {
	id, err := urlID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	if err := h.svc.Delete(r.Context(), id); errors.Is(err, service.ErrNotFound) {
		writeError(w, http.StatusNotFound, err.Error())
		return
	} else if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type deliveryView struct {
	ID            uint                   `json:"id"`
	Label         string                 `json:"label,omitempty"`
	WebhookURL    string                 `json:"webhook_url"`
	Payload       json.RawMessage        `json:"payload"`
	Status        models.DeliveryStatus  `json:"status"`
	DiscordStatus int                    `json:"discord_status,omitempty"`
	DiscordBody   string                 `json:"discord_response,omitempty"`
	Error         string                 `json:"error,omitempty"`
	Wait          bool                   `json:"wait"`
	ThreadID      string                 `json:"thread_id,omitempty"`
	SentAt        string                 `json:"sent_at"`
	CreatedAt     string                 `json:"created_at"`
}

func toDeliveryView(row models.Delivery) deliveryView {
	payload := json.RawMessage(row.Payload)
	if len(payload) == 0 {
		payload = json.RawMessage(`{}`)
	}
	return deliveryView{
		ID:            row.ID,
		Label:         row.Label,
		WebhookURL:    discord.MaskWebhookURL(row.WebhookURL),
		Payload:       payload,
		Status:        row.Status,
		DiscordStatus: row.DiscordStatus,
		DiscordBody:   row.DiscordBody,
		Error:         row.Error,
		Wait:          row.Wait,
		ThreadID:      row.ThreadID,
		SentAt:        row.SentAt.UTC().Format(time.RFC3339Nano),
		CreatedAt:     row.CreatedAt.UTC().Format(time.RFC3339Nano),
	}
}

// parseSendInput accepts either { "payload": { ...discord... }, meta... }
// or a flat body where every key except meta fields is forwarded to Discord.
func parseSendInput(body []byte) (service.SendInput, error) {
	if len(body) == 0 {
		return service.SendInput{}, errors.New("body is required")
	}
	if !json.Valid(body) {
		return service.SendInput{}, errors.New("body must be valid JSON")
	}

	var root map[string]json.RawMessage
	if err := json.Unmarshal(body, &root); err != nil {
		return service.SendInput{}, errors.New("body must be a JSON object")
	}

	in := service.SendInput{}
	if v, ok := root["webhook_url"]; ok {
		_ = json.Unmarshal(v, &in.WebhookURL)
	}
	if v, ok := root["label"]; ok {
		_ = json.Unmarshal(v, &in.Label)
	}
	if v, ok := root["wait"]; ok {
		_ = json.Unmarshal(v, &in.Wait)
	}
	if v, ok := root["thread_id"]; ok {
		_ = json.Unmarshal(v, &in.ThreadID)
	}
	if v, ok := root["dry_run"]; ok {
		_ = json.Unmarshal(v, &in.DryRun)
	}
	if v, ok := root["notify"]; ok {
		var notify bool
		_ = json.Unmarshal(v, &notify)
		in.SkipNotify = !notify
	}

	if payload, ok := root["payload"]; ok {
		in.Payload = payload
		return in, nil
	}

	discordBody := make(map[string]json.RawMessage, len(root))
	for k, v := range root {
		if _, meta := sendMetaKeys[k]; meta {
			continue
		}
		discordBody[k] = v
	}
	if len(discordBody) == 0 {
		return service.SendInput{}, errors.New("provide payload or Discord message fields (embeds, content, components, …)")
	}
	merged, err := json.Marshal(discordBody)
	if err != nil {
		return service.SendInput{}, err
	}
	in.Payload = merged
	return in, nil
}