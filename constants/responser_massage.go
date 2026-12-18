package constants

import "errors"

var (
	ErrNameRequired    = errors.New("name is required")
	ErrPhoneRequired   = errors.New("phone number is required")
	ErrStatusRequired  = errors.New("status is required")
	ErrInvalidLocation = errors.New("invalid location")
	ErrUnauthorized    = errors.New("unauthorized")
)
