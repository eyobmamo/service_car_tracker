package telegram

import (
	"context"
	"errors"
	"fmt"

	TG_interface "ST/interface/persistance/telegram_group"
)

type TelegramLocationSender struct {
	client *Telegram
}

func NewTelegramLocationSender(
	client *Telegram,
) (*TelegramLocationSender, error) {
	if client == nil {
		return nil, errors.New("telegram client is required")
	}

	return &TelegramLocationSender{
		client: client,
	}, nil
}

func (s *TelegramLocationSender) SendLiveLocation(
	ctx context.Context,
	chatID string,
	location TG_interface.Location,
	message string,
) (int, error) {
	if message != "" {
		if err := s.client.SendText(
			ctx,
			chatID,
			message,
		); err != nil {
			return 0, fmt.Errorf("send Telegram text: %w", err)
		}
	}

	messageID, err := s.client.SendLiveLocation(
		ctx,
		chatID,
		location.Latitude,
		location.Longitude,
	)
	if err != nil {
		return 0, fmt.Errorf("send Telegram live location: %w", err)
	}

	return messageID, nil
}

func (s *TelegramLocationSender) EditLiveLocation(
	ctx context.Context,
	chatID string,
	messageID int,
	location TG_interface.Location,
) error {
	return s.client.EditLiveLocation(
		ctx,
		chatID,
		messageID,
		location.Latitude,
		location.Longitude,
	)
}

var _ TG_interface.TelegramLocationPort = (*TelegramLocationSender)(nil)
