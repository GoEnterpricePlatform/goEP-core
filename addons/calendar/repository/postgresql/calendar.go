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
	rows, err := r.pool.Query(ctx, `SELECT id::text,name,description,color,created_at,updated_at FROM tb_calendar ORDER BY created_at,id`)
	if err != nil {
		return nil, fmt.Errorf("list calendars: %w", err)
	}
	defer rows.Close()
	calendars := make([]domain.Calendar, 0)
	for rows.Next() {
		var calendar domain.Calendar
		if err := rows.Scan(&calendar.ID, &calendar.Name, &calendar.Description, &calendar.Color, &calendar.CreatedAt, &calendar.UpdatedAt); err != nil {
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
	err = r.pool.QueryRow(ctx, `SELECT id::text,name,description,color,created_at,updated_at FROM tb_calendar WHERE id=$1`, id).Scan(&calendar.ID, &calendar.Name, &calendar.Description, &calendar.Color, &calendar.CreatedAt, &calendar.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Calendar{}, service.ErrNotFound
	}
	if err != nil {
		return domain.Calendar{}, fmt.Errorf("get calendar: %w", err)
	}
	return calendar, nil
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
