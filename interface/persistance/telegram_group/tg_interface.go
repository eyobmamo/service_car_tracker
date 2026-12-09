package telegram

import "context"

type Location struct {
	Latitude  float64
	Longitude float64
}

type TelegramLocationPort interface {
	SendLiveLocation(
		ctx context.Context,
		chatID string,
		location Location,
		message string,
	) (messageID int, err error)

	EditLiveLocation(
		ctx context.Context,
		chatID string,
		messageID int,
		location Location,
	) error
}
