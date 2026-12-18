package vehicle

import (
	"context"

	"ST/constants"
	dto "ST/constants/dtos/vehicle"
	model "ST/constants/models"
)

type VehiclePersistence interface {
	RegisterVehicle(
		ctx context.Context,
		vehicle *model.Vehicle,
	) (*model.Vehicle, error)

	GetVehicleByID(
		ctx context.Context,
		id string,
	) (*model.Vehicle, error)

	ListVehicles(
		ctx context.Context,
		filter constants.FilterParam,
	) ([]model.Vehicle, int64, error)

	UpdateVehicle(
		ctx context.Context,
		id string,
		vehicle *model.Vehicle,
	) (*model.Vehicle, error)

	UpdateVehicleStatus(
		ctx context.Context,
		id string,
		req dto.UpdateVehicleStatusRequest,
	) (*model.Vehicle, error)

	DeleteVehicle(
		ctx context.Context,
		id string,
	) error

	GetVehicleByDeviceID(
		ctx context.Context,
		deviceID string,
	) (*model.Vehicle, error)
}
