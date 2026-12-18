package telegram_group

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	telegramrepo "ST/interface/persistance/telegram_group"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
     constants "ST/constants"
)

type GroupRepository struct {
	db *pgxpool.Pool
}

var _ telegramrepo.TgGroupRepository = (*GroupRepository)(nil)

func NewGroupRepository(db *pgxpool.Pool) *GroupRepository {
	return &GroupRepository{db: db}
}

// CreateGroup creates a Telegram group.
func (r *GroupRepository) RegisterGroup(
	ctx context.Context,
	chatID int64,
	groupName string,
) error {
	query := `
        INSERT INTO public.telegram_groups (
            telegram_chat_id,
            group_name
        )
        VALUES ($1, $2)
    `

	_, err := r.db.Exec(
		ctx,
		query,
		chatID,
		strings.TrimSpace(groupName),
	)
	if err != nil {
		return fmt.Errorf("create Telegram group: %w", err)
	}

	return nil
}

// UpdateGroup updates the Telegram group name.
func (r *GroupRepository) UpdateGroup(
	ctx context.Context,
	groupID int64,
	groupName string,
) error {
	query := `
        UPDATE public.telegram_groups
        SET
            group_name = $1,
            updated_at = NOW()
        WHERE id = $2
    `

	result, err := r.db.Exec(
		ctx,
		query,
		strings.TrimSpace(groupName),
		groupID,
	)
	if err != nil {
		return fmt.Errorf("update Telegram group: %w", err)
	}

	return checkRowsAffected(result, "Telegram group")
}

// GetGroupByID retrieves a Telegram group by internal ID.
func (r *GroupRepository) GetGroupByID(
	ctx context.Context,
	groupID int64,
) (*telegramrepo.Group, error) {
	query := `
        SELECT
            id,
            telegram_chat_id,
            group_name,
            is_active,
            created_at,
            updated_at
        FROM public.telegram_groups
        WHERE id = $1
    `

	var group telegramrepo.Group

	err := r.db.QueryRow(
		ctx,
		query,
		groupID,
	).Scan(
		&group.ID,
		&group.TelegramChatID,
		&group.GroupName,
		&group.IsActive,
		&group.CreatedAt,
		&group.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("Telegram group not found: %w", err)
		}

		return nil, fmt.Errorf("get Telegram group: %w", err)
	}

	return &group, nil
}

// ListGroups retrieves Telegram groups with search,
// status filtering and pagination.
// func (r *GroupRepository) ListGroups(
// 	ctx context.Context,
// 	filter constants.FilterParam,
// ) ([]telegramrepo.Group, int64, error) {
// 	search := strings.TrimSpace(filter.Search)

// 	query := `
//         SELECT
//             id,
//             telegram_chat_id,
//             group_name,
//             is_active,
//             created_at,
//             updated_at
//         FROM public.telegram_groups
//         WHERE
//             (
//                 $1 = ''
//                 OR group_name ILIKE '%' || $1 || '%'
//                 OR telegram_chat_id::TEXT ILIKE '%' || $1 || '%'
//             )
//             AND ($2::BOOLEAN IS NULL OR is_active = $2)
//         ORDER BY created_at DESC, id DESC
//         LIMIT $3 OFFSET $4
//     `

// 	rows, err := r.db.Query(
// 		ctx,
// 		query,
// 		search,
// 		filter.Status,
// 		filter.Limit,
// 		filter.Offset,
// 	)
// 	if err != nil {
// 		return nil, 0, fmt.Errorf("list Telegram groups: %w", err)
// 	}
// 	defer rows.Close()

// 	groups := make([]telegramrepo.Group, 0)

// 	for rows.Next() {
// 		var group telegramrepo.Group

// 		if err := rows.Scan(
// 			&group.ID,
// 			&group.TelegramChatID,
// 			&group.GroupName,
// 			&group.IsActive,
// 			&group.CreatedAt,
// 			&group.UpdatedAt,
// 		); err != nil {
// 			return nil, 0, fmt.Errorf("scan Telegram group: %w", err)
// 		}

// 		groups = append(groups, group)
// 	}

// 	if err := rows.Err(); err != nil {
// 		return nil, 0, fmt.Errorf("iterate Telegram groups: %w", err)
// 	}

