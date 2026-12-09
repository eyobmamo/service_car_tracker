package owner

import (
	"context"
	"errors"
	"strings"
	"time"

	"ST/constants"
	dto "ST/constants/dtos"
	model "ST/constants/models"
	persistence "ST/interface/persistance"
	service_port "ST/interface/service"
)

var (
	ErrOwnerNotFound       = errors.New("owner not found")
	ErrOwnerAlreadyExists  = errors.New("owner already exists")
	ErrOwnerUserIDRequired = errors.New("owner user id is required")
	ErrOwnerIDRequired     = errors.New("owner id is required")
	ErrOwnerDeleted        = errors.New("owner has been deleted")
	ErrOwnerBanned         = errors.New("owner is banned")
	ErrOwnerDisabled       = errors.New("owner is disabled")
)

type OwnerService struct {
	ownerRepo persistence.OwnerPersistence
}

func NewOwnerService(
	ownerRepo persistence.OwnerPersistence,
) service_port.OwnerPortService {
	return &OwnerService{
		ownerRepo: ownerRepo,
	}
}

// CreateOwner creates a new owner.
func (s *OwnerService) CreateOwner(
	ctx context.Context,
	req *model.Owner,
	createdBy string,
) (*model.Owner, error) {
	if req == nil {
		return nil, errors.New("owner request is required")
	}

	if strings.TrimSpace(req.UserID) == "" {
		return nil, ErrOwnerUserIDRequired
	}

	req.UserID = strings.TrimSpace(req.UserID)

	// Prevent duplicate owner registration for the same user.
	existing, err := s.ownerRepo.GetOwnerByID(
		ctx,
		req.UserID,
	)
	if err == nil && existing != nil {
		return nil, ErrOwnerAlreadyExists
	}

	if err != nil && !errors.Is(err, ErrOwnerNotFound) {
		return nil, err
	}

	now := time.Now()

	req.RegisteredAt = now
	req.UpdatedAt = now
	req.IsDeleted = false

	// New owners require admin approval.
	req.IsEnabled = false
	req.IsActive = false
	req.IsBanned = false

	if strings.TrimSpace(req.Status) == "" {
		req.Status = "PENDING"
	}

	created, err := s.ownerRepo.CreateOwner(
		ctx,
		req,
	)
	if err != nil {
		return nil, err
	}

	return created, nil
}

// GetOwnerByID retrieves an owner by ID.
func (s *OwnerService) GetOwnerByID(
	ctx context.Context,
	id string,
) (*model.Owner, error) {
	if strings.TrimSpace(id) == "" {
		return nil, ErrOwnerIDRequired
	}

	owner, err := s.ownerRepo.GetOwnerByID(
		ctx,
		id,
	)
	if err != nil {
		return nil, err
	}

	if owner == nil {
		return nil, ErrOwnerNotFound
	}

	if owner.IsDeleted {
		return nil, ErrOwnerDeleted
	}

	return owner, nil
}

// GetOwnerByUserID retrieves the owner linked to a user account.
func (s *OwnerService) GetOwnerByUserID(
	ctx context.Context,
	userID string,
) (*model.Owner, error) {
	if strings.TrimSpace(userID) == "" {
		return nil, ErrOwnerUserIDRequired
	}

	owner, err := s.ownerRepo.GetOwnerByID(
		ctx,
		userID,
	)
	if err != nil {
		return nil, err
	}

	if owner == nil {
		return nil, ErrOwnerNotFound
	}

	if owner.IsDeleted {
		return nil, ErrOwnerDeleted
	}

	return owner, nil
}

// ListOwners retrieves owners using filters and pagination.
func (s *OwnerService) ListOwners(
	ctx context.Context,
	query constants.FilterParam,
) ([]model.Owner, int64, error) {
	owners, total, err := s.ownerRepo.ListOwners(
		ctx,
		query,
	)
	if err != nil {
		return nil, 0, err
	}

	return owners, total, nil
}

// UpdateOwner updates owner profile information.
func (s *OwnerService) UpdateOwner(
	ctx context.Context,
	id string,
	req *model.Owner,
	updatedBy string,
) (*model.Owner, error) {
	if strings.TrimSpace(id) == "" {
		return nil, ErrOwnerIDRequired
	}

	if req == nil {
		return nil, errors.New("owner update request is required")
	}

	existing, err := s.GetOwnerByID(
		ctx,
		id,
	)
	if err != nil {
		return nil, err
	}

	// Prevent changing the linked user account.
	req.UserID = existing.UserID

	req.UpdatedAt = time.Now()

	updated, err := s.ownerRepo.UpdateOwner(
		ctx,
		id,
		req,
	)
	if err != nil {
		return nil, err
	}

	return updated, nil
}

// UpdateOwnerStatus updates admin-controlled owner status.
func (s *OwnerService) UpdateOwnerStatus(
	ctx context.Context,
	id string,
	req dto.UpdateOwnerStatusRequest,
	updatedBy string,
) (*model.Owner, error) {
	if strings.TrimSpace(id) == "" {
		return nil, ErrOwnerIDRequired
	}

	_, err := s.GetOwnerByID(
		ctx,
		id,
	)
	if err != nil {
		return nil, err
	}

	// A banned owner must not remain enabled.
	if req.IsBanned != nil && *req.IsBanned {
		disabled := false
		req.IsEnabled = &disabled
	}

	updated, err := s.ownerRepo.UpdateOwnerStatus(
		ctx,
		id,
		req,
		req.IsEnabled,
		req.IsActive,
		req.IsBanned,
	)

	if err != nil {
		return nil, err
	}

	return updated, nil
}

// DeleteOwner performs a soft delete.
func (s *OwnerService) DeleteOwner(
	ctx context.Context,
	id string,
	deletedBy string,
) error {
	if strings.TrimSpace(id) == "" {
		return ErrOwnerIDRequired
	}

	_, err := s.GetOwnerByID(
		ctx,
		id,
	)
	if err != nil {
		return err
	}

	return s.ownerRepo.DeleteOwner(
		ctx,
		id,
	)
}
