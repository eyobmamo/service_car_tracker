package auth

import (
    "context"
    "crypto/sha256"
    "encoding/hex"
    "errors"
    "strings"

    "golang.org/x/crypto/bcrypt"

    auth_port "FMTS/internal/constants/interfaces/auth"
    auth_model "FMTS/internal/constants/model/auth"
)

var (
    ErrInvalidCredentials = errors.New("invalid phone number or password")
    ErrAccountDisabled    = errors.New("account is disabled")
    ErrAccountInactive    = errors.New("account is inactive")
    ErrAccountBanned      = errors.New("account is banned")
    ErrAccountDeleted     = errors.New("account is deleted")
    ErrInvalidToken       = errors.New("invalid or expired token")
    ErrUserIDRequired     = errors.New("user ID is required")
    ErrPasswordRequired   = errors.New("password is required")
)

type authService struct {
    authRepo      auth_port.AuthRepository
    tokenProvider auth_port.TokenProvider
}

func NewAuthService(
    authRepo auth_port.AuthRepository,
    tokenProvider auth_port.TokenProvider,
) auth_port.AuthService {
    return &authService{
        authRepo:      authRepo,
        tokenProvider: tokenProvider,
    }
}

// hashToken hashes refresh tokens before database storage.
func hashToken(token string) string {
    hash := sha256.Sum256([]byte(token))
    return hex.EncodeToString(hash[:])
}

// checkAccountStatus checks whether an owner account is allowed to authenticate.
func checkAccountStatus(user *auth_model.AuthUser) error {
    if user == nil {
        return ErrInvalidCredentials
    }

    if user.IsDeleted {
        return ErrAccountDeleted
    }

    if user.IsBanned {
        return ErrAccountBanned
    }

    if !user.IsEnabled {
        return ErrAccountDisabled
    }

    if !user.IsActive {
        return ErrAccountInactive
    }

    return nil
}

// removeSensitiveData ensures passwords and password hashes are never returned.
func removeSensitiveData(user *auth_model.AuthUser) {
    if user == nil {
        return
    }

    user.Password = ""
    user.PasswordHash = ""
}

// Register creates a new owner account.
func (s *authService) Register(
    ctx context.Context,
    user *auth_model.AuthUser,
) (*auth_model.AuthUser, error) {

    if user == nil {
        return nil, errors.New("user information is required")
    }

    user.Phone = strings.TrimSpace(user.Phone)

    if user.Phone == "" {
        return nil, errors.New("phone number is required")
    }

    if user.Password == "" {
        return nil, ErrPasswordRequired
    }

    // Public registration must never choose its own role.
    user.Role = "OWNER"

    passwordHash, err := bcrypt.GenerateFromPassword(
        []byte(user.Password),
        bcrypt.DefaultCost,
    )
    if err != nil {
        return nil, err
    }

    user.PasswordHash = string(passwordHash)
    user.Password = ""

    registeredUser, err := s.authRepo.Create(ctx, user)
    if err != nil {
        return nil, err
    }

    removeSensitiveData(registeredUser)

    return registeredUser, nil
}

// Login authenticates an owner using phone number and password.
func (s *authService) Login(
    ctx context.Context,
    credentials *auth_model.Credentials,
) (*auth_model.TokenResponse, error) {

    if credentials == nil {
        return nil, ErrInvalidCredentials
    }

    credentials.PhoneNumber = strings.TrimSpace(credentials.PhoneNumber)

    if credentials.PhoneNumber == "" || credentials.Password == "" {
        return nil, ErrInvalidCredentials
    }

    user, err := s.authRepo.FindByPhone(ctx, credentials.PhoneNumber)
    if err != nil {
        return nil, ErrInvalidCredentials
    }

    if err := checkAccountStatus(user); err != nil {
        return nil, err
    }

    if err := bcrypt.CompareHashAndPassword(
        []byte(user.PasswordHash),
        []byte(credentials.Password),
    ); err != nil {
        return nil, ErrInvalidCredentials
    }

    accessToken, err := s.tokenProvider.GenerateAccessToken(user)
    if err != nil {
        return nil, err
    }

    refreshToken, expiresAt, err := s.tokenProvider.GenerateRefreshToken(user)
    if err != nil {
        return nil, err
    }

    // Store only the hash of the refresh JWT.
    if err := s.authRepo.SaveRefreshToken(
        ctx,
        user.ID,
        hashToken(refreshToken),
        expiresAt,
    ); err != nil {
        return nil, err
    }

    if err := s.authRepo.UpdateLastLogin(ctx, user.ID); err != nil {
        return nil, err
    }

    removeSensitiveData(user)

    return &auth_model.TokenResponse{
        User:         user,
        AccessToken:  accessToken,
        RefreshToken: refreshToken,
    }, nil
}

