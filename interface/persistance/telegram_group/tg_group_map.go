package telegram

import (
	"ST/constants"
	"context"
	"time"
)

type VehicleGroupMapping struct {
	ID              int64     `json:"id"`
	VehicleID       string    `json:"vehicle_id"`
	OwnerID         string    `json:"owner_id"`
	TelegramGroupID int64     `json:"telegram_group_id"`
	IsActive        bool      `json:"is_active"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type MappingFilter struct {
	Search string
	Status *bool
	Limit  int
	Offset int
}

type MappingRepository interface {
	LinkVehicleToGroup(
		ctx context.Context,
		mapping VehicleGroupMapping,
	) error

	UpdateMapping(
		ctx context.Context,
		vehicleID string,
		groupID int64,
		ownerID string,
	) error

	GetByVehicleID(
		ctx context.Context,
		vehicleID string,
	) (*VehicleGroupMapping, error)

	ListMappings(
		ctx context.Context,
		filter constants.FilterParam,
	) ([]VehicleGroupMapping, int64, error)

	ListByGroupID(
		ctx context.Context,
		groupID int64,
		limit int,
		offset int,
	) ([]VehicleGroupMapping, int64, error)

	DeleteByVehicleID(
		ctx context.Context,
		vehicleID string,
	) error

	SetMappingStatus(
		ctx context.Context,
		vehicleID string,
		isActive bool,
	) error

	CountByGroupID(
		ctx context.Context,
		groupID int64,
	) (int64, error)

	GetMappingByVehicleID(
		ctx context.Context,
		vehicleID string,
	) (*VehicleGroupMapping, error)
}
