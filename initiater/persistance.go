package initiater

import (
	"context"
	"fmt"

	ownerport "ST/interface/persistance"
	authport "ST/interface/persistance/auth"
	telegramPersistancePort "ST/interface/persistance/telegram_group"
	vehicleport "ST/interface/persistance/vehicle"
	authstorage "ST/persistance/auth"
	ownerstorage "ST/persistance/owner"
	telegramGroupStorage "ST/persistance/telegram"
	vehiclestorage "ST/persistance/vehicle"
	token_provider "ST/platform/telegram/token_related"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PersistanceLayer struct {
	db            *pgxpool.Pool
	owner         ownerport.OwnerPersistence
	vehicle       vehicleport.VehiclePersistence
	telegramGroup telegramPersistancePort.GroupRepository
	auth          authport.AuthRepository
	tokenProvider authport.TokenProvider
}

func InitPersistanceLayer(ctx context.Context, tokenProviderConfig token_provider.TokenSecret) (PersistanceLayer, error) {
	db, err := NewPostgresPool(ctx)
	if err != nil {
		return PersistanceLayer{}, fmt.Errorf("initialize persistence layer: %w", err)
	}
	return newPersistanceLayer(db, tokenProviderConfig), nil
}

func InitPersistanceLayerWithURL(ctx context.Context, databaseURL string, tokenProviderConfig token_provider.TokenSecret) (PersistanceLayer, error) {
	db, err := newPostgresPool(ctx, databaseURL)
	if err != nil {
		return PersistanceLayer{}, fmt.Errorf("initialize persistence layer: %w", err)
	}

	return newPersistanceLayer(db, tokenProviderConfig), nil
}

func newPersistanceLayer(db *pgxpool.Pool, tokenProviderConfig token_provider.TokenSecret) PersistanceLayer {
	tokenProvider, err := token_provider.NewTokenProvider(tokenProviderConfig)
	if err != nil {
		panic(fmt.Errorf("failed to create token provider: %w", err))
	}
	return PersistanceLayer{
		db:            db,
		owner:         ownerstorage.NewOwnerPersistence(db),
		vehicle:       vehiclestorage.NewVehiclePersistence(db),
		telegramGroup: telegramGroupStorage.NewTelegramGroupRepo(db),
		auth:          authstorage.NewAuthRepository(db),
		tokenProvider: tokenProvider,
	}
}

func (p PersistanceLayer) Close() {
	if p.db != nil {
		p.db.Close()
	}
}
