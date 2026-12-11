package auth

import (
	"time"

	auth_model "ST/constants/models/auth"
)

type TokenProvider interface {
	GenerateAccessToken(user *auth_model.AuthUsers) (string, error)

	GenerateRefreshToken(
		user *auth_model.AuthUsers,
	) (string, time.Time, error)

	// Returns the user/owner ID from the validated refresh token.
	ValidateRefreshToken(token string) (string, error)
}
