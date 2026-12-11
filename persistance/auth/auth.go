package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	auth_model "FMTS/internal/constants/model/auth"
	auth_port "FMTS/internal/constants/interfaces/auth"

	"github.com/lib/pq"
)

type authRepository struct {
	db *sql.DB
}

func NewAuthRepository(db *sql.DB) auth_port.AuthRepository {
	return &authRepository{
		db: db,
	}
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

// scanAuthUser scans an owner database row into AuthUser.
func scanAuthUser(row interface {
	Scan(dest ...any) error
}) (*auth_model.AuthUser, error) {
	user := &auth_model.AuthUser{}

	var (
		email              sql.NullString
		address            sql.NullString
		contactPersonName  sql.NullString
		contactPersonPhone sql.NullString
		lastLoginAt        sql.NullTime
	)

	err := row.Scan(
		&user.ID,
		&user.Name,
		&user.Phone,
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
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	user.Email = email.String
	user.Address = address.String
	user.ContactPersonName = contactPersonName.String
	user.ContactPersonPhone = contactPersonPhone.String

	if lastLoginAt.Valid {
		user.LastLoginAt = &lastLoginAt.Time
	}

	return user, nil
}

// Create inserts a new owner account.
func (r *authRepository) Create(
	ctx context.Context,
	user *auth_model.AuthUser,
) (*auth_model.AuthUser, error) {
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

	createdUser, err := scanAuthUser(r.db.QueryRowContext(
		ctx,
		query,
		strings.TrimSpace(user.Name),
		strings.TrimSpace(user.Phone),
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
) (*auth_model.AuthUser, error) {
	query := `
		SELECT ` + ownerSelectColumns + `
		FROM owners
		WHERE phone = $1
		  AND is_deleted = FALSE
		LIMIT 1
	`

	user, err := scanAuthUser(
		r.db.QueryRowContext(ctx, query, strings.TrimSpace(phone)),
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
) (*auth_model.AuthUser, error) {
	query := `
		SELECT ` + ownerSelectColumns + `
		FROM owners
		WHERE id = $1
		  AND is_deleted = FALSE
		LIMIT 1
	`

	user, err := scanAuthUser(
		r.db.QueryRowContext(ctx, query, id),
	)
	if err != nil {
		return nil, fmt.Errorf("find owner by ID: %w", err)
	}

	return user, nil
}

// Update updates an owner's profile and password hash.
func (r *authRepository) Update(
	ctx context.Context,
	user *auth_model.AuthUser,
) (*auth_model.AuthUser, error) {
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

	updatedUser, err := scanAuthUser(r.db.QueryRowContext(
		ctx,
		query,
		strings.TrimSpace(user.Name),
		strings.TrimSpace(user.Phone),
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

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("update last login: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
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

	_, err := r.db.ExecContext(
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

// RotateRefreshToken atomically revokes the old token and inserts the new one.
func (r *authRepository) RotateRefreshToken(
	ctx context.Context,
	oldTokenHash string,
	newTokenHash string,
	ownerID string,
	expiresAt time.Time,
) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin refresh token transaction: %w", err)
	}
	defer tx.Rollback()

	updateQuery := `
		UPDATE refresh_tokens
		SET revoked_at = NOW()
		WHERE token_hash = $1
		  AND owner_id = $2
		  AND revoked_at IS NULL
		  AND expires_at > NOW()
	`

	result, err := tx.ExecContext(
		ctx,
		updateQuery,
		oldTokenHash,
		ownerID,
	)
	if err != nil {
		return fmt.Errorf("revoke old refresh token: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check refresh token: %w", err)
	}

	if rows != 1 {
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

	_, err = tx.ExecContext(
		ctx,
		insertQuery,
		ownerID,
		newTokenHash,
		expiresAt,
	)
	if err != nil {
		return fmt.Errorf("insert new refresh token: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit refresh token rotation: %w", err)
	}

	return nil
}

// RevokeRefreshToken revokes an active refresh token.
func (r *authRepository) RevokeRefreshToken(
	ctx context.Context,
	tokenHash string,
) error {
	query := `
		UPDATE refresh_tokens
		SET revoked_at = NOW()
		WHERE token_hash = $1
		  AND revoked_at IS NULL
	`

	result, err := r.db.ExecContext(ctx, query, tokenHash)
	if err != nil {
		return fmt.Errorf("revoke refresh token: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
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
	var pgErr *pq.Error

	if errors.As(err, &pgErr) {
		return pgErr.Code == "23505" &&
			pgErr.Constraint == "idx_owners_phone_unique"
	}

	return false
}