package auth
 
import "time"

type Credentials struct {
    PhoneNumber string
    Password    string
}

type AuthUsermini struct {
    ID          string `json:"id"`
    PhoneNumber string `json:"phone_number"`
    Role        string `json:"role"`
}

type AuthUser struct {
    ID           string    `json:"id"`
    PhoneNumber  string    `json:"phone_number"`
    Password     string    `json:"-"`
    PasswordHash string    `json:"-"`
    Role         string    `json:"role"`
    IsActive     bool      `json:"is_active"`
    CreatedAt    time.Time `json:"created_at"`
    UpdatedAt    time.Time `json:"updated_at"`
}

type TokenResponse struct {
    User         *AuthUser `json:"user"`
    AccessToken  string    `json:"access_token"`
    RefreshToken string    `json:"refresh_token"`
}

type RefreshToken struct {
    Token string `json:"refresh_token"`
}

type Logout struct {
    Token string `json:"refresh_token"`
}



type AuthUsers struct {
    ID                string    `json:"id"`
    Name              string    `json:"name"`
    Phone             string    `json:"phone"`
    Email             string    `json:"email,omitempty"`
    Address           string    `json:"address,omitempty"`

    ContactPersonName  string    `json:"contact_person_name,omitempty"`
    ContactPersonPhone string    `json:"contact_person_phone,omitempty"`

    Password          string    `json:"-"`
    PasswordHash      string    `json:"-"`

    Role              string    `json:"role"`

    IsEnabled         bool      `json:"is_enabled"`
    IsActive          bool      `json:"is_active"`
    IsBanned          bool      `json:"is_banned"`
    IsDeleted         bool      `json:"is_deleted"`

    LastLoginAt       *time.Time `json:"last_login_at,omitempty"`

    CreatedAt         time.Time `json:"created_at"`
    UpdatedAt         time.Time `json:"updated_at"`
}