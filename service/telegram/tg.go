package telegram

import (
	constants "ST/constants"
	"context"
	"errors"
	"fmt"
	"strings"

	TG "ST/interface/persistance/telegram_group"
	grouprepo "ST/interface/persistance/telegram_group"
	vehiclePort "ST/interface/persistance/vehicle"
)

var (
	ErrGroupNotFound    = errors.New("telegram group not found")
	ErrMappingNotFound  = errors.New("vehicle group mapping not found")
	ErrGroupHasMappings = errors.New("telegram group has linked vehicles")
	ErrGroupInactive    = errors.New("telegram group is disabled")
)

type GroupService struct {
	groupRepo   grouprepo.TgGroupRepository
	mappingRepo grouprepo.MappingRepository
	vehicleRepo vehiclePort.VehiclePersistence
}

func NewTelegramServices(
	groupRepo grouprepo.TgGroupRepository,
	mappingRepo grouprepo.MappingRepository,
	vehicleRepo vehiclePort.VehiclePersistence,
) (*GroupService, error) {
	if groupRepo == nil {
		return nil, fmt.Errorf("Telegram group repository is required")
	}

	if mappingRepo == nil {
		return nil, fmt.Errorf("vehicle group mapping repository is required")
	}

	if vehicleRepo == nil {
		return nil, fmt.Errorf("vehicle repository is required")
	}

	return &GroupService{
		groupRepo:   groupRepo,
		mappingRepo: mappingRepo,
		vehicleRepo: vehicleRepo,
	}, nil
}

// --------------------------------------------------
// GROUP MANAGEMENT
// --------------------------------------------------

func (s *GroupService) RegisterGroup(
	ctx context.Context,
	chatID int64,
	groupName string,
) error {
	groupName = strings.TrimSpace(groupName)

	if chatID == 0 {
		return fmt.Errorf("Telegram chat ID is required")
	}

	if groupName == "" {
		return fmt.Errorf("group name is required")
	}

	if len(groupName) > 255 {
		return fmt.Errorf("group name cannot exceed 255 characters")
	}

	return s.groupRepo.RegisterGroup(ctx, chatID, groupName)
}

func (s *GroupService) UpdateGroup(
	ctx context.Context,
	groupID int64,
	groupName string,
) error {
	groupName = strings.TrimSpace(groupName)

	if groupID <= 0 {
		return fmt.Errorf("valid group ID is required")
	}

	if groupName == "" {
		return fmt.Errorf("group name is required")
	}

	if len(groupName) > 255 {
		return fmt.Errorf("group name cannot exceed 255 characters")
	}

	return s.groupRepo.UpdateGroup(ctx, groupID, groupName)
}

func (s *GroupService) GetGroupByID(
	ctx context.Context,
	groupID int64,
) (TG.Group, error) {
	if groupID <= 0 {
		return TG.Group{}, fmt.Errorf("valid group ID is required")
	}

	result, err := s.groupRepo.GetGroupByID(ctx, groupID)
	if err != nil {
		return TG.Group{}, fmt.Errorf("get group by ID: %w", err)
	}

	return *result, nil
}

func (s *GroupService) ListGroups(
	ctx context.Context,
	params constants.FilterParam,
) ([]TG.Group, int64, error) {

	groups, total, err := s.groupRepo.ListGroups(ctx, params)
	if err != nil {
		return nil, 0, fmt.Errorf("list Telegram groups: %w", err)
	}

	return groups, total, nil
}

func (s *GroupService) DeleteGroup(
	ctx context.Context,
	groupID int64,
) error {
	if groupID <= 0 {
		return fmt.Errorf("valid group ID is required")
	}

	// Prevent deletion while vehicles are linked.
	count, err := s.mappingRepo.CountByGroupID(ctx, groupID)
	if err != nil {
		return fmt.Errorf("check group mappings: %w", err)
	}

	if count > 0 {
		return ErrGroupHasMappings
	}

	return s.groupRepo.DeleteGroup(ctx, groupID)
}

func (s *GroupService) SetGroupStatus(
	ctx context.Context,
	groupID int64,
	isActive bool,
) error {
	if groupID <= 0 {
		return fmt.Errorf("valid group ID is required")
	}

	return s.groupRepo.SetGroupStatus(ctx, groupID, isActive)
}

// --------------------------------------------------
// VEHICLE VALIDATION
// --------------------------------------------------

func (s *GroupService) validateVehicle(
	ctx context.Context,
	vehicleID string,
) error {
	vehicleID = strings.TrimSpace(vehicleID)

	if vehicleID == "" {
		return fmt.Errorf("vehicle ID is required")
	}

	_, err := s.vehicleRepo.GetVehicleByID(ctx, vehicleID)
	if err != nil {
		return fmt.Errorf("resolve vehicle: %w", err)
	}

	return nil
}

