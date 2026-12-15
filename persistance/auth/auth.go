package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	auth_model "ST/constants/models/auth"
	auth_port "ST/interface/persistance/auth"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type authRepository struct {
	db *pgxpool.Pool
}

func NewAuthRepository(db *pgxpool.Pool) auth_port.AuthRepository {
	return &authRepository{db: db}
}

var (
	ErrUserNotFound        = errors.New("owner not found")
	ErrPhoneAlreadyExists  = errors.New("phone number already exists")
	ErrRefreshTokenInvalid = errors.New("invalid or expired refresh token")
)

const ownerSelectColumns = `
	id,
	name,
	phone,
	email,
	address,
	contact_person_name,
	contact_person_phone,
	password_hash,
	role,
	is_enabled,
	is_active,
	is_banned,
	is_deleted,
	last_login_at,
	created_at,
	updated_at
`

// scanAuthUsers scans a PostgreSQL row into AuthUsers.
func scanAuthUsers(row interface {
	Scan(dest ...any) error
}) (*auth_model.AuthUsers, error) {
	user := &auth_model.AuthUsers{}

	var (
		phone              pgtype.Text
		email              pgtype.Text
		address            pgtype.Text
		contactPersonName  pgtype.Text
		contactPersonPhone pgtype.Text
		lastLoginAt        pgtype.Timestamptz
	)

	err := row.Scan(
		&user.ID,
		&user.Name,
		&phone,
		&email,
		&address,
		&contactPersonName,
		&contactPersonPhone,
		&user.PasswordHash,
		&user.Role,
		&user.IsEnabled,
		&user.IsActive,
		&user.IsBanned,
		&user.IsDeleted,
		&lastLoginAt,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	if phone.Valid {
		user.Phone = phone.String
	}

	if email.Valid {
		user.Email = email.String
	}

	if address.Valid {
		user.Address = address.String
	}

	if contactPersonName.Valid {
		user.ContactPersonName = contactPersonName.String
	}

	if contactPersonPhone.Valid {
		user.ContactPersonPhone = contactPersonPhone.String
	}

	if lastLoginAt.Valid {
		user.LastLoginAt = &lastLoginAt.Time
	}

	return user, nil
}

// Create inserts a new owner account.
func (r *authRepository) Create(
	ctx context.Context,
	user *auth_model.AuthUsers,
) (*auth_model.AuthUsers, error) {
	query := `
		INSERT INTO owners (
			name,
			phone,
			email,
			address,
			contact_person_name,
			contact_person_phone,
			password_hash,
			role
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, 'OWNER')
		RETURNING ` + ownerSelectColumns

	createdUser, err := scanAuthUsers(r.db.QueryRow(
		ctx,
		query,
		strings.TrimSpace(user.Name),
		nullableString(user.Phone),
		nullableString(user.Email),
		nullableString(user.Address),
		nullableString(user.ContactPersonName),
		nullableString(user.ContactPersonPhone),
		user.PasswordHash,
	))

	if err != nil {
		if isUniqueViolation(err) {
			return nil, ErrPhoneAlreadyExists
		}
		return nil, fmt.Errorf("create owner: %w", err)
	}

	return createdUser, nil
}

// FindByPhone retrieves an owner using their phone number.
func (r *authRepository) FindByPhone(
	ctx context.Context,
	phone string,
) (*auth_model.AuthUsers, error) {
	query := `
		SELECT ` + ownerSelectColumns + `
		FROM owners
		WHERE phone = $1
		  AND is_deleted = FALSE
		LIMIT 1
	`

	user, err := scanAuthUsers(
		r.db.QueryRow(ctx, query, strings.TrimSpace(phone)),
	)

	if err != nil {
		return nil, fmt.Errorf("find owner by phone: %w", err)
	}

	return user, nil
}

// FindByID retrieves an owner using their UUID.
func (r *authRepository) FindByID(
	ctx context.Context,
	id string,
) (*auth_model.AuthUsers, error) {
	query := `
		SELECT ` + ownerSelectColumns + `
		FROM owners
		WHERE id = $1
		  AND is_deleted = FALSE
		LIMIT 1
	`

	user, err := scanAuthUsers(
		r.db.QueryRow(ctx, query, id),
	)

	if err != nil {
		return nil, fmt.Errorf("find owner by ID: %w", err)
	}

	return user, nil
}

// Update updates an owner's profile and password hash.
func (r *authRepository) Update(
	ctx context.Context,
	user *auth_model.AuthUsers,
) (*auth_model.AuthUsers, error) {
	query := `
		UPDATE owners
		SET
			name = $1,
			phone = $2,
			email = $3,
			address = $4,
			contact_person_name = $5,
			contact_person_phone = $6,
			password_hash = $7,
			updated_at = NOW()
		WHERE id = $8
		  AND is_deleted = FALSE
		RETURNING ` + ownerSelectColumns

	updatedUser, err := scanAuthUsers(r.db.QueryRow(
		ctx,
		query,
		strings.TrimSpace(user.Name),
		nullableString(user.Phone),
		nullableString(user.Email),
		nullableString(user.Address),
		nullableString(user.ContactPersonName),
		nullableString(user.ContactPersonPhone),
		user.PasswordHash,
		user.ID,
	))

	if err != nil {
		if isUniqueViolation(err) {
			return nil, ErrPhoneAlreadyExists
		}
		return nil, fmt.Errorf("update owner: %w", err)
	}

	return updatedUser, nil
}

// UpdateLastLogin updates the last successful login timestamp.
func (r *authRepository) UpdateLastLogin(
	ctx context.Context,
	id string,
) error {
	query := `
		UPDATE owners
		SET
			last_login_at = NOW(),
			updated_at = NOW()
		WHERE id = $1
		  AND is_deleted = FALSE
	`

	tag, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("update last login: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return ErrUserNotFound
	}

	return nil
}

// SaveRefreshToken stores the SHA-256 hash of a refresh token.
func (r *authRepository) SaveRefreshToken(
	ctx context.Context,
	ownerID string,
	tokenHash string,
	expiresAt time.Time,
) error {
	query := `
		INSERT INTO refresh_tokens (
			owner_id,
			token_hash,
			expires_at
		)
		VALUES ($1, $2, $3)
	`

	_, err := r.db.Exec(
		ctx,
		query,
		ownerID,
		tokenHash,
		expiresAt,
	)

	if err != nil {
		return fmt.Errorf("save refresh token: %w", err)
	}

	return nil
}

// RotateRefreshToken atomically revokes the old token and inserts a new one.
func (r *authRepository) RotateRefreshToken(
	ctx context.Context,
	oldTokenHash string,
	newTokenHash string,
	ownerID string,
	expiresAt time.Time,
) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin refresh token transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	updateQuery := `
		UPDATE refresh_tokens
		SET revoked_at = NOW()
		WHERE token_hash = $1
		  AND owner_id = $2
		  AND revoked_at IS NULL
		  AND expires_at > NOW()
	`

	tag, err := tx.Exec(
		ctx,
		updateQuery,
		oldTokenHash,
		ownerID,
	)

	if err != nil {
		return fmt.Errorf("revoke old refresh token: %w", err)
	}

	if tag.RowsAffected() != 1 {
		return ErrRefreshTokenInvalid
	}

	insertQuery := `
		INSERT INTO refresh_tokens (
			owner_id,
			token_hash,
			expires_at
		)
		VALUES ($1, $2, $3)
	`

	_, err = tx.Exec(
		ctx,
		insertQuery,
		ownerID,
		newTokenHash,
		expiresAt,
	)

	if err != nil {
		return fmt.Errorf("insert new refresh token: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit refresh token rotation: %w", err)
	}

	return nil
}

// RevokeRefreshToken revokes an active, unexpired refresh token.
func (r *authRepository) RevokeRefreshToken(
	ctx context.Context,
	tokenHash string,
) error {
	query := `
		UPDATE refresh_tokens
		SET revoked_at = NOW()
		WHERE token_hash = $1
		  AND revoked_at IS NULL
		  AND expires_at > NOW()
	`

	tag, err := r.db.Exec(ctx, query, tokenHash)
	if err != nil {
		return fmt.Errorf("revoke refresh token: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return ErrRefreshTokenInvalid
	}

	return nil
}

// nullableString converts empty strings into SQL NULL.
func nullableString(value string) interface{} {
	value = strings.TrimSpace(value)

	if value == "" {
		return nil
	}

	return value
}

// isUniqueViolation detects PostgreSQL unique constraint violations.
func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError

	if errors.As(err, &pgErr) {
		return pgErr.Code == "23505" &&
			pgErr.ConstraintName == "idx_owners_phone_unique"
	}

	return false
}
