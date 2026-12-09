package owner

import (
	"context"
	"fmt"
	"strings"

	"ST/constants"
	dto "ST/constants/dtos"
	owner_model "ST/constants/models"

	persistence_port "ST/interface/persistance"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type OwnerPersistence struct {
	db *pgxpool.Pool
}

func NewOwnerPersistence(db *pgxpool.Pool) *OwnerPersistence {
	return &OwnerPersistence{
		db: db,
	}
}

// Ensure OwnerPersistence implements the interface.
var _ persistence_port.OwnerPersistence = (*OwnerPersistence)(nil)

// CreateOwner inserts a new owner into the database.
func (p *OwnerPersistence) CreateOwner(
	ctx context.Context,
	owner *owner_model.Owner,
) (*owner_model.Owner, error) {
	query := `
		INSERT INTO owners (
			name,
			phone,
			email,
			address,
			contact_person_name,
			contact_person_phone,
			is_enabled,
			is_active,
			is_banned
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING
			id,
			name,
			phone,
			email,
			address,
			contact_person_name,
			contact_person_phone,
			is_enabled,
			is_active,
			is_banned,
			registered_at,
			is_deleted
	`

	result := &owner_model.Owner{}

	err := p.db.QueryRow(
		ctx,
		query,
		owner.Name,
		owner.Phone,
		owner.Email,
		owner.Address,
		owner.ContactPersonName,
		owner.ContactPersonPhone,
		owner.IsEnabled,
		owner.IsActive,
		owner.IsBanned,
	).Scan(
		&result.ID,
		&result.Name,
		&result.Phone,
		&result.Email,
		&result.Address,
		&result.ContactPersonName,
		&result.ContactPersonPhone,
		&result.IsEnabled,
		&result.IsActive,
		&result.IsBanned,
		&result.RegisteredAt,
		&result.IsDeleted,
	)

	if err != nil {
		return nil, fmt.Errorf("create owner: %w", err)
	}

	return result, nil
}

// GetOwnerByID retrieves an owner by ID.
func (p *OwnerPersistence) GetOwnerByID(
	ctx context.Context,
	id string,
) (*owner_model.Owner, error) {
	query := `
		SELECT
			id,
			name,
			phone,
			email,
			address,
			contact_person_name,
			contact_person_phone,
			is_enabled,
			is_active,
			is_banned,
			registered_at,
			is_deleted
		FROM owners
		WHERE id = $1
		  AND is_deleted = FALSE
	`

	result := &owner_model.Owner{}

	err := p.db.QueryRow(ctx, query, id).Scan(
		&result.ID,
		&result.Name,
		&result.Phone,
		&result.Email,
		&result.Address,
		&result.ContactPersonName,
		&result.ContactPersonPhone,
		&result.IsEnabled,
		&result.IsActive,
		&result.IsBanned,
		&result.RegisteredAt,
		&result.IsDeleted,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("owner not found")
		}
		return nil, fmt.Errorf("get owner by ID: %w", err)
	}

	return result, nil
}

// ListOwners returns owners with filtering and pagination.
func (p *OwnerPersistence) ListOwners(
	ctx context.Context,
	filter constants.FilterParam,
) ([]owner_model.Owner, int64, error) {
	var (
		args       []interface{}
		conditions []string
	)

	conditions = append(conditions, "is_deleted = FALSE")

	// Example search fields.
	// Adjust these to match your FilterParam structure.
	if filter.Search != "" {
		args = append(args, "%"+filter.Search+"%")
		conditions = append(
			conditions,
			fmt.Sprintf(
				"(name ILIKE $%d OR phone ILIKE $%d OR email ILIKE $%d)",
				len(args),
				len(args),
				len(args),
			),
		)
	}

	whereClause := " WHERE " + strings.Join(conditions, " AND ")

	countQuery := "SELECT COUNT(*) FROM owners" + whereClause

	var total int64
	err := p.db.QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("count owners: %w", err)
	}

	// Pagination defaults.
	limit := 20
	offset := 0

	if filter.PerPage > 0 {
		limit = filter.PerPage
	}

	if filter.Page*filter.PerPage > 0 {
		offset = (filter.Page - 1) * filter.PerPage
	}

	args = append(args, limit)
	limitParam := len(args)

	args = append(args, offset)
	offsetParam := len(args)

	query := `
		SELECT
			id,
			name,
			phone,
			email,
			address,
			contact_person_name,
			contact_person_phone,
			is_enabled,
			is_active,
			is_banned,
			registered_at,
			is_deleted
		FROM owners
	` + whereClause + fmt.Sprintf(`
		ORDER BY registered_at DESC
		LIMIT $%d
		OFFSET $%d
	`, limitParam, offsetParam)

	rows, err := p.db.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("list owners: %w", err)
	}
	defer rows.Close()

	owners := make([]owner_model.Owner, 0)

	for rows.Next() {
		var owner owner_model.Owner

		err := rows.Scan(
			&owner.ID,
			&owner.Name,
			&owner.Phone,
			&owner.Email,
			&owner.Address,
			&owner.ContactPersonName,
			&owner.ContactPersonPhone,
			&owner.IsEnabled,
			&owner.IsActive,
			&owner.IsBanned,
			&owner.RegisteredAt,
			&owner.IsDeleted,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("scan owner: %w", err)
		}

		owners = append(owners, owner)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate owners: %w", err)
	}

	return owners, total, nil
}

