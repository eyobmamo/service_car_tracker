package persistence

import (
	"ST/constants"
	dto "ST/constants/dtos"
	owner_model "ST/constants/models"
	"context"
)

type OwnerPersistence interface {
	CreateOwner(
		ctx context.Context,
		owner *owner_model.Owner,
	) (*owner_model.Owner, error)

	GetOwnerByID(
		ctx context.Context,
		id string,
	) (*owner_model.Owner, error)

	ListOwners(
		ctx context.Context,
		filter constants.FilterParam,
	) ([]owner_model.Owner, int64, error)

	UpdateOwner(
		ctx context.Context,
		id string,
		owner *owner_model.Owner,
	) (*owner_model.Owner, error)

	UpdateOwnerStatus(
		ctx context.Context,
		id string,
		req dto.UpdateOwnerStatusRequest,
		isEnabled *bool,
		isActive *bool,
		isBanned *bool,
	) (*owner_model.Owner, error)

	DeleteOwner(
		ctx context.Context,
		id string,
	) error
}
