package auth

import "errors"

type RegisterRequest struct {
	PhoneNumber string `json:"phone_number"`
	Password    string `json:"password"`
}

func (r *RegisterRequest) Validate() error {
	if r.PhoneNumber == "" {
		return errors.New("phone number is required")
	}

	if r.Password == "" {
		return errors.New("password is required")
	}

	return nil
}

type LoginRequest struct {
	PhoneNumber string `json:"phone_number"`
	Password    string `json:"password"`
}

func (r *LoginRequest) Validate() error {
	if r.PhoneNumber == "" {
		return errors.New("phone number is required")
	}

	if r.Password == "" {
		return errors.New("password is required")
	}

	return nil
}

type UpdateRequest struct {
	ID          string `json:"id"`
	PhoneNumber string `json:"phone_number"`
	Password    string `json:"password"`
}

func (r *UpdateRequest) Validate() error {
	if r.ID == "" {
		return errors.New("user id is required")
	}

	if r.PhoneNumber == "" && r.Password == "" {
		return errors.New("at least one field must be updated")
	}

	return nil
}

type RefreshTokenRequest struct {
	Token string `json:"refresh_token"`
}
type LogoutRequest struct {
	Token string `json:"refresh_token"`
}
