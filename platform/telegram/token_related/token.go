package auth

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"

	auth_model "ST/constants/models/auth"
	auth_port "ST/interface/persistance/auth"
)

var (
	ErrInvalidToken      = errors.New("invalid token")
	ErrInvalidTokenType  = errors.New("invalid token type")
	ErrInvalidSigningKey = errors.New("invalid signing key")
	ErrInvalidUser       = errors.New("invalid user")
)

const (
	AccessTokenType  = "access"
	RefreshTokenType = "refresh"
)

type TokenProviderConfig struct {
	AccessSecret  string
	RefreshSecret string

	AccessTokenDuration  time.Duration
	RefreshTokenDuration time.Duration

	Issuer string
}

type tokenProvider struct {
	accessSecret    []byte
	refreshSecret   []byte
	accessDuration  time.Duration
	refreshDuration time.Duration

	issuer string
}

type AuthClaims struct {
	Role      string `json:"role"`
	TokenType string `json:"token_type"`

	jwt.RegisteredClaims
}

type TokenSecret struct {
	JWTAccessSecret    string
	JWTRefreshSecret   string
	JWTAccessDuration  time.Duration
	JWTRefreshDuration time.Duration
	JWTIssuer          string
}

// NewTokenProvider creates a JWT token provider.
func NewTokenProvider(
	tokenProviderConfig TokenSecret,
) (auth_port.TokenProvider, error) {

	if len(tokenProviderConfig.JWTAccessSecret) < 32 {
		return nil, fmt.Errorf(
			"%w: access secret must contain at least 32 bytes",
			ErrInvalidSigningKey,
		)
	}

	if len(tokenProviderConfig.JWTRefreshSecret) < 32 {
		return nil, fmt.Errorf(
			"%w: refresh secret must contain at least 32 bytes",
			ErrInvalidSigningKey,
		)
	}

	if tokenProviderConfig.JWTAccessDuration <= 0 {
		return nil, errors.New("access token duration must be positive")
	}

	if tokenProviderConfig.JWTRefreshDuration <= 0 {
		return nil, errors.New("refresh token duration must be positive")
	}

	if tokenProviderConfig.JWTIssuer == "" {
		tokenProviderConfig.JWTIssuer = "FMTS"
	}

	return &tokenProvider{
		accessSecret:    []byte(tokenProviderConfig.JWTAccessSecret),
		refreshSecret:   []byte(tokenProviderConfig.JWTRefreshSecret),
		accessDuration:  tokenProviderConfig.JWTAccessDuration,
		refreshDuration: tokenProviderConfig.JWTRefreshDuration,
		issuer:          tokenProviderConfig.JWTIssuer,
	}, nil
}

// GenerateAccessToken generates a signed access JWT.
func (p *tokenProvider) GenerateAccessToken(
	user *auth_model.AuthUsers,
) (string, error) {

	if user == nil || user.ID == "" {
		return "", ErrInvalidUser
	}

	now := time.Now()

	claims := AuthClaims{
		Role:      user.Role,
		TokenType: AccessTokenType,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    p.issuer,
			Subject:   user.ID,
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(p.accessDuration)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signedToken, err := token.SignedString(p.accessSecret)
	if err != nil {
		return "", fmt.Errorf("generate access token: %w", err)
	}

	return signedToken, nil
}

// GenerateRefreshToken generates a signed refresh JWT and returns its expiry.
func (p *tokenProvider) GenerateRefreshToken(
	user *auth_model.AuthUsers,
) (string, time.Time, error) {

	if user == nil || user.ID == "" {
		return "", time.Time{}, ErrInvalidUser
	}

	now := time.Now()
	expiresAt := now.Add(p.refreshDuration)

	claims := AuthClaims{
		Role:      user.Role,
		TokenType: RefreshTokenType,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    p.issuer,
			Subject:   user.ID,
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			ID:        generateTokenID(),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signedToken, err := token.SignedString(p.refreshSecret)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("generate refresh token: %w", err)
	}

	return signedToken, expiresAt, nil
}

// ValidateRefreshToken validates the refresh JWT and returns the owner ID.
func (p *tokenProvider) ValidateRefreshToken(
	rawToken string,
) (string, error) {

	if rawToken == "" {
		return "", ErrInvalidToken
	}

	claims := &AuthClaims{}
	token, err := jwt.ParseWithClaims(
		rawToken,
		claims,
		func(token *jwt.Token) (interface{}, error) {
			// Only allow HS256
			if token.Method != jwt.SigningMethodHS256 {
				return nil, ErrInvalidToken
			}

			return p.refreshSecret, nil
		},

		jwt.WithValidMethods([]string{
			jwt.SigningMethodHS256.Alg(),
		}),
		jwt.WithIssuer(p.issuer),
		jwt.WithExpirationRequired(),
	)

	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrInvalidToken, err)
	}

	if token == nil || !token.Valid {
		return "", ErrInvalidToken
	}

	if claims.TokenType != RefreshTokenType {
		return "", ErrInvalidTokenType
	}

	if claims.Subject == "" {
		return "", ErrInvalidToken
	}

	return claims.Subject, nil
}

// generateTokenID generates a unique JWT ID.
func generateTokenID() string {
	return jwt.NewNumericDate(time.Now()).String() + "-" +
		fmt.Sprintf("%d", time.Now().UnixNano())
}
