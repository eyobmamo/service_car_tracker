package vehicle

import (
	"context"
	"fmt"
	"strings"

	"ST/constants"
	dto "ST/constants/dtos/vehicle"
	model "ST/constants/models"
	persistence_port "ST/interface/persistance/vehicle"
	service_port "ST/interface/service/vehicle"
)

type VehicleService struct {
	vehiclePersistence persistence_port.VehiclePersistence
}

func NewVehicleService(
	vehiclePersistence persistence_port.VehiclePersistence,
) service_port.VehiclePortService {
	return &VehicleService{
		vehiclePersistence: vehiclePersistence,
	}
}

var _ service_port.VehiclePortService = (*VehicleService)(nil)

// RegisterVehicle registers a new vehicle.
func (s *VehicleService) RegisterVehicle(
	ctx context.Context,
	req *model.Vehicle,

) (*model.Vehicle, error) {
	if req == nil {
		return nil, fmt.Errorf("vehicle request is required")
	}

	req.VehiclePlate = strings.TrimSpace(req.VehiclePlate)
	req.Name = strings.TrimSpace(req.Name)
	req.Owner = strings.TrimSpace(req.Owner)
	req.GPSDeviceID = strings.TrimSpace(req.GPSDeviceID)

	if req.VehiclePlate == "" {
		return nil, fmt.Errorf("vehicle plate is required")
	}

	if req.Name == "" {
		return nil, fmt.Errorf("vehicle name is required")
	}

	if req.Owner == "" {
		return nil, fmt.Errorf("owner ID is required")
	}

	// New vehicles are enabled by default.
	req.IsEnabled = true

	vehicle, err := s.vehiclePersistence.RegisterVehicle(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("register vehicle: %w", err)
	}

	return vehicle, nil
}

// GetVehicleByID retrieves a vehicle by its ID.
func (s *VehicleService) GetVehicleByID(
	ctx context.Context,
	id string,
) (*model.Vehicle, error) {
	id = strings.TrimSpace(id)

	if id == "" {
		return nil, fmt.Errorf("vehicle ID is required")
	}

	vehicle, err := s.vehiclePersistence.GetVehicleByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get vehicle: %w", err)
	}

	return vehicle, nil
}

// ListVehicles retrieves vehicles using the supplied filter.
func (s *VehicleService) ListVehicles(
	ctx context.Context,
	filter constants.FilterParam,
) ([]model.Vehicle, int64, error) {
	vehicles, total, err := s.vehiclePersistence.ListVehicles(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("list vehicles: %w", err)
	}

	return vehicles, total, nil
}

// UpdateVehicle updates vehicle details.
func (s *VehicleService) UpdateVehicle(
	ctx context.Context,
	id string,
	req *model.Vehicle,

) (*model.Vehicle, error) {
	id = strings.TrimSpace(id)

	if id == "" {
		return nil, fmt.Errorf("vehicle ID is required")
	}

	if req == nil {
		return nil, fmt.Errorf("vehicle request is required")
	}

	req.VehiclePlate = strings.TrimSpace(req.VehiclePlate)
	req.Name = strings.TrimSpace(req.Name)
	req.Owner = strings.TrimSpace(req.Owner)
	req.GPSDeviceID = strings.TrimSpace(req.GPSDeviceID)

	if req.VehiclePlate == "" {
		return nil, fmt.Errorf("vehicle plate is required")
	}

	if req.Name == "" {
		return nil, fmt.Errorf("vehicle name is required")
	}

	if req.Owner == "" {
		return nil, fmt.Errorf("owner ID is required")
	}

	vehicle, err := s.vehiclePersistence.UpdateVehicle(ctx, id, req)
	if err != nil {
		return nil, fmt.Errorf("update vehicle: %w", err)
	}

	return vehicle, nil
}

// UpdateVehicleStatus enables or disables a vehicle.
func (s *VehicleService) UpdateVehicleStatus(
	ctx context.Context,
	id string,
	req dto.UpdateVehicleStatusRequest,

) (*model.Vehicle, error) {
	id = strings.TrimSpace(id)

	if id == "" {
		return nil, fmt.Errorf("vehicle ID is required")
	}

	vehicle, err := s.vehiclePersistence.UpdateVehicleStatus(ctx, id, req)
	if err != nil {
		return nil, fmt.Errorf("update vehicle status: %w", err)
	}

	return vehicle, nil
}

// DeleteVehicle soft deletes a vehicle.
func (s *VehicleService) DeleteVehicle(
	ctx context.Context,
	id string,

) error {
	id = strings.TrimSpace(id)

	if id == "" {
		return fmt.Errorf("vehicle ID is required")
	}

	if err := s.vehiclePersistence.DeleteVehicle(ctx, id); err != nil {
		return fmt.Errorf("delete vehicle: %w", err)
	}

	return nil
}
