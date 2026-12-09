package location

import "context"

type VehicleResolver interface {
	ResolveVehicleID(
		ctx context.Context,
		token string,
	) (string, error)
}
