package telegram

import (
	"ST/constants"
	"context"
	"time"
    
)

type Group struct {
	ID             int64     `json:"id"`
	TelegramChatID int64     `json:"telegram_chat_id"`
	GroupName      string    `json:"group_name"`
	IsActive       bool      `json:"is_active"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type GroupFilter struct {
	Search string
	Status *bool
	Limit  int
	Offset int
}

type TgGroupRepository interface {
	RegisterGroup(
		ctx context.Context,
		chatID int64,
		groupName string,
	) error

	UpdateGroup(
		ctx context.Context,
		groupID int64,
		groupName string,
	) error

	GetGroupByID(
		ctx context.Context,
		groupID int64,
	) (*Group, error)

	ListGroups(
		ctx context.Context,
		filter constants.FilterParam,
	) ([]Group, int64, error)

	DeleteGroup(
		ctx context.Context,
		groupID int64,
	) error

	SetGroupStatus(
		ctx context.Context,
		groupID int64,
		isActive bool,
	) error
}
