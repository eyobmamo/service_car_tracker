package service

import "errors"

// Sentinel errors. Handlers map these to HTTP status codes with errors.Is.
// Anything else is treated as an internal / upstream failure.
var (
	ErrUnauthorized     = errors.New("unauthorized")
	ErrInvalidLocation  = errors.New("invalid location")
	ErrGroupNotFound    = errors.New("Telegram group not found")
	ErrLocationNotFound = errors.New("location not found")
)
