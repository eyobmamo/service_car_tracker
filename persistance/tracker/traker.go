package location

import (
	"context"
	"errors"
	"fmt"
	"strings"

	locationrepo "ST/interface/persistance/tracking"

	location "ST/constants/dtos/location"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository handles persistence of vehicle GPS locations.
type Repository struct {
	db *pgxpool.Pool
}

// ErrLocationNotFound is returned when a vehicle has no saved location.
var ErrLocationNotFound = errors.New("vehicle location not found")

// Ensure Repository implements LocationRepository.
var _ locationrepo.LocationRepository = (*Repository)(nil)

// NewLocationRepository creates a new location repository.
func NewLocationRepository(db *pgxpool.Pool) (*Repository, error) {
	if db == nil {
		return nil, fmt.Errorf("database connection is required")
	}

	return &Repository{
		db: db,
	}, nil
}

// SaveLatestLocation inserts or updates the latest vehicle location.
// Since vehicle_id is the primary key, each vehicle has only one location row.
func (r *Repository) SaveLatestLocation(
	ctx context.Context,
	location *location.DeviceLocation,
) error {
	if location == nil {
		return fmt.Errorf("location is required")
	}

	vehicleID := strings.TrimSpace(location.VehicleID)
	if vehicleID == "" {
		return fmt.Errorf("vehicle ID is required")
	}

	if location.Latitude < -90 || location.Latitude > 90 {
		return fmt.Errorf("latitude is out of range")
	}

	if location.Longitude < -180 || location.Longitude > 180 {
		return fmt.Errorf("longitude is out of range")
	}

	// status := strings.TrimSpace(location.Status)
	// if status == "" {
	// 	status = "moving"
	// }

	const query = `
		INSERT INTO public.vehicle_locations (
			vehicle_id,
			latitude,
			longitude,
			heading,
			speed_kmh,
			status,
			last_updated
		)
		VALUES (
			$1::uuid,
			$2,
			$3,
			$4,
			$5,
			$6,
			NOW()
		)
		ON CONFLICT (vehicle_id)
		DO UPDATE SET
			latitude = EXCLUDED.latitude,
			longitude = EXCLUDED.longitude,
			heading = EXCLUDED.heading,
			speed_kmh = EXCLUDED.speed_kmh,
			status = EXCLUDED.status,
			last_updated = NOW()
	`
	Status := "moving"
	_, err := r.db.Exec(
		ctx,
		query,
		vehicleID,
		location.Latitude,
		location.Longitude,
		location.Heading,
		location.SpeedKMH,
		Status,
	)
	if err != nil {
		return fmt.Errorf("save vehicle location: %w", err)
	}

	return nil
}

// GetLatestLocation retrieves the most recently saved location for a vehicle.
func (r *Repository) GetLatestLocation(
	ctx context.Context,
	vehicleID string,
) (*location.DeviceLocation, error) {
	vehicleID = strings.TrimSpace(vehicleID)

	if vehicleID == "" {
		return nil, fmt.Errorf("vehicle ID is required")
	}

	const query = `
		SELECT
			vehicle_id::text,
			latitude,
			longitude,
			heading,
			speed_kmh,
			status,
			EXTRACT(EPOCH FROM last_updated)::bigint
		FROM public.vehicle_locations
		WHERE vehicle_id = $1::uuid
	`
	Status := "moving"
	var location location.DeviceLocation

	err := r.db.QueryRow(
		ctx,
		query,
		vehicleID,
	).Scan(
		&location.VehicleID,
		&location.Latitude,
		&location.Longitude,
		&location.Heading,
		&location.SpeedKMH,
		&Status,
		&location.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrLocationNotFound
		}

		return nil, fmt.Errorf("get latest vehicle location: %w", err)
	}

	return &location, nil
}
