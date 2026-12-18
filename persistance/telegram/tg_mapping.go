package telegram_group

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	mappingrepo "ST/interface/persistance/telegram_group"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
    "ST/constants"
)

type MappingRepository struct {
	db *pgxpool.Pool
}

var _ mappingrepo.MappingRepository = (*MappingRepository)(nil)

func NewMappingRepository(db *pgxpool.Pool) *MappingRepository {
	return &MappingRepository{db: db}
}

// LinkVehicleToGroup links a vehicle to a telegram group.
func (r *MappingRepository) LinkVehicleToGroup(
	ctx context.Context,
	mapping mappingrepo.VehicleGroupMapping,
) error {
	query := `
        INSERT INTO public.telegram_group_mappings (
            vehicle_id,
            owner_id,
            telegram_group_id,
            is_active
        )
        VALUES ($1, $2, $3, $4)
    `

	_, err := r.db.Exec(
		ctx,
		query,
		strings.TrimSpace(mapping.VehicleID),
		strings.TrimSpace(mapping.OwnerID),
		mapping.TelegramGroupID,
		mapping.IsActive,
	)

	if err != nil {
		return fmt.Errorf("create vehicle group mapping: %w", err)
	}

	return nil
}

// UpdateMapping changes the vehicle's group and owner.
func (r *MappingRepository) UpdateMapping(
	ctx context.Context,
	vehicleID string,
	groupID int64,
	ownerID string,
) error {
	query := `
        UPDATE public.telegram_group_mappings
        SET
            telegram_group_id = $1,
            owner_id = $2,
            updated_at = NOW()
        WHERE vehicle_id = $3
    `

	result, err := r.db.Exec(
		ctx,
		query,
		groupID,
		strings.TrimSpace(ownerID),
		strings.TrimSpace(vehicleID),
	)

	if err != nil {
		return fmt.Errorf("update vehicle group mapping: %w", err)
	}

	return checkMappingRows(result)
}

// GetByVehicleID retrieves a mapping by vehicle ID.
func (r *MappingRepository) GetByVehicleID(
	ctx context.Context,
	vehicleID string,
) (*mappingrepo.VehicleGroupMapping, error) {
	query := `
        SELECT
            id,
            vehicle_id,
            owner_id,
            telegram_group_id,
            is_active,
            created_at,
            updated_at
        FROM public.telegram_group_mappings
        WHERE vehicle_id = $1
    `

	var mapping mappingrepo.VehicleGroupMapping

	err := r.db.QueryRow(
		ctx,
		query,
		strings.TrimSpace(vehicleID),
	).Scan(
		&mapping.ID,
		&mapping.VehicleID,
		&mapping.OwnerID,
		&mapping.TelegramGroupID,
		&mapping.IsActive,
		&mapping.CreatedAt,
		&mapping.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("vehicle group mapping not found: %w", err)
		}

		return nil, fmt.Errorf("get vehicle group mapping: %w", err)
	}

	return &mapping, nil
}

// ListMappings retrieves mappings with search,
// status filtering and pagination.
func (r *MappingRepository) ListMappings(
	ctx context.Context,
	filter constants.FilterParam,
) ([]mappingrepo.VehicleGroupMapping, int64, error) {
	search := strings.TrimSpace(filter.Search)
	isActive := parseActiveFilter(filter.Filter)

	limit := filter.PerPage
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	page := filter.Page
	if page <= 0 {
		page = 1
	}
	offset := (page - 1) * limit

	const fromAndWhere = `
		FROM public.telegram_group_mappings m
		INNER JOIN public.telegram_groups g
			ON g.id = m.telegram_group_id
		WHERE
			(
				$1 = ''
				OR m.vehicle_id ILIKE '%' || $1 || '%'
				OR m.owner_id ILIKE '%' || $1 || '%'
				OR g.group_name ILIKE '%' || $1 || '%'
				OR g.telegram_chat_id::TEXT ILIKE '%' || $1 || '%'
			)
			AND ($2::BOOLEAN IS NULL OR m.is_active = $2)
	`

	query := `
		SELECT
			m.id,
			m.vehicle_id,
			m.owner_id,
			m.telegram_group_id,
			m.is_active,
			m.created_at,
			m.updated_at
	` + fromAndWhere + `
		ORDER BY m.created_at DESC, m.id DESC
		LIMIT $3 OFFSET $4
	`

	rows, err := r.db.Query(ctx, query, search, isActive, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list vehicle group mappings: %w", err)
	}
	defer rows.Close()

	mappings := make([]mappingrepo.VehicleGroupMapping, 0)
	for rows.Next() {
		var mapping mappingrepo.VehicleGroupMapping
		if err := rows.Scan(
			&mapping.ID,
			&mapping.VehicleID,
			&mapping.OwnerID,
			&mapping.TelegramGroupID,
			&mapping.IsActive,
			&mapping.CreatedAt,
			&mapping.UpdatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("scan vehicle group mapping: %w", err)
		}
		mappings = append(mappings, mapping)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate vehicle group mappings: %w", err)
	}

	countQuery := `SELECT COUNT(*) ` + fromAndWhere

	var total int64
	if err := r.db.QueryRow(ctx, countQuery, search, isActive).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count vehicle group mappings: %w", err)
	}

	return mappings, total, nil
}

