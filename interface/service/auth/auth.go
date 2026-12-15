package auth

import (
	"context"

	auth_model "ST/constants/models/auth"
)

type AuthService interface {
	Register(ctx context.Context, user *auth_model.AuthUsers) (*auth_model.AuthUsers, error)

	Login(ctx context.Context, credentials *auth_model.Credentials) (*auth_model.TokenResponse, error)

	Update(ctx context.Context, user *auth_model.AuthUsers) (*auth_model.AuthUsers, error)

	RefreshToken(ctx context.Context, refresh *auth_model.RefreshToken) (*auth_model.TokenResponse, error)

	Logout(ctx context.Context, logout *auth_model.Logout) error
}
