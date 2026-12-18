package tracker

import (
	"context"

	locationModel "ST/constants/dtos/location"
)

type LocationRepository interface {
	SaveLatestLocation(
		ctx context.Context,
		location *locationModel.DeviceLocation,
	) error

	GetLatestLocation(
		ctx context.Context,
		vehicleID string,
	) (*locationModel.DeviceLocation, error)
}
