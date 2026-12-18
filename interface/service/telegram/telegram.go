package telegram

import (
	"ST/constants"
	"context"
    TG "ST/interface/persistance/telegram_group"
)

type GroupService interface {
	// Group management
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
	) (TG.Group, error)

	ListGroups(
		ctx context.Context,
		filter constants.FilterParam,
	) ([]TG.Group, int64, error)

	DeleteGroup(
		ctx context.Context,
		groupID int64,
	) error

	SetGroupStatus(
		ctx context.Context,
		groupID int64,
		isActive bool,
	) error

	// Vehicle-group mapping
	LinkVehicleToGroup(
		ctx context.Context,
		vehicleID string,
		groupID int64,
		ownerID string,
	) error

	UpdateVehicleGroup(
		ctx context.Context,
		vehicleID string,
		groupID int64,
		ownerID string,
	) error

	GetVehicleGroup(
		ctx context.Context,
		vehicleID string,
	) (any, error)

	GetAllVehicleGroupMappings(
		ctx context.Context,
		filter constants.FilterParam,
	) (any, int64, error)

	GetGroupVehicles(
		ctx context.Context,
		groupID int64,
		page int,
		perPage int,
	) (any, int64, error)

	UnlinkVehicleFromGroup(
		ctx context.Context,
		vehicleID string,
	) error

	EnableVehicleGroup(
		ctx context.Context,
		vehicleID string,
	) error

	DisableVehicleGroup(
		ctx context.Context,
		vehicleID string,
	) error
}