// UpdateOwner updates the owner information.
func (p *OwnerPersistence) UpdateOwner(
	ctx context.Context,
	id string,
	owner *owner_model.Owner,
) (*owner_model.Owner, error) {
	query := `
		UPDATE owners
		SET
			name = $2,
			phone = $3,
			email = $4,
			address = $5,
			contact_person_name = $6,
			contact_person_phone = $7,
			updated_at = NOW()
		WHERE id = $1
		  AND is_deleted = FALSE
		RETURNING
			id,
			name,
			phone,
			email,
			address,
			contact_person_name,
			contact_person_phone,
			is_enabled,
			is_active,
			is_banned,
			registered_at,
			is_deleted
	`

	result := &owner_model.Owner{}

	err := p.db.QueryRow(
		ctx,
		query,
		id,
		owner.Name,
		owner.Phone,
		owner.Email,
		owner.Address,
		owner.ContactPersonName,
		owner.ContactPersonPhone,
	).Scan(
		&result.ID,
		&result.Name,
		&result.Phone,
		&result.Email,
		&result.Address,
		&result.ContactPersonName,
		&result.ContactPersonPhone,
		&result.IsEnabled,
		&result.IsActive,
		&result.IsBanned,
		&result.RegisteredAt,
		&result.IsDeleted,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("owner not found")
		}
		return nil, fmt.Errorf("update owner: %w", err)
	}

	return result, nil
}

// UpdateOwnerStatus updates owner status flags.
func (p *OwnerPersistence) UpdateOwnerStatus(
	ctx context.Context,
	id string,
	req dto.UpdateOwnerStatusRequest,
	isEnabled *bool,
	isActive *bool,
	isBanned *bool,
) (*owner_model.Owner, error) {
	query := `
		UPDATE owners
		SET
			is_enabled = COALESCE($2, is_enabled),
			is_active = COALESCE($3, is_active),
			is_banned = COALESCE($4, is_banned),
			updated_at = NOW()
		WHERE id = $1
		  AND is_deleted = FALSE
		RETURNING
			id,
			name,
			phone,
			email,
			address,
			contact_person_name,
			contact_person_phone,
			is_enabled,
			is_active,
			is_banned,
			registered_at,
			is_deleted
	`

	result := &owner_model.Owner{}

	err := p.db.QueryRow(
		ctx,
		query,
		id,
		isEnabled,
		isActive,
		isBanned,
	).Scan(
		&result.ID,
		&result.Name,
		&result.Phone,
		&result.Email,
		&result.Address,
		&result.ContactPersonName,
		&result.ContactPersonPhone,
		&result.IsEnabled,
		&result.IsActive,
		&result.IsBanned,
		&result.RegisteredAt,
		&result.IsDeleted,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("owner not found")
		}
		return nil, fmt.Errorf("update owner status: %w", err)
	}

	return result, nil
}

// DeleteOwner performs a soft delete.
func (p *OwnerPersistence) DeleteOwner(
	ctx context.Context,
	id string,
) error {
	query := `
		UPDATE owners
		SET
			is_deleted = TRUE,
			deleted_at = NOW(),
			updated_at = NOW()
		WHERE id = $1
		  AND is_deleted = FALSE
	`

	tag, err := p.db.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete owner: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return fmt.Errorf("owner not found")
	}

	return nil
}