// 	countQuery := `
//         SELECT COUNT(*)
//         FROM public.telegram_groups
//         WHERE
//             (
//                 $1 = ''
//                 OR group_name ILIKE '%' || $1 || '%'
//                 OR telegram_chat_id::TEXT ILIKE '%' || $1 || '%'
//             )
//             AND ($2::BOOLEAN IS NULL OR is_active = $2)
//     `

// 	var total int64

// 	err = r.db.QueryRow(
// 		ctx,
// 		countQuery,
// 		search,
// 		filter.Status,
// 	).Scan(&total)

// 	if err != nil {
// 		return nil, 0, fmt.Errorf("count Telegram groups: %w", err)
// 	}

// 	return groups, total, nil
// }

func (r *GroupRepository) ListGroups(
	ctx context.Context,
	filter constants.FilterParam,
) ([]telegramrepo.Group, int64, error) {
	search := strings.TrimSpace(filter.Search)
	isActive := parseActiveFilter(filter.Filter)

	limit := filter.PerPage
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	page := filter.Page
	if page <= 0 {
		page = 1
	}
	offset := (page - 1) * limit

	const whereClause = `
		WHERE
			(
				$1 = ''
				OR group_name ILIKE '%' || $1 || '%'
				OR telegram_chat_id::TEXT ILIKE '%' || $1 || '%'
			)
			AND ($2::BOOLEAN IS NULL OR is_active = $2)
	`

	query := `
		SELECT
			id,
			telegram_chat_id,
			group_name,
			is_active,
			created_at,
			updated_at
		FROM public.telegram_groups
	` + whereClause + `
		ORDER BY created_at DESC, id DESC
		LIMIT $3 OFFSET $4
	`

	rows, err := r.db.Query(ctx, query, search, isActive, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list Telegram groups: %w", err)
	}
	defer rows.Close()

	groups := make([]telegramrepo.Group, 0)
	for rows.Next() {
		var group telegramrepo.Group
		if err := rows.Scan(
			&group.ID,
			&group.TelegramChatID,
			&group.GroupName,
			&group.IsActive,
			&group.CreatedAt,
			&group.UpdatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("scan Telegram group: %w", err)
		}
		groups = append(groups, group)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate Telegram groups: %w", err)
	}

	countQuery := `SELECT COUNT(*) FROM public.telegram_groups ` + whereClause

	var total int64
	if err := r.db.QueryRow(ctx, countQuery, search, isActive).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count Telegram groups: %w", err)
	}

	return groups, total, nil
}

// DeleteGroup deletes a Telegram group.
func (r *GroupRepository) DeleteGroup(
	ctx context.Context,
	groupID int64,
) error {
	query := `
        DELETE FROM public.telegram_groups
        WHERE id = $1
    `

	result, err := r.db.Exec(ctx, query, groupID)
	if err != nil {
		return fmt.Errorf("delete Telegram group: %w", err)
	}

	return checkRowsAffected(result, "Telegram group")
}

// SetGroupStatus enables or disables a Telegram group.
func (r *GroupRepository) SetGroupStatus(
	ctx context.Context,
	groupID int64,
	isActive bool,
) error {
	query := `
        UPDATE public.telegram_groups
        SET
            is_active = $1,
            updated_at = NOW()
        WHERE id = $2
    `

	result, err := r.db.Exec(
		ctx,
		query,
		isActive,
		groupID,
	)
	if err != nil {
		return fmt.Errorf("update Telegram group status: %w", err)
	}

	return checkRowsAffected(result, "Telegram group")
}

func checkRowsAffected(
	result pgconn.CommandTag,
	resource string,
) error {
	if result.RowsAffected() == 0 {
		return fmt.Errorf("%s not found", resource)
	}

	return nil
}

func parseActiveFilter(filters map[string]interface{}) *bool {
	if len(filters) == 0 {
		return nil
	}

	for _, key := range []string{"is_active", "isActive", "status"} {
		val, ok := filters[key]
		if !ok || val == nil {
			continue
		}

		switch v := val.(type) {
		case bool:
			return &v
		case *bool:
			return v
		case string:
			switch strings.ToLower(strings.TrimSpace(v)) {
			case "true", "active", "enabled", "1":
				b := true
				return &b
			case "false", "inactive", "disabled", "0":
				b := false
				return &b
			}
		}
	}

	return nil
}
