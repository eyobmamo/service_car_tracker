package initiater

import (
	"context"
	"fmt"

	ownerport "ST/interface/persistance"
	telegramPersistancePort "ST/interface/persistance/telegram_group"
	vehicleport "ST/interface/persistance/vehicle"
	ownerstorage "ST/persistance/owner"
	telegramGroupStorage "ST/persistance/telegram"
	vehiclestorage "ST/persistance/vehicle"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PersistanceLayer struct {
	db            *pgxpool.Pool
	owner         ownerport.OwnerPersistence
	vehicle       vehicleport.VehiclePersistence
	telegramGroup telegramPersistancePort.GroupRepository
}

func InitPersistanceLayer(ctx context.Context) (PersistanceLayer, error) {
	db, err := NewPostgresPool(ctx)
	if err != nil {
		return PersistanceLayer{}, fmt.Errorf("initialize persistence layer: %w", err)
	}

	return newPersistanceLayer(db), nil
}

func InitPersistanceLayerWithURL(ctx context.Context, databaseURL string) (PersistanceLayer, error) {
	db, err := newPostgresPool(ctx, databaseURL)
	if err != nil {
		return PersistanceLayer{}, fmt.Errorf("initialize persistence layer: %w", err)
	}

	return newPersistanceLayer(db), nil
}

func newPersistanceLayer(db *pgxpool.Pool) PersistanceLayer {
	return PersistanceLayer{
		db:            db,
		owner:         ownerstorage.NewOwnerPersistence(db),
		vehicle:       vehiclestorage.NewVehiclePersistence(db),
		telegramGroup: telegramGroupStorage.NewTelegramGroupRepo(db),
	}
}

func (p PersistanceLayer) Close() {
	if p.db != nil {
		p.db.Close()
	}
}
