package service

import (
	"context"
	"fmt"
	"math"
	"sync"
	"time"

	"go.uber.org/zap"

	"ST/interface/service/location"
	"ST/persistance"
)

type vehicleRepository interface {
	FindByToken(token string) (persistance.Vehicle, bool)
}

type locationState interface {
	MessageID(vehicle string) int
	SetMessageID(vehicle string, id int) error
}

type locationMessenger interface {
	SendText(ctx context.Context, chatID, text string) error
	SendLiveLocation(ctx context.Context, chatID string, lat, lon float64) (int, error)
	EditLiveLocation(ctx context.Context, chatID string, messageID int, lat, lon float64) error
}

type Tracker struct {
	vehicles  vehicleRepository
	state     locationState
	messenger locationMessenger
	interval  time.Duration
	log       *zap.Logger
	mu        sync.Mutex
	gates     map[string]*locationGate
}

type locationGate struct {
	mu          sync.Mutex
	lastAttempt time.Time
}

var _ location.LocationTracker = (*Tracker)(nil)

func NewTracker(
	// vehicles vehicleRepository,
	state locationState,
	messenger locationMessenger,
	interval time.Duration,
	log *zap.Logger,
) *Tracker {
	if log == nil {
		log = zap.NewNop()
	}
	return &Tracker{
		// vehicles:  vehicles,
		state:     state,
		messenger: messenger,
		interval:  interval,
		log:       log,
		gates:     make(map[string]*locationGate),
	}
}

func (t *Tracker) gateFor(vehicle string) *locationGate {
	t.mu.Lock()
	defer t.mu.Unlock()

	gate := t.gates[vehicle]
	if gate == nil {
		gate = &locationGate{}
		t.gates[vehicle] = gate
	}
	return gate
}

func (t *Tracker) UpdateLocation(
	ctx context.Context,
	token string,
	latitude float64,
	longitude float64,
) (bool, error) {
	vehicle, ok := t.vehicles.FindByToken(token)
	if !ok {
		return false, ErrUnauthorized
	}
	if math.IsNaN(latitude) || math.IsInf(latitude, 0) || latitude < -90 || latitude > 90 ||
		math.IsNaN(longitude) || math.IsInf(longitude, 0) || longitude < -180 || longitude > 180 ||
		(latitude == 0 && longitude == 0) {
		return false, fmt.Errorf("%w: vehicle=%q lat=%v lon=%v", ErrInvalidLocation, vehicle.Name, latitude, longitude)
	}

	gate := t.gateFor(vehicle.Name)
	gate.mu.Lock()
	defer gate.mu.Unlock()

	if time.Since(gate.lastAttempt) < t.interval {
		return true, nil
	}
	gate.lastAttempt = time.Now()

	if messageID := t.state.MessageID(vehicle.Name); messageID != 0 {
		if err := t.messenger.EditLiveLocation(ctx, vehicle.ChatID, messageID, latitude, longitude); err == nil {
			t.log.Debug("location updated", zap.String("vehicle", vehicle.Name))
			return false, nil
		} else {
			t.log.Warn("edit live location failed, starting a new one",
				zap.String("vehicle", vehicle.Name), zap.Error(err))
		}
	}

	if err := t.messenger.SendText(ctx, vehicle.ChatID, "Vehicle: "+vehicle.Name+" - live location"); err != nil {
		return false, fmt.Errorf("vehicle %q: send header: %w", vehicle.Name, err)
	}
	messageID, err := t.messenger.SendLiveLocation(ctx, vehicle.ChatID, latitude, longitude)
	if err != nil {
		return false, fmt.Errorf("vehicle %q: send live location: %w", vehicle.Name, err)
	}
	if err := t.state.SetMessageID(vehicle.Name, messageID); err != nil {
		t.log.Error("save state failed", zap.String("vehicle", vehicle.Name), zap.Error(err))
	}
	t.log.Info("live location started",
		zap.String("vehicle", vehicle.Name),
		zap.String("chat_id", vehicle.ChatID),
		zap.Int("message_id", messageID))
	return false, nil
}
