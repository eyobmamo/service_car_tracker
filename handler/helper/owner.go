package core

import (
	"time"

	owner_dto "ST/constants/dtos"
	owner_model "ST/constants/models"
)

func MapCreateOwnerRequestToOwner(
	req owner_dto.CreateOwnerRequest,
) *owner_model.Owner {
	now := time.Now()

	return &owner_model.Owner{
		// UserID: req.UserID,

		Name:    req.Name,
		Phone:   req.Phone,
		Email:   req.Email,
		Address: req.Address,

		ContactPersonName:  req.ContactPersonName,
		ContactPersonPhone: req.ContactPersonPhone,
		// ContactPersonEmail: req.ContactPersonEmail,

		Status: true,
		// IsActive:     false,
		// IsEnabled:    false,
		// IsBanned:     false,
		IsDeleted:    false,
		RegisteredAt: now,
		UpdatedAt:    now,
	}
}

func MapUpdateOwnerRequestToOwner(
	req owner_dto.UpdateOwnerRequest,
) *owner_model.Owner {
	owner := &owner_model.Owner{}

	if req.Name != nil {
		owner.Name = *req.Name
	}

	if req.Phone != nil {
		owner.Phone = *req.Phone
	}

	if req.Email != nil {
		owner.Email = *req.Email
	}

	if req.Address != nil {
		owner.Address = *req.Address
	}

	if req.ContactPersonName != nil {
		owner.ContactPersonName = *req.ContactPersonName
	}

	if req.ContactPersonPhone != nil {
		owner.ContactPersonPhone = *req.ContactPersonPhone
	}

	// if req.ContactPersonEmail != nil {
	// 	owner.ContactPersonEmail = *req.ContactPersonEmail
	// }

	return owner
}
