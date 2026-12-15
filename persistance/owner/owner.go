package owner

import (
	"ST/constants"
	owner_model "ST/constants/models"
	persistence_port "ST/interface/persistance"
	"ST/utils"
	"context"
	"fmt"
	"strings"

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
        INSERT INTO public.owners (
            name,
            phone,
            email,
            address,
            contact_person_name,
            contact_person_phone,
            role,
			status
        )
        VALUES ($1, $2, $3, $4, $5, $6, $7,$8)
        RETURNING
            id,
            name,
            phone,
            email,
            address,
            contact_person_name,
            contact_person_phone,
            role,
            registered_at,
            is_deleted,
			status
    `

	result := &owner_model.Owner{}

	// Default role to USER if not provided.
	role := owner.Role
	if role == "" {
		role = "USER"
	}

	err := p.db.QueryRow(
		ctx,
		query,
		// owner.UserID,
		owner.Name,
		owner.Phone,
		owner.Email,
		owner.Address,
		owner.ContactPersonName,
		owner.ContactPersonPhone,
		role,
		owner.Status,
	).Scan(
		&result.ID,
		// &result.UserID,
		&result.Name,
		&result.Phone,
		&result.Email,
		&result.Address,
		&result.ContactPersonName,
		&result.ContactPersonPhone,
		&result.Role,
		&result.RegisteredAt,
		&result.IsDeleted,
		&result.Status,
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

	// Check if ID is a valid UUID.
	if strings.TrimSpace(id) == "" {
		return nil, fmt.Errorf("owner ID is required")
	}

	if !utils.IsValidUUID(id) {
		return nil, fmt.Errorf("owner ID is not a valid UUID")
	}

	query := `
        SELECT
            id,
            name,
            COALESCE(phone, ''),
            COALESCE(email, ''),
            COALESCE(address, ''),
            COALESCE(contact_person_name, ''),
            COALESCE(contact_person_phone, ''),
            role,
            registered_at,
            created_at,
            updated_at,
            last_login_at,
            is_deleted,
            deleted_at
        FROM public.owners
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
		&result.Role,
		&result.RegisteredAt,
		&result.CreatedAt,
		&result.UpdatedAt,
		&result.LastLoginAt,
		&result.IsDeleted,
		&result.DeletedAt,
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

	// Search by name, phone, email, or contact person.
	if filter.Search != "" {
		args = append(args, "%"+filter.Search+"%")
		conditions = append(
			conditions,
			fmt.Sprintf(
				`(name ILIKE $%d OR phone ILIKE $%d OR email ILIKE $%d OR contact_person_name ILIKE $%d)`,
				len(args),
				len(args),
				len(args),
				len(args),
			),
		)
	}

	whereClause := " WHERE " + strings.Join(conditions, " AND ")

	// Count total matching owners.
	countQuery := `
        SELECT COUNT(*)
        FROM public.owners
    ` + whereClause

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

	if filter.Page > 1 {
		offset = (filter.Page - 1) * limit
	}

	args = append(args, limit)
	limitParam := len(args)

	args = append(args, offset)
	offsetParam := len(args)

	// Fetch owners.
	query := `
        SELECT
            id,
            name,
            COALESCE(phone, ''),
            COALESCE(email, ''),
            COALESCE(address, ''),
            COALESCE(contact_person_name, ''),
            COALESCE(contact_person_phone, ''),
            role,
            registered_at,
            created_at,
            updated_at,
            last_login_at,
            is_deleted,
            deleted_at
        FROM public.owners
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
			&owner.Role,
			&owner.RegisteredAt,
			&owner.CreatedAt,
			&owner.UpdatedAt,
			&owner.LastLoginAt,
			&owner.IsDeleted,
			&owner.DeletedAt,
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

	// Validate owner ID.
	if strings.TrimSpace(id) == "" {
		return nil, fmt.Errorf("owner ID is required")
	}

	if !utils.IsValidUUID(id) {
		return nil, fmt.Errorf("owner ID is not a valid UUID")
	}

	query := `
        UPDATE public.owners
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
            COALESCE(phone, ''),
            COALESCE(email, ''),
            COALESCE(address, ''),
            COALESCE(contact_person_name, ''),
            COALESCE(contact_person_phone, ''),
            role,
            registered_at,
            created_at,
            updated_at,
            last_login_at,
            is_deleted,
            deleted_at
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
		&result.Role,
		&result.RegisteredAt,
		&result.CreatedAt,
		&result.UpdatedAt,
		&result.LastLoginAt,
		&result.IsDeleted,
		&result.DeletedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("owner not found")
		}

		return nil, fmt.Errorf("update owner: %w", err)
	}

	return result, nil
}

// UpdateOwnerStatus updates an owner's status.

// UpdateOwnerStatus updates only an owner's status.
func (p *OwnerPersistence) UpdateOwnerStatus(
	ctx context.Context,
	id string,
	status bool,
) error {

	// Validate owner ID.
	if strings.TrimSpace(id) == "" {
		return fmt.Errorf("owner ID is required")
	}

	if !utils.IsValidUUID(id) {
		return fmt.Errorf("owner ID is not a valid UUID")
	}

	query := `
        UPDATE public.owners
        SET status = $2
        WHERE id = $1
          AND is_deleted = FALSE
    `

	tag, err := p.db.Exec(ctx, query, id, status)
	if err != nil {
		return fmt.Errorf("update owner status: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return fmt.Errorf("owner not found")
	}

	return nil
}

// DeleteOwner performs a soft delete.

// DeleteOwner performs a soft delete.
func (p *OwnerPersistence) DeleteOwner(
	ctx context.Context,
	id string,
) error {

	// Validate owner ID.
	if strings.TrimSpace(id) == "" {
		return fmt.Errorf("owner ID is required")
	}

	if !utils.IsValidUUID(id) {
		return fmt.Errorf("owner ID is not a valid UUID")
	}

	query := `
        UPDATE public.owners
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
