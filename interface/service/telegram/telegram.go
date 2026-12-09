package telegram

import "context"

type Group struct {
	VehicleID      string `json:"vehicle_id"`
	TelegramChatID int64  `json:"telegram_chat_id"`
	GroupName      string `json:"group_name"`
}

// GroupService is the service layer used by the HTTP handler.
type GroupService interface {
	RegisterGroup(
		ctx context.Context,
		vehicleID string,
		chatID string,
		groupName string,
	) error

	GetGroupByVehicleID(
		ctx context.Context,
		vehicleID string,
	) (*Group, error)

	RemoveGroupByVehicleID(
		ctx context.Context,
		vehicleID string,
	) error

	SendVehicleLocation(
		ctx context.Context,
		vehicleID string,
		latitude float64,
		longitude float64,
		message string,
	) error
}
