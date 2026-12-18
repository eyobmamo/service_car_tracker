package service

// import (
// 	"context"
// 	"errors"
// 	"fmt"
// 	"strings"

// 	"ST/utils/response"

// 	grouprepo "ST/interface/persistance/telegram_group"
// 	telegramPort "ST/interface/persistance/telegram_group"
// 	telegramservice "ST/interface/service/telegram"
// 	vehiclePort "ST/interface/service/vehicle"
// )

// // LocationSender sends a vehicle location to Telegram.

// type GroupService struct {
// 	groupRepo      grouprepo.TgGroupRepository
// 	locationSender telegramPort.TelegramLocationPort
// 	vehicleRepo    vehiclePort.VehiclePortService
// }

// var _ telegramservice.GroupService = (*GroupService)(nil)

// func NewGroupService(
// 	groupRepo grouprepo.TgGroupRepository,
// 	vechelRepo vehiclePort.VehiclePortService,
// 	locationSender telegramPort.TelegramLocationPort,
// ) (*GroupService, error) {
// 	if groupRepo == nil {
// 		return nil, fmt.Errorf("Telegram group repository is required")
// 	}

// 	if locationSender == nil {
// 		return nil, fmt.Errorf("location sender is required")
// 	}
// 	if vechelRepo == nil {
// 		return nil, fmt.Errorf("vehicle repository is required")
// 	}

// 	return &GroupService{
// 		groupRepo:      groupRepo,
// 		locationSender: locationSender,
// 		vehicleRepo:    vechelRepo,
// 	}, nil
// }

// func (s *GroupService) RegisterGroup(
// 	ctx context.Context,
// 	vehicleID string,
// 	chatID string,
// 	groupName string,
// ) error {
// 	vehicleID = strings.TrimSpace(vehicleID)
// 	groupName = strings.TrimSpace(groupName)

// 	if vehicleID == "" {
// 		return fmt.Errorf("vehicle ID is required")
// 	}

// 	if chatID == "" {
// 		return fmt.Errorf("Telegram chat ID is required")
// 	}

// 	if groupName == "" {
// 		return fmt.Errorf("group name is required")
// 	}

// 	// dbVehicle, err := s.vehicleRepo.GetVehicleByID(
// 	// 	ctx,
// 	// 	vehicleID,
// 	// )
// 	// if err != nil {
// 	// 	return fmt.Errorf("resolve vehicle ID: %w", err)
// 	// }

// 	return s.groupRepo.RegisterGroup(
// 		ctx,
// 		dbVehicle.ID,
// 		chatID,
// 		groupName,
// 	)
// }

// func (s *GroupService) GetGroupByVehicleID(
// 	ctx context.Context,
// 	vehicleID string,
// ) (*telegramservice.Group, error) {
// 	vehicleID = strings.TrimSpace(vehicleID)

// 	if vehicleID == "" {
// 		return nil, fmt.Errorf("vehicle ID is required")
// 	}

// 	dbVehicleID, err := s.vehicleRepo.GetVehicleByID(
// 		ctx,
// 		vehicleID,
// 	)
// 	if err != nil {
// 		return nil, fmt.Errorf("resolve vehicle ID: %w", err)
// 	}

// 	group, err := s.groupRepo.GetGroupByVehicleID(
// 		ctx,
// 		dbVehicleID.GPSDeviceID,
// 	)
// 	if err != nil {
// 		if errors.Is(err, errors.New(response.ErrGroupNotFound.Message)) {
// 			return nil, errors.New(response.ErrGroupNotFound.Message)
// 		}
// 		return nil, err
// 	}

// 	// Return the application's vehicle identifier,
// 	// not the PostgreSQL numeric ID.
// 	group.VehicleID = vehicleID

// 	return group, nil
// }

// func (s *GroupService) RemoveGroupByVehicleID(
// 	ctx context.Context,
// 	vehicleID string,
// ) error {
// 	vehicleID = strings.TrimSpace(vehicleID)

// 	if vehicleID == "" {
// 		return fmt.Errorf("vehicle ID is required")
// 	}

// 	dbVehicleID, err := s.vehicleRepo.GetVehicleByID(
// 		ctx,
// 		vehicleID,
// 	)
// 	if err != nil {
// 		return fmt.Errorf("resolve vehicle ID: %w", err)
// 	}

// 	return s.groupRepo.RemoveGroupByVehicleID(
// 		ctx,
// 		dbVehicleID.GPSDeviceID,
// 	)
// }

// func (s *GroupService) SendVehicleLocation(
// 	ctx context.Context,
// 	vehicleID string,
// 	latitude float64,
// 	longitude float64,
// 	message string,
// ) error {
// 	vehicleID = strings.TrimSpace(vehicleID)

// 	if vehicleID == "" {
// 		return fmt.Errorf("vehicle ID is required")
// 	}

// 	if latitude < -90 || latitude > 90 {
// 		return fmt.Errorf("latitude is out of range")
// 	}

// 	if longitude < -180 || longitude > 180 {
// 		return fmt.Errorf("longitude is out of range")
// 	}

