package owner

import (
	constants "ST/constants"
	"strings"
	"time"
)

type CreateOwnerRequest struct {
	UserID string `json:"user_id"`

	Name    string `json:"name"`
	Phone   string `json:"phone"`
	Email   string `json:"email"`
	Address string `json:"address"`

	ContactPersonName  string `json:"contact_person_name"`
	ContactPersonPhone string `json:"contact_person_phone"`
	ContactPersonEmail string `json:"contact_person_email"`
}

func (r *CreateOwnerRequest) Validate() error {
	r.Name = strings.TrimSpace(r.Name)
	r.Phone = strings.TrimSpace(r.Phone)
	r.Email = strings.ToLower(strings.TrimSpace(r.Email))

	if r.Name == "" {
		return constants.ErrNameRequired
	}

	if r.Phone == "" {
		return constants.ErrPhoneRequired
	}

	return nil
}

type UpdateOwnerRequest struct {
	Name    *string `json:"name"`
	Phone   *string `json:"phone"`
	Email   *string `json:"email"`
	Address *string `json:"address"`

	ContactPersonName  *string `json:"contact_person_name"`
	ContactPersonPhone *string `json:"contact_person_phone"`
	ContactPersonEmail *string `json:"contact_person_email"`
}

func (r *UpdateOwnerRequest) Validate() error {
	if r.Name != nil && strings.TrimSpace(*r.Name) == "" {
		return constants.ErrNameRequired
	}

	if r.Phone != nil && strings.TrimSpace(*r.Phone) == "" {
		return constants.ErrPhoneRequired
	}

	return nil
}

type UpdateOwnerStatusRequest struct {
	IsEnabled *bool `json:"is_enabled"`
	// IsBanned  *bool `json:"is_banned"`
	// IsActive  *bool `json:"is_active"`
}

func (r *UpdateOwnerStatusRequest) Validate() error {
	if r.IsEnabled == nil {
		// r.IsBanned == nil &&
		// r.IsActive == nil {
		return constants.ErrStatusRequired
	}

	return nil
}

type OwnerListQuery struct {
	Search    string
	Status    string
	IsActive  *bool
	IsEnabled *bool
	IsBanned  *bool

	Page     int
	PageSize int

	SortBy    string
	SortOrder string

	RegisteredFrom *time.Time
	RegisteredTo   *time.Time
}