// ListByGroupID retrieves all vehicles assigned to a group.
func (r *MappingRepository) ListByGroupID(
	ctx context.Context,
	groupID int64,
	limit int,
	offset int,
) ([]mappingrepo.VehicleGroupMapping, int64, error) {
	query := `
        SELECT
            id,
            vehicle_id,
            owner_id,
            telegram_group_id,
            is_active,
            created_at,
            updated_at
        FROM public.telegram_group_mappings
        WHERE telegram_group_id = $1
        ORDER BY created_at DESC, id DESC
        LIMIT $2 OFFSET $3
    `

	rows, err := r.db.Query(
		ctx,
		query,
		groupID,
		limit,
		offset,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("list group vehicles: %w", err)
	}
	defer rows.Close()

	mappings := make([]mappingrepo.VehicleGroupMapping, 0)

	for rows.Next() {
		var mapping mappingrepo.VehicleGroupMapping

		if err := rows.Scan(
			&mapping.ID,
			&mapping.VehicleID,
			&mapping.OwnerID,
			&mapping.TelegramGroupID,
			&mapping.IsActive,
			&mapping.CreatedAt,
			&mapping.UpdatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("scan group vehicle: %w", err)
		}

		mappings = append(mappings, mapping)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate group vehicles: %w", err)
	}

	countQuery := `
        SELECT COUNT(*)
        FROM public.telegram_group_mappings
        WHERE telegram_group_id = $1
    `

	var total int64

	err = r.db.QueryRow(
		ctx,
		countQuery,
		groupID,
	).Scan(&total)

	if err != nil {
		return nil, 0, fmt.Errorf("count group vehicles: %w", err)
	}

	return mappings, total, nil
}

// DeleteByVehicleID removes a vehicle-group relationship.
func (r *MappingRepository) DeleteByVehicleID(
	ctx context.Context,
	vehicleID string,
) error {
	query := `
        DELETE FROM public.telegram_group_mappings
        WHERE vehicle_id = $1
    `

	result, err := r.db.Exec(
		ctx,
		query,
		strings.TrimSpace(vehicleID),
	)
	if err != nil {
		return fmt.Errorf("delete vehicle group mapping: %w", err)
	}

	return checkMappingRows(result)
}

// SetMappingStatus enables or disables a vehicle-group mapping.
func (r *MappingRepository) SetMappingStatus(
	ctx context.Context,
	vehicleID string,
	isActive bool,
) error {
	query := `
        UPDATE public.telegram_group_mappings
        SET
            is_active = $1,
            updated_at = NOW()
        WHERE vehicle_id = $2
    `

	result, err := r.db.Exec(
		ctx,
		query,
		isActive,
		strings.TrimSpace(vehicleID),
	)

	if err != nil {
		return fmt.Errorf("update vehicle group status: %w", err)
	}

	return checkMappingRows(result)
}

// CountByGroupID returns the number of vehicle mappings for a group.
func (r *MappingRepository) CountByGroupID(
	ctx context.Context,
	groupID int64,
) (int64, error) {
	query := `
        SELECT COUNT(*)
        FROM public.telegram_group_mappings
        WHERE telegram_group_id = $1
    `

	var total int64

	err := r.db.QueryRow(
		ctx,
		query,
		groupID,
	).Scan(&total)

	if err != nil {
		return 0, fmt.Errorf("count group mappings: %w", err)
	}

	return total, nil
}

func checkMappingRows(result pgconn.CommandTag) error {
	if result.RowsAffected() == 0 {
		return fmt.Errorf("vehicle group mapping not found")
	}

	return nil
}

func (r *MappingRepository) GetMappingByVehicleID(
	ctx context.Context,
	vehicleID string,
) (*mappingrepo.VehicleGroupMapping, error) {

	query := `
        SELECT
            id,
            vehicle_id,
            telegram_group_id,
            is_active,
            created_at,
            updated_at
        FROM public.vehicle_telegram_groups
        WHERE vehicle_id = $1
        LIMIT 1
    `

	var mapping mappingrepo.VehicleGroupMapping

	err := r.db.QueryRow(ctx, query, vehicleID).Scan(
		&mapping.ID,
		&mapping.VehicleID,
		&mapping.TelegramGroupID,
		&mapping.IsActive,
		&mapping.CreatedAt,
		&mapping.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}

		return nil, fmt.Errorf("get vehicle telegram group mapping: %w", err)
	}

	return &mapping, nil
}
