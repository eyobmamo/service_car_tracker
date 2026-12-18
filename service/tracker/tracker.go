package service

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	constants "ST/constants"
	locationDtos "ST/constants/dtos/location"
	telegramPort "ST/interface/persistance/telegram_group"
	telegramRepo "ST/interface/persistance/telegram_group"
	locationrepo "ST/interface/persistance/tracking"
	vehiclePort "ST/interface/persistance/vehicle"
	locationservice "ST/interface/service/location"
)

type Tracker struct {
	vehicleRepo     vehiclePort.VehiclePersistence
	locationRepo    locationrepo.LocationRepository
	telegramRepo    telegramRepo.TgGroupRepository
	telegramMapping telegramPort.MappingRepository
	telegramBot     telegramPort.TelegramLocationPort

	interval time.Duration

	mu    sync.Mutex
	gates map[string]*locationGate
}

type locationGate struct {
	mu          sync.Mutex
	lastAttempt time.Time
}

var _ locationservice.LocationTracker = (*Tracker)(nil)

func NewTracker(
	vehicleRepo vehiclePort.VehiclePersistence,
	locationRepo locationrepo.LocationRepository,
	telegramRepo telegramPort.TgGroupRepository,
	telegramMapping telegramPort.MappingRepository,
	telegramBot telegramPort.TelegramLocationPort,
	interval time.Duration,
) (*Tracker, error) {
	if vehicleRepo == nil {
		return nil, fmt.Errorf("vehicle repository is required")
	}

	if locationRepo == nil {
		return nil, fmt.Errorf("location repository is required")
	}
	if telegramRepo == nil {
		return nil, fmt.Errorf("telegram repository is required")
	}

	if telegramBot == nil {
		return nil, fmt.Errorf("telegram bot is required")
	}

	if telegramMapping == nil {
		return nil, fmt.Errorf("telegram mapping repository is required")
	}

	if interval <= 0 {
		interval = 5 * time.Second
	}

	return &Tracker{
		vehicleRepo:  vehicleRepo,
		locationRepo: locationRepo,
		interval:     interval,
		gates:        make(map[string]*locationGate),
		telegramBot:  telegramBot,
		// telegramRepo: telegamRepo,
		telegramMapping: telegramMapping,
	}, nil
}

func (t *Tracker) gateFor(vehicleID string) *locationGate {
	t.mu.Lock()
	defer t.mu.Unlock()

	gate, exists := t.gates[vehicleID]
	if !exists {
		gate = &locationGate{}
		t.gates[vehicleID] = gate
	}

	return gate
}

func (t *Tracker) UpdateLocation(
	ctx context.Context,
	DeviceID string,
	latitude float64,
	longitude float64,
) (bool, error) {

	DeviceID = strings.TrimSpace(DeviceID)

	if DeviceID == "" {
		return false, constants.ErrUnauthorized
	}

	// Authenticate the GPS device.
	vehicle, err := t.vehicleRepo.GetVehicleByDeviceID(ctx, DeviceID)
	if err != nil {
		return false, fmt.Errorf("authenticate GPS device: %w", err)
	}

	mapping, err := t.telegramMapping.GetMappingByVehicleID(ctx, vehicle.ID)
	if err != nil {
		return false, fmt.Errorf("get mapping by vehicle ID: %w", err)
	}

	if mapping == nil || !mapping.IsActive {
		return false, fmt.Errorf("vehicle is not mapped to an active telegram group")
	}

	telegramGroup, err := t.telegramRepo.GetGroupByID(ctx, mapping.TelegramGroupID)
	if err != nil {
		return false, fmt.Errorf("get telegram group by ID: %w", err)
	}

	// Validate coordinates.
	if latitude < -90 || latitude > 90 ||
		longitude < -180 || longitude > 180 ||
		(latitude == 0 && longitude == 0) {
		return false, constants.ErrInvalidLocation
	}

	// Use the canonical application vehicle ID from the database.
	vehicleID := strings.TrimSpace(vehicle.ID)

	if vehicleID == "" {
		return false, fmt.Errorf("vehicle ID is missing")
	}

	gate := t.gateFor(vehicleID)

	gate.mu.Lock()
	defer gate.mu.Unlock()

	// Throttle frequent GPS updates.
	if !gate.lastAttempt.IsZero() &&
		time.Since(gate.lastAttempt) < t.interval {
		return true, nil
	}

	location := &locationDtos.DeviceLocation{
		DeviceID:  vehicleID,
		Latitude:  latitude,
		Longitude: longitude,
		UpdatedAt: time.Now(),
	}

	// Persist the latest location.
	var messageID int
	if messageID, err = t.telegramBot.SendLiveLocation(ctx, string(telegramGroup.TelegramChatID), telegramPort.Location{Latitude: location.Latitude, Longitude: location.Longitude}, ""); err != nil {
		return false, fmt.Errorf("save latest location: %w", err)
	}
	fmt.Printf("Sent live location to Telegram group %d with message ID %d\n", telegramGroup.TelegramChatID, messageID)

	gate.lastAttempt = time.Now()

	return false, nil
}

func (t *Tracker) GetLatestLocation(
	ctx context.Context,
	vehicleID string,
) (locationDtos.DeviceLocation, error) {

	vehicleID = strings.TrimSpace(vehicleID)

	if vehicleID == "" {
		return locationDtos.DeviceLocation{}, fmt.Errorf("vehicle ID is required")
	}

	location, err := t.locationRepo.GetLatestLocation(ctx, vehicleID)
	if err != nil {
		return locationDtos.DeviceLocation{}, fmt.Errorf("get latest location: %w", err)
	}

	return *location, nil
}
