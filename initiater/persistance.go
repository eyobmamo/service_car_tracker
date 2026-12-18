package initiater

import (
	"context"
	"fmt"

	ownerport "ST/interface/persistance"
	authport "ST/interface/persistance/auth"
	locationSenderPort "ST/interface/persistance/telegram_group"
	telegramPersistancePort "ST/interface/persistance/telegram_group"
	tracker_persistance_port "ST/interface/persistance/tracking"
	vehicleport "ST/interface/persistance/vehicle"
	authstorage "ST/persistance/auth"
	ownerstorage "ST/persistance/owner"
	telegramGroupStorage "ST/persistance/telegram"
	tracker_persistance "ST/persistance/tracker"
	vehiclestorage "ST/persistance/vehicle"
	"ST/platform/logger"
	telegramMessagePortImpl "ST/platform/telegram"
	token_provider "ST/platform/telegram/token_related"

	"github.com/jackc/pgx/v5/pgxpool"
)

// NewTelegramLocationSender

type PersistanceLayer struct {
	db                  *pgxpool.Pool
	owner               ownerport.OwnerPersistence
	vehicle             vehicleport.VehiclePersistence
	telegramGroup       telegramPersistancePort.TgGroupRepository
	telegramMapping     telegramPersistancePort.MappingRepository
	auth                authport.AuthRepository
	tokenProvider       authport.TokenProvider
	telegramMessagePort locationSenderPort.TelegramLocationPort
	tracker             tracker_persistance_port.LocationRepository
	logger              *logger.Logger
}

func InitPersistanceLayer(ctx context.Context, telegramBotToken string, tokenProviderConfig token_provider.TokenSecret, logger *logger.Logger) (PersistanceLayer, error) {
	db, err := NewPostgresPool(ctx)
	if err != nil {
		return PersistanceLayer{}, fmt.Errorf("initialize persistence layer: %w", err)
	}
	return newPersistanceLayer(db, telegramBotToken, tokenProviderConfig, logger), nil
}

func InitPersistanceLayerWithURL(ctx context.Context, databaseURL string, telegramBotToken string, tokenProviderConfig token_provider.TokenSecret, logger *logger.Logger) (PersistanceLayer, error) {
	db, err := newPostgresPool(ctx, databaseURL)
	if err != nil {
		return PersistanceLayer{}, fmt.Errorf("initialize persistence layer: %w", err)
	}

	return newPersistanceLayer(db, telegramBotToken, tokenProviderConfig, logger), nil
}

// tokenProviderConfig TokenSecret,
func newPersistanceLayer(db *pgxpool.Pool, telegramBotToken string, tokenProviderConfig token_provider.TokenSecret, logger *logger.Logger) PersistanceLayer {
	tokenProvider, err := token_provider.NewTokenProvider(tokenProviderConfig)
	if err != nil {
		panic(fmt.Errorf("failed to create token provider: %w", err))
	}

	result := telegramMessagePortImpl.NewTelegramBot(telegramBotToken, logger)

	telegramMessagePort, err := telegramMessagePortImpl.NewTelegramLocationSender(result)
	if err != nil {
		panic(fmt.Errorf("failed to create telegram location sender: %w", err))
	}

	//  tokenProverd,err:=token_provider.NewTokenProvider(tokenProvider)
	//  if err != nil {
	// 	panic(fmt.Errorf("failed to create token provider: %w", err))
	//  }

	tracker_persistance, err := tracker_persistance.NewLocationRepository(db)
	if err != nil {
		panic(fmt.Errorf("failed to create tracker persistence: %w", err))
	}

	return PersistanceLayer{
		db:                  db,
		owner:               ownerstorage.NewOwnerPersistence(db),
		vehicle:             vehiclestorage.NewVehiclePersistence(db),
		telegramGroup:       telegramGroupStorage.NewGroupRepository(db),
		telegramMapping:     telegramGroupStorage.NewMappingRepository(db),
		auth:                authstorage.NewAuthRepository(db),
		tokenProvider:       tokenProvider,
		telegramMessagePort: telegramMessagePort,
		tracker:             tracker_persistance,
	}
}

func (p PersistanceLayer) Close() {
	if p.db != nil {
		p.db.Close()
	}
}
