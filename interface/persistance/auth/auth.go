package auth

import (
	"context"
	"time"

	auth_model "ST/constants/models/auth"
)

type AuthRepository interface {
	Create(ctx context.Context, user *auth_model.AuthUsers) (*auth_model.AuthUsers, error)

	FindByPhone(ctx context.Context, phone string) (*auth_model.AuthUsers, error)

	FindByID(ctx context.Context, id string) (*auth_model.AuthUsers, error)

	Update(ctx context.Context, user *auth_model.AuthUsers) (*auth_model.AuthUsers, error)

	UpdateLastLogin(ctx context.Context, id string) error

	// The token arguments are SHA-256 hashes, not raw JWTs.
	SaveRefreshToken(
		ctx context.Context,
		ownerID string,
		tokenHash string,
		expiresAt time.Time,
	) error

	// Must revoke the old token and insert the new token in one DB transaction.
	RotateRefreshToken(
		ctx context.Context,
		oldTokenHash string,
		newTokenHash string,
		ownerID string,
		expiresAt time.Time,
	) error

	RevokeRefreshToken(ctx context.Context, tokenHash string) error
}
