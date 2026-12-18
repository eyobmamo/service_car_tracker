package vehicle

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"ST/constants"
	dto "ST/constants/dtos/vehicle"
	model "ST/constants/models"
	persistence_port "ST/interface/persistance/vehicle"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type VehiclePersistence struct {
	db *pgxpool.Pool
}

func NewVehiclePersistence(
	db *pgxpool.Pool,
) persistence_port.VehiclePersistence {
	return &VehiclePersistence{db: db}
}

var _ persistence_port.VehiclePersistence = (*VehiclePersistence)(nil)

const vehicleColumns = `
	id,
	vehicle_plate,
	name,
	owner,
	gps_device_id,
	is_enabled,
	is_deleted,
	updated_at
`

func scanVehicle(row pgx.Row) (*model.Vehicle, error) {
	var v model.Vehicle

	err := row.Scan(
		&v.ID,
		&v.VehiclePlate,
		&v.Name,
		&v.Owner,
		&v.GPSDeviceID,
		&v.IsEnabled,
		&v.IsDeleted,
		&v.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &v, nil
}

func (p *VehiclePersistence) RegisterVehicle(
	ctx context.Context,
	vehicle *model.Vehicle,
) (*model.Vehicle, error) {
	query := `
		INSERT INTO vehicles (
			vehicle_plate,
			name,
			owner,
			gps_device_id,
			is_enabled
		)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING ` + vehicleColumns

	result, err := scanVehicle(p.db.QueryRow(
		ctx,
		query,
		vehicle.VehiclePlate,
		vehicle.Name,
		vehicle.Owner,
		vehicle.GPSDeviceID,
		vehicle.IsEnabled,
	))
	if err != nil {
		return nil, fmt.Errorf("register vehicle: %w", err)
	}

	return result, nil
}

func (p *VehiclePersistence) GetVehicleByID(
	ctx context.Context,
	id string,
) (*model.Vehicle, error) {
	query := `
		SELECT ` + vehicleColumns + `
		FROM vehicles
		WHERE id = $1
		  AND is_deleted = FALSE
	`

	result, err := scanVehicle(p.db.QueryRow(ctx, query, id))
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("vehicle not found")
		}
		return nil, fmt.Errorf("get vehicle: %w", err)
	}

	return result, nil
}

func (p *VehiclePersistence) ListVehicles(
	ctx context.Context,
	filter constants.FilterParam,
) ([]model.Vehicle, int64, error) {

	conditions := []string{"is_deleted = FALSE"}
	args := make([]interface{}, 0)

	if strings.TrimSpace(filter.Search) != "" {
		args = append(args, "%"+strings.TrimSpace(filter.Search)+"%")
		searchParam := len(args)

		conditions = append(
			conditions,
			fmt.Sprintf(
				`(vehicle_plate ILIKE $%d
                  OR name ILIKE $%d
                  OR gps_device_id ILIKE $%d)`,
				searchParam,
				searchParam,
				searchParam,
			),
		)
	}

	whereClause := " WHERE " + strings.Join(conditions, " AND ")

	// Count total matching vehicles.
	var total int64

	countQuery := `
        SELECT COUNT(*)
        FROM public.vehicles
    ` + whereClause

	err := p.db.QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("count vehicles: %w", err)
	}

	// Pagination.
	limit := 20
	page := filter.Page

	if filter.PerPage > 0 {
		limit = filter.PerPage
	}

	if page < 1 {
		page = 1
	}

	offset := (page - 1) * limit

	args = append(args, limit)
	limitParam := len(args)

	args = append(args, offset)
	offsetParam := len(args)

	// Fetch vehicles.
	query := `
        SELECT ` + vehicleColumns + `
        FROM public.vehicles
    ` + whereClause + fmt.Sprintf(`
        ORDER BY updated_at DESC
        LIMIT $%d OFFSET $%d
    `, limitParam, offsetParam)

	rows, err := p.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("list vehicles: %w", err)
	}
	defer rows.Close()

	vehicles := make([]model.Vehicle, 0)

	for rows.Next() {
		v, err := scanVehicle(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("scan vehicle: %w", err)
		}

		vehicles = append(vehicles, *v)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate vehicles: %w", err)
	}

	return vehicles, total, nil
}

func (p *VehiclePersistence) UpdateVehicle(
	ctx context.Context,
	id string,
	vehicle *model.Vehicle,
) (*model.Vehicle, error) {
	query := `
		UPDATE vehicles
		SET
			vehicle_plate = $2,
			name = $3,
			owner = $4,
			gps_device_id = $5,
			updated_at = NOW()
		WHERE id = $1
		  AND is_deleted = FALSE
		RETURNING ` + vehicleColumns

	result, err := scanVehicle(p.db.QueryRow(
		ctx,
		query,
		id,
		vehicle.VehiclePlate,
		vehicle.Name,
		vehicle.Owner,
		vehicle.GPSDeviceID,
	))
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("vehicle not found")
		}
		return nil, fmt.Errorf("update vehicle: %w", err)
	}

	return result, nil
}

func (p *VehiclePersistence) UpdateVehicleStatus(
	ctx context.Context,
	id string,
	req dto.UpdateVehicleStatusRequest,
) (*model.Vehicle, error) {
	query := `
		UPDATE vehicles
		SET
			is_enabled = $2,
			updated_at = NOW()
		WHERE id = $1
		  AND is_deleted = FALSE
		RETURNING ` + vehicleColumns

	result, err := scanVehicle(p.db.QueryRow(
		ctx,
		query,
		id,
		req.IsEnabled,
	))
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("vehicle not found")
		}
		return nil, fmt.Errorf("update vehicle status: %w", err)
	}

	return result, nil
}

func (p *VehiclePersistence) DeleteVehicle(
	ctx context.Context,
	id string,
) error {
	query := `
		UPDATE vehicles
		SET
			is_deleted = TRUE,
			is_enabled = FALSE,
			updated_at = NOW()
		WHERE id = $1
		  AND is_deleted = FALSE
	`

	tag, err := p.db.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete vehicle: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return fmt.Errorf("vehicle not found")
	}

	return nil
}
func (r *VehiclePersistence) GetVehicleByDeviceID(
	ctx context.Context,
	deviceID string,
) (*model.Vehicle, error) {

	query := `
        SELECT
            id,
            vehicle_plate,
            name,
            owner,
            gps_device_id,
            is_enabled,
            is_deleted,
            updated_at
        FROM public.vehicles
        WHERE gps_device_id = $1
          AND is_deleted = false
        LIMIT 1
    `

	var vehicle model.Vehicle

	err := r.db.QueryRow(ctx, query, deviceID).Scan(
		&vehicle.ID,
		&vehicle.VehiclePlate,
		&vehicle.Name,
		&vehicle.Owner,
		&vehicle.GPSDeviceID,
		&vehicle.IsEnabled,
		&vehicle.IsDeleted,
		&vehicle.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}

		return nil, fmt.Errorf("get vehicle by device ID: %w", err)
	}

	return &vehicle, nil
}
