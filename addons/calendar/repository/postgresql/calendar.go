package postgresql

import (
	"context"
	"errors"
	"fmt"

	"github.com/GoEnterpricePlatform/goEP-core/addons/calendar/domain"
	"github.com/GoEnterpricePlatform/goEP-core/addons/calendar/service"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct{ pool *pgxpool.Pool }

func New(pool *pgxpool.Pool) *Repository { return &Repository{pool: pool} }

func (r *Repository) List(ctx context.Context) ([]domain.Calendar, error) {
	rows, err := r.pool.Query(ctx, `SELECT c.id::text,c.name,c.description,c.color,c.created_at,c.updated_at,c.visibility_restricted,COALESCE(array_agg(a.role_id::text) FILTER (WHERE a.role_id IS NOT NULL),ARRAY[]::text[]) FROM tb_calendar c LEFT JOIN tb_calendar_role_access a ON a.calendar_id=c.id GROUP BY c.id ORDER BY c.created_at,c.id`)
	if err != nil {
		return nil, fmt.Errorf("list calendars: %w", err)
	}
	defer rows.Close()
	calendars := make([]domain.Calendar, 0)
	for rows.Next() {
		var calendar domain.Calendar
		if err := rows.Scan(&calendar.ID, &calendar.Name, &calendar.Description, &calendar.Color, &calendar.CreatedAt, &calendar.UpdatedAt, &calendar.VisibilityRestricted, &calendar.VisibilityRoleIDs); err != nil {
			return nil, fmt.Errorf("scan calendar: %w", err)
		}
		calendars = append(calendars, calendar)
	}
	return calendars, rows.Err()
}

func (r *Repository) Get(ctx context.Context, rawID string) (domain.Calendar, error) {
	id, err := uuid.Parse(rawID)
	if err != nil {
		return domain.Calendar{}, service.ErrNotFound
	}
	var calendar domain.Calendar
	err = r.pool.QueryRow(ctx, `SELECT c.id::text,c.name,c.description,c.color,c.created_at,c.updated_at,c.visibility_restricted,COALESCE(array_agg(a.role_id::text) FILTER (WHERE a.role_id IS NOT NULL),ARRAY[]::text[]) FROM tb_calendar c LEFT JOIN tb_calendar_role_access a ON a.calendar_id=c.id WHERE c.id=$1 GROUP BY c.id`, id).Scan(&calendar.ID, &calendar.Name, &calendar.Description, &calendar.Color, &calendar.CreatedAt, &calendar.UpdatedAt, &calendar.VisibilityRestricted, &calendar.VisibilityRoleIDs)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Calendar{}, service.ErrNotFound
	}
	if err != nil {
		return domain.Calendar{}, fmt.Errorf("get calendar: %w", err)
	}
	return calendar, nil
}

func (r *Repository) SetVisibilityRoles(ctx context.Context, rawID string, restricted bool, roleIDs []string) error {
	id, err := uuid.Parse(rawID)
	if err != nil {
		return service.ErrNotFound
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin calendar visibility update: %w", err)
	}
	defer tx.Rollback(ctx)
	result, err := tx.Exec(ctx, `UPDATE tb_calendar SET visibility_restricted=$2,updated_at=NOW() WHERE id=$1`, id, restricted)
	if err != nil {
		return fmt.Errorf("update calendar visibility: %w", err)
	}
	if result.RowsAffected() == 0 {
		return service.ErrNotFound
	}
	if _, err := tx.Exec(ctx, `DELETE FROM tb_calendar_role_access WHERE calendar_id=$1`, id); err != nil {
		return fmt.Errorf("clear calendar role access: %w", err)
	}
	seen := make(map[uuid.UUID]bool, len(roleIDs))
	for _, rawRoleID := range roleIDs {
		roleID, parseErr := uuid.Parse(rawRoleID)
		if parseErr != nil {
			return fmt.Errorf("invalid role ID: %w", parseErr)
		}
		if seen[roleID] {
			continue
		}
		seen[roleID] = true
		if _, err := tx.Exec(ctx, `INSERT INTO tb_calendar_role_access(calendar_id,role_id) VALUES($1,$2)`, id, roleID); err != nil {
			return fmt.Errorf("assign calendar role access: %w", err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit calendar visibility update: %w", err)
	}
	return nil
}

func (r *Repository) Create(ctx context.Context, calendar *domain.Calendar) error {
	id := uuid.New()
	err := r.pool.QueryRow(ctx, `INSERT INTO tb_calendar(id,name,description,color) VALUES($1,$2,$3,$4) RETURNING created_at,updated_at`, id, calendar.Name, calendar.Description, calendar.Color).Scan(&calendar.CreatedAt, &calendar.UpdatedAt)
	if err != nil {
		return fmt.Errorf("insert calendar: %w", err)
	}
	calendar.ID = id.String()
	return nil
}

func (r *Repository) Update(ctx context.Context, calendar *domain.Calendar) error {
	id, err := uuid.Parse(calendar.ID)
	if err != nil {
		return service.ErrNotFound
	}
	err = r.pool.QueryRow(ctx, `UPDATE tb_calendar SET name=$2,description=$3,color=$4,updated_at=NOW() WHERE id=$1 RETURNING created_at,updated_at`, id, calendar.Name, calendar.Description, calendar.Color).Scan(&calendar.CreatedAt, &calendar.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return service.ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("update calendar: %w", err)
	}
	return nil
}

func (r *Repository) Delete(ctx context.Context, rawID string) error {
	id, err := uuid.Parse(rawID)
	if err != nil {
		return service.ErrNotFound
	}
	result, err := r.pool.Exec(ctx, `DELETE FROM tb_calendar WHERE id=$1`, id)
	if err != nil {
		return fmt.Errorf("delete calendar: %w", err)
	}
	if result.RowsAffected() == 0 {
		return service.ErrNotFound
	}
	return nil
}
