package location

import "context"

type LocationTracker interface {
	UpdateLocation(ctx context.Context, token string, lat, lon float64) (skipped bool, err error)
}