// Update updates the authenticated owner's profile.
func (s *authService) Update(
    ctx context.Context,
    user *auth_model.AuthUser,
) (*auth_model.AuthUser, error) {

    if user == nil || strings.TrimSpace(user.ID) == "" {
        return nil, ErrUserIDRequired
    }

    existingUser, err := s.authRepo.FindByID(ctx, user.ID)
    if err != nil {
        return nil, err
    }

    if err := checkAccountStatus(existingUser); err != nil {
        return nil, err
    }

    // Update only fields provided by the request.
    if strings.TrimSpace(user.Name) != "" {
        existingUser.Name = strings.TrimSpace(user.Name)
    }

    if strings.TrimSpace(user.Phone) != "" {
        existingUser.Phone = strings.TrimSpace(user.Phone)
    }

    if user.Email != "" {
        existingUser.Email = user.Email
    }

    if user.Address != "" {
        existingUser.Address = user.Address
    }

    if user.ContactPersonName != "" {
        existingUser.ContactPersonName = user.ContactPersonName
    }

    if user.ContactPersonPhone != "" {
        existingUser.ContactPersonPhone = user.ContactPersonPhone
    }

    // Change the password only when a new password is provided.
    if user.Password != "" {
        passwordHash, err := bcrypt.GenerateFromPassword(
            []byte(user.Password),
            bcrypt.DefaultCost,
        )
        if err != nil {
            return nil, err
        }

        existingUser.PasswordHash = string(passwordHash)
    }

    // Do not allow this endpoint to change role or account status.
    updatedUser, err := s.authRepo.Update(ctx, existingUser)
    if err != nil {
        return nil, err
    }

    removeSensitiveData(updatedUser)

    return updatedUser, nil
}

// RefreshToken validates, rotates and returns a new token pair.
func (s *authService) RefreshToken(
    ctx context.Context,
    refresh *auth_model.RefreshToken,
) (*auth_model.TokenResponse, error) {

    if refresh == nil || strings.TrimSpace(refresh.Token) == "" {
        return nil, ErrInvalidToken
    }

    ownerID, err := s.tokenProvider.ValidateRefreshToken(refresh.Token)
    if err != nil {
        return nil, ErrInvalidToken
    }

    user, err := s.authRepo.FindByID(ctx, ownerID)
    if err != nil {
        return nil, ErrInvalidToken
    }

    if err := checkAccountStatus(user); err != nil {
        return nil, err
    }

    accessToken, err := s.tokenProvider.GenerateAccessToken(user)
    if err != nil {
        return nil, err
    }

    newRefreshToken, expiresAt, err := s.tokenProvider.GenerateRefreshToken(user)
    if err != nil {
        return nil, err
    }

    // The repository must atomically revoke the old token and save the new one.
    err = s.authRepo.RotateRefreshToken(
        ctx,
        hashToken(refresh.Token),
        hashToken(newRefreshToken),
        user.ID,
        expiresAt,
    )
    if err != nil {
        return nil, ErrInvalidToken
    }

    removeSensitiveData(user)

    return &auth_model.TokenResponse{
        User:         user,
        AccessToken:  accessToken,
        RefreshToken: newRefreshToken,
    }, nil
}

// Logout revokes the supplied refresh token.
func (s *authService) Logout(
    ctx context.Context,
    logout *auth_model.Logout,
) error {

    if logout == nil || strings.TrimSpace(logout.Token) == "" {
        return ErrInvalidToken
    }

    _, err := s.tokenProvider.ValidateRefreshToken(logout.Token)
    if err != nil {
        return ErrInvalidToken
    }

    return s.authRepo.RevokeRefreshToken(
        ctx,
        hashToken(logout.Token),
    )
}