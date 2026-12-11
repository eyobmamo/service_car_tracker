package auth

import (
    "context"

    auth_model "FMTS/internal/constants/model/auth"
)

type AuthService interface {
    Register(ctx context.Context, user *auth_model.AuthUser) (*auth_model.AuthUser, error)

    Login(ctx context.Context, credentials *auth_model.Credentials) (*auth_model.TokenResponse, error)

    Update(ctx context.Context, user *auth_model.AuthUser) (*auth_model.AuthUser, error)

    RefreshToken(ctx context.Context, refresh *auth_model.RefreshToken) (*auth_model.TokenResponse, error)

    Logout(ctx context.Context, logout *auth_model.Logout) error
}