// 	_, err := s.locationSender.SendLiveLocation(
// 		ctx,
// 		vehicleID,
// 		telegramPort.Location{Latitude: latitude,
// 			Longitude: longitude},

// 		message,
// 	)
// 	if err != nil {
// 		return fmt.Errorf("send vehicle location: %w", err)
// 	}
// 	return nil
// }

// // //	Package service has the business rules: authenticate the vehicle, validate
// // //
// // // the position, throttle, and keep ONE live-location message per vehicle in
// // // that vehicle's own Telegram group.
// // package service

// // import (
// // 	"context"
// // 	"fmt"
// // 	"sync"
// // 	"time"

// // 	"go.uber.org/zap"

// // 	"ST/persistance"
// // )

// // // Interfaces are defined here (where they are used) so layers stay swappable.

// // type VehicleRepo interface {
// // 	FindByToken(token string) (persistance.Vehicle, bool)
// // }

// // type StateRepo interface {
// // 	MessageID(vehicle string) int
// // 	SetMessageID(vehicle string, id int) error
// // }

// // type Messenger interface {
// // 	SendText(ctx context.Context, chatID, text string) error
// // 	SendLiveLocation(ctx context.Context, chatID string, lat, lon float64) (messageID int, err error)
// // 	EditLiveLocation(ctx context.Context, chatID string, messageID int, lat, lon float64) error
// // }

// // type Tracker struct {
// // 	vehicles VehicleRepo
// // 	state    StateRepo
// // 	msg      Messenger
// // 	interval time.Duration
// // 	log      *zap.Logger
// // 	mu       sync.Mutex
// // 	gates    map[string]*gate
// // }

// // type gate struct {
// // 	mu          sync.Mutex
// // 	lastAttempt time.Time
// // }

// // func NewTracker(v VehicleRepo, s StateRepo, m Messenger, interval time.Duration, log *zap.Logger) *Tracker {
// // 	return &Tracker{
// // 		vehicles: v,
// // 		state:    s,
// // 		msg:      m,
// // 		interval: interval,
// // 		log:      log,
// // 		gates:    map[string]*gate{},
// // 	}
// // }

// // func (t *Tracker) gateFor(vehicle string) *gate {
// // 	t.mu.Lock()
// // 	defer t.mu.Unlock()
// // 	g, ok := t.gates[vehicle]
// // 	if !ok {
// // 		g = &gate{}
// // 		t.gates[vehicle] = g
// // 	}
// // 	return g
// // }

// // // UpdateLocation authenticates a vehicle and publishes its latest GPS point.
// // // skipped=true means it was ignored because the last update was too recent.
// // func (t *Tracker) UpdateLocation(ctx context.Context, token string, lat, lon float64) (skipped bool, err error) {
// // 	v, ok := t.vehicles.FindByToken(token)
// // 	if !ok {
// // 		return false, ErrUnauthorized
// // 	}
// // 	if lat < -90 || lat > 90 || lon < -180 || lon > 180 || (lat == 0 && lon == 0) {
// // 		return false, fmt.Errorf("%w: vehicle=%q lat=%v lon=%v", ErrInvalidLocation, v.Name, lat, lon)
// // 	}

// // 	g := t.gateFor(v.Name)
// // 	g.mu.Lock()
// // 	defer g.mu.Unlock()

// // 	if time.Since(g.lastAttempt) < t.interval {
// // 		return true, nil
// // 	}
// // 	g.lastAttempt = time.Now() // also throttles retries when Telegram is failing

// // 	// 1) Move the existing pin.
// // 	if id := t.state.MessageID(v.Name); id != 0 {
// // 		err := t.msg.EditLiveLocation(ctx, v.ChatID, id, lat, lon)
// // 		if err == nil {
// // 			t.log.Debug("location updated", zap.String("vehicle", v.Name))
// // 			return false, nil
// // 		}
// // 		t.log.Warn("edit live location failed, starting a new one",
// // 			zap.String("vehicle", v.Name), zap.Error(err))
// // 	}

// // 	// 2) First point, or the old live message expired: start a new pin.
// // 	if err := t.msg.SendText(ctx, v.ChatID, "🚌 "+v.Name+" - live location"); err != nil {
// // 		return false, fmt.Errorf("vehicle %q: send header: %w", v.Name, err)
// // 	}
// // 	id, err := t.msg.SendLiveLocation(ctx, v.ChatID, lat, lon)
// // 	if err != nil {
// // 		return false, fmt.Errorf("vehicle %q: send live location: %w", v.Name, err)
// // 	}
// // 	if err := t.state.SetMessageID(v.Name, id); err != nil {
// // 		// not fatal: the pin works, we just may post a new one after a restart
// // 		t.log.Error("save state failed", zap.String("vehicle", v.Name), zap.Error(err))
// // 	}
// // 	t.log.Info("live location started",
// // 		zap.String("vehicle", v.Name), zap.String("chat_id", v.ChatID), zap.Int("message_id", id))
// // 	return false, nil
// // }
