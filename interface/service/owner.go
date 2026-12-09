package owner

import (
	"context"

	"ST/constants"
	dto "ST/constants/dtos"
	model "ST/constants/models"
)

type OwnerPortService interface {
	CreateOwner(
		ctx context.Context,
		req *model.Owner,
		createdBy string,
	) (*model.Owner, error)

	GetOwnerByID(
		ctx context.Context,
		id string,
	) (*model.Owner, error)

	GetOwnerByUserID(
		ctx context.Context,
		userID string,
	) (*model.Owner, error)

	ListOwners(
		ctx context.Context,
		query constants.FilterParam,
	) ([]model.Owner, int64, error)

	UpdateOwner(
		ctx context.Context,
		id string,
		req *model.Owner,
		updatedBy string,
	) (*model.Owner, error)

	UpdateOwnerStatus(
		ctx context.Context,
		id string,
		req dto.UpdateOwnerStatusRequest,
		updatedBy string,
	) (*model.Owner, error)

	DeleteOwner(
		ctx context.Context,
		id string,
		deletedBy string,
	) error
}
