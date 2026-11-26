package platform

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"go.uber.org/zap"
)

// Telegram is a tiny Bot API client. It knows nothing about vehicles.
type Telegram struct {
	api    string
	client *http.Client
	log    *zap.Logger
}

func NewTelegram(botToken string, log *zap.Logger) *Telegram {
	return &Telegram{
		api:    "https://api.telegram.org/bot" + botToken,
		client: &http.Client{Timeout: 10 * time.Second},
		log:    log,
	}
}

type tgResponse struct {
	OK          bool   `json:"ok"`
	ErrorCode   int    `json:"error_code"`
	Description string `json:"description"`
	Result      struct {
		MessageID int `json:"message_id"`
	} `json:"result"`
}

func (t *Telegram) call(ctx context.Context, method string, payload map[string]any) (tgResponse, error) {
	var out tgResponse

	body, err := json.Marshal(payload)
	if err != nil {
		return out, fmt.Errorf("telegram %s: encode: %w", method, err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, t.api+"/"+method, bytes.NewReader(body))
	if err != nil {
		return out, fmt.Errorf("telegram %s: build request: %w", method, err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := t.client.Do(req)
	if err != nil {
		// url.Error contains the full URL (with the bot token) - strip it.
		var ue *url.Error
		if errors.As(err, &ue) {
			err = ue.Err
		}
		return out, fmt.Errorf("telegram %s: request: %w", method, err)
	}
	defer resp.Body.Close()

	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return out, fmt.Errorf("telegram %s: decode (http %d): %w", method, resp.StatusCode, err)
	}
	if !out.OK {
		return out, fmt.Errorf("telegram %s: %s (code %d)", method, out.Description, out.ErrorCode)
	}
	return out, nil
}

func (t *Telegram) SendText(ctx context.Context, chatID, text string) error {
	_, err := t.call(ctx, "sendMessage", map[string]any{"chat_id": chatID, "text": text})
	return err
}

// SendLiveLocation starts a live location that Telegram keeps "live" for 24h.
func (t *Telegram) SendLiveLocation(ctx context.Context, chatID string, lat, lon float64) (int, error) {
	res, err := t.call(ctx, "sendLocation", map[string]any{
		"chat_id":     chatID,
		"latitude":    lat,
		"longitude":   lon,
		"live_period": 86400,
	})
	return res.Result.MessageID, err
}

// EditLiveLocation moves an existing live location. "Same position" is not an error.
func (t *Telegram) EditLiveLocation(ctx context.Context, chatID string, messageID int, lat, lon float64) error {
	_, err := t.call(ctx, "editMessageLiveLocation", map[string]any{
		"chat_id":    chatID,
		"message_id": messageID,
		"latitude":   lat,
		"longitude":  lon,
	})
	if err != nil && strings.Contains(err.Error(), "not modified") {
		return nil
	}
	return err
}