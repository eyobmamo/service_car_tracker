package telegram

import (
	"ST/platform/logger"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Telegram struct {
	api    string
	client *http.Client
	log    *logger.Logger
}

func NewTelegramBot(botToken string, log *logger.Logger) *Telegram {
	return &Telegram{
		api: "https://api.telegram.org/bot" + botToken,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
		log: log,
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

func (t *Telegram) call(
	ctx context.Context,
	method string,
	payload map[string]any,
) (tgResponse, error) {
	var out tgResponse

	body, err := json.Marshal(payload)
	if err != nil {
		return out, fmt.Errorf("telegram %s: encode: %w", method, err)
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		t.api+"/"+method,
		bytes.NewReader(body),
	)
	if err != nil {
		return out, fmt.Errorf("telegram %s: build request: %w", method, err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := t.client.Do(req)
	if err != nil {
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			err = urlErr.Err
		}

		return out, fmt.Errorf("telegram %s: request: %w", method, err)
	}
	defer resp.Body.Close()

	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return out, fmt.Errorf(
			"telegram %s: decode response (http %d): %w",
			method,
			resp.StatusCode,
			err,
		)
	}

	if !out.OK {
		return out, fmt.Errorf(
			"telegram %s: %s (code %d)",
			method,
			out.Description,
			out.ErrorCode,
		)
	}

	return out, nil
}

func (t *Telegram) SendText(
	ctx context.Context,
	chatID string,
	text string,
) error {
	_, err := t.call(ctx, "sendMessage", map[string]any{
		"chat_id": chatID,
		"text":    text,
	})

	return err
}

func (t *Telegram) SendLiveLocation(
	ctx context.Context,
	chatID string,
	latitude float64,
	longitude float64,
) (int, error) {
	res, err := t.call(ctx, "sendLocation", map[string]any{
		"chat_id":     chatID,
		"latitude":    latitude,
		"longitude":   longitude,
		"live_period": 86400,
	})

	return res.Result.MessageID, err
}

func (t *Telegram) EditLiveLocation(
	ctx context.Context,
	chatID string,
	messageID int,
	latitude float64,
	longitude float64,
) error {
	_, err := t.call(ctx, "editMessageLiveLocation", map[string]any{
		"chat_id":    chatID,
		"message_id": messageID,
		"latitude":   latitude,
		"longitude":  longitude,
	})

	if err != nil && strings.Contains(
		strings.ToLower(err.Error()),
		"message is not modified",
	) {
		return nil
	}

	return err
}
