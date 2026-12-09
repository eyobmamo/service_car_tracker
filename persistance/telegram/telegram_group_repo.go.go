package persistance

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	repositoryport "ST/interface/persistance/telegram_group"
	telegramservice "ST/interface/service/telegram"
)

type TelegramGroupRepo struct {
	db *pgxpool.Pool
}

var _ repositoryport.GroupRepository = (*TelegramGroupRepo)(nil)

// NewTelegramGroupRepo creates a Telegram group repository.
func NewTelegramGroupRepo(
	db *pgxpool.Pool,
) *TelegramGroupRepo {
	if db == nil {
		return nil
	}

	return &TelegramGroupRepo{
		db: db,
	}
}

// RegisterGroup registers or updates a Telegram group
// and assigns it to a vehicle.
//
// The operation is transactional because it updates
// telegram_groups and vehicle_telegram_groups.
func (r *TelegramGroupRepo) RegisterGroup(
	ctx context.Context,
	vehicleID string,
	chatID string,
	groupName string,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	groupName = strings.TrimSpace(groupName)

	if vehicleID == "" {
		return fmt.Errorf("vehicle ID must be positive")
	}

	if chatID == "" {
		return fmt.Errorf("Telegram chat ID is required")
	}

	if groupName == "" {
		return fmt.Errorf("Telegram group name is required")
	}

	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return fmt.Errorf("begin Telegram group transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// Insert the Telegram group or update its existing record.
	var telegramGroupID int64

	err = tx.QueryRow(
		ctx,
		`
		INSERT INTO telegram_groups (
			telegram_chat_id,
			group_name,
			is_active
		)
		VALUES ($1, $2, TRUE)
		ON CONFLICT (telegram_chat_id)
		DO UPDATE SET
			group_name = EXCLUDED.group_name,
			is_active = TRUE,
			updated_at = NOW()
		RETURNING id
		`,
		chatID,
		groupName,
	).Scan(&telegramGroupID)

	if err != nil {
		return fmt.Errorf("register Telegram group: %w", err)
	}

	// Assign the Telegram group to the vehicle.
	// The vehicle_id UNIQUE constraint allows one mapping
	// per vehicle, so an existing mapping is updated.
	_, err = tx.Exec(
		ctx,
		`
		INSERT INTO vehicle_telegram_groups (
			vehicle_id,
			telegram_group_id,
			is_active
		)
		VALUES ($1, $2, TRUE)
		ON CONFLICT (vehicle_id)
		DO UPDATE SET
			telegram_group_id = EXCLUDED.telegram_group_id,
			is_active = TRUE,
			updated_at = NOW()
		`,
		vehicleID,
		telegramGroupID,
	)

	if err != nil {
		return fmt.Errorf("assign Telegram group to vehicle: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit Telegram group registration: %w", err)
	}

	return nil
}

// GetGroupByVehicleID returns the active Telegram group
// assigned to a vehicle.
func (r *TelegramGroupRepo) GetGroupByVehicleID(
	ctx context.Context,
	vehicleID string,
) (*telegramservice.Group, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if vehicleID == "" {
		return nil, fmt.Errorf("vehicle ID is required")
	}

	var (
		chatID    int64
		groupName string
	)

	err := r.db.QueryRow(
		ctx,
		`
		SELECT
			tg.telegram_chat_id,
			tg.group_name
		FROM vehicle_telegram_groups AS vtg
		JOIN telegram_groups AS tg
			ON tg.id = vtg.telegram_group_id
		WHERE vtg.vehicle_id = $1
		  AND vtg.is_active = TRUE
		  AND tg.is_active = TRUE
		`,
		vehicleID,
	).Scan(
		&chatID,
		&groupName,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, repositoryport.ErrGroupNotFound
		}

		return nil, fmt.Errorf(
			"get Telegram group for vehicle %d: %w",
			vehicleID,
			err,
		)
	}

	return &telegramservice.Group{
		VehicleID:      vehicleID,
		TelegramChatID: chatID,
		GroupName:      groupName,
	}, nil
}

// RemoveGroupByVehicleID deactivates the vehicle-to-group mapping.
// The record is retained for history.
func (r *TelegramGroupRepo) RemoveGroupByVehicleID(
	ctx context.Context,
	vehicleID string,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	if vehicleID == "" {
		return fmt.Errorf("vehicle ID must be positive")
	}

	result, err := r.db.Exec(
		ctx,
		`
		UPDATE vehicle_telegram_groups
		SET
			is_active = FALSE,
			updated_at = NOW()
		WHERE vehicle_id = $1
		  AND is_active = TRUE
		`,
		vehicleID,
	)

	if err != nil {
		return fmt.Errorf(
			"remove Telegram group mapping for vehicle %d: %w",
			vehicleID,
			err,
		)
	}

	if result.RowsAffected() == 0 {
		return repositoryport.ErrGroupNotFound
	}

	return nil
}
