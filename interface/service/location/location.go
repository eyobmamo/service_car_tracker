package location

import (
	locationDtos "ST/constants/dtos/location"
	"context"
)

type LocationTracker interface {
	UpdateLocation(
		ctx context.Context,
		token string,
		lat float64,
		lng float64,
	) (bool, error)

	GetLatestLocation(
		ctx context.Context,
		vehicleID string,
	) (locationDtos.DeviceLocation, error)
}