func (s *GroupService) validateGroup(
	ctx context.Context,
	groupID int64,
) error {
	if groupID <= 0 {
		return fmt.Errorf("valid group ID is required")
	}

	group, err := s.groupRepo.GetGroupByID(ctx, groupID)
	if err != nil {
		return err
	}

	if !group.IsActive {
		return ErrGroupInactive
	}

	return nil
}

// --------------------------------------------------
// VEHICLE-GROUP MAPPING
// --------------------------------------------------

func (s *GroupService) LinkVehicleToGroup(
	ctx context.Context,
	vehicleID string,
	groupID int64,
	ownerID string,
) error {
	vehicleID = strings.TrimSpace(vehicleID)
	ownerID = strings.TrimSpace(ownerID)

	if ownerID == "" {
		return fmt.Errorf("owner ID is required")
	}

	if err := s.validateVehicle(ctx, vehicleID); err != nil {
		return err
	}

	if err := s.validateGroup(ctx, groupID); err != nil {
		return err
	}

	mapping := grouprepo.VehicleGroupMapping{
		VehicleID:       vehicleID,
		OwnerID:         ownerID,
		TelegramGroupID: groupID,
		IsActive:        true,
	}

	if err := s.mappingRepo.LinkVehicleToGroup(ctx, mapping); err != nil {
		return fmt.Errorf("link vehicle to Telegram group: %w", err)
	}

	return nil
}

func (s *GroupService) UpdateVehicleGroup(
	ctx context.Context,
	vehicleID string,
	groupID int64,
	ownerID string,
) error {
	vehicleID = strings.TrimSpace(vehicleID)
	ownerID = strings.TrimSpace(ownerID)

	if ownerID == "" {
		return fmt.Errorf("owner ID is required")
	}

	if err := s.validateVehicle(ctx, vehicleID); err != nil {
		return err
	}

	if err := s.validateGroup(ctx, groupID); err != nil {
		return err
	}

	return s.mappingRepo.UpdateMapping(
		ctx,
		vehicleID,
		groupID,
		ownerID,
	)
}

func (s *GroupService) GetVehicleGroup(
	ctx context.Context,
	vehicleID string,
) (any, error) {
	vehicleID = strings.TrimSpace(vehicleID)

	if err := s.validateVehicle(ctx, vehicleID); err != nil {
		return nil, err
	}

	mapping, err := s.mappingRepo.GetByVehicleID(ctx, vehicleID)
	if err != nil {
		return nil, err
	}

	return mapping, nil
}

func (s *GroupService) GetAllVehicleGroupMappings(
	ctx context.Context,
	filter constants.FilterParam,
) (any, int64, error) {
	

	mappings, total, err := s.mappingRepo.ListMappings(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("list vehicle group mappings: %w", err)
	}

	return mappings, total, nil
}

func (s *GroupService) GetGroupVehicles(
	ctx context.Context,
	groupID int64,
	page int,
	perPage int,
) (any, int64, error) {
	if groupID <= 0 {
		return nil, 0, fmt.Errorf("valid group ID is required")
	}

	if _, err := s.groupRepo.GetGroupByID(ctx, groupID); err != nil {
		return nil, 0, err
	}

	page, perPage = normalizePagination(page, perPage)

	mappings, total, err := s.mappingRepo.ListByGroupID(
		ctx,
		groupID,
		perPage,
		(page-1)*perPage,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("get group vehicles: %w", err)
	}

	return mappings, total, nil
}

func (s *GroupService) UnlinkVehicleFromGroup(
	ctx context.Context,
	vehicleID string,
) error {
	vehicleID = strings.TrimSpace(vehicleID)

	if err := s.validateVehicle(ctx, vehicleID); err != nil {
		return err
	}

	return s.mappingRepo.DeleteByVehicleID(ctx, vehicleID)
}

func (s *GroupService) EnableVehicleGroup(
	ctx context.Context,
	vehicleID string,
) error {
	vehicleID = strings.TrimSpace(vehicleID)

	if err := s.validateVehicle(ctx, vehicleID); err != nil {
		return err
	}

	mapping, err := s.mappingRepo.GetByVehicleID(ctx, vehicleID)
	if err != nil {
		return err
	}

	if err := s.validateGroup(ctx, mapping.TelegramGroupID); err != nil {
		return err
	}

	return s.mappingRepo.SetMappingStatus(ctx, vehicleID, true)
}

func (s *GroupService) DisableVehicleGroup(
	ctx context.Context,
	vehicleID string,
) error {
	vehicleID = strings.TrimSpace(vehicleID)

	if err := s.validateVehicle(ctx, vehicleID); err != nil {
		return err
	}

	return s.mappingRepo.SetMappingStatus(ctx, vehicleID, false)
}

// --------------------------------------------------
// HELPERS
// --------------------------------------------------

func normalizePagination(page, perPage int) (int, int) {
	if page < 1 {
		page = 1
	}

	if perPage < 1 {
		perPage = 10
	}

	if perPage > 100 {
		perPage = 100
	}

	return page, perPage
}
