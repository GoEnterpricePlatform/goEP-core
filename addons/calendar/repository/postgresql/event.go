package postgresql

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/GoEnterpricePlatform/goEP-core/addons/calendar/domain"
	"github.com/GoEnterpricePlatform/goEP-core/addons/calendar/service"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (r *Repository) ListEvents(ctx context.Context, calendarID string) ([]domain.Event, error) {
	id, err := uuid.Parse(calendarID)
	if err != nil {
		return nil, service.ErrNotFound
	}
	rows, err := r.pool.Query(ctx, `SELECT id::text,calendar_id::text,title,description,location,starts_at,ends_at,all_day,timezone,recurrence,created_at,updated_at FROM tb_calendar_event WHERE calendar_id=$1 ORDER BY starts_at,id`, id)
	if err != nil {
		return nil, fmt.Errorf("list calendar events: %w", err)
	}
	defer rows.Close()
	events := make([]domain.Event, 0)
	for rows.Next() {
		var event domain.Event
		var recurrence []byte
		if err := rows.Scan(&event.ID, &event.CalendarID, &event.Title, &event.Description, &event.Location, &event.StartAt, &event.EndAt, &event.AllDay, &event.TimeZone, &recurrence, &event.CreatedAt, &event.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan calendar event: %w", err)
		}
		if err := json.Unmarshal(recurrence, &event.Recurrence); err != nil {
			return nil, fmt.Errorf("decode event recurrence: %w", err)
		}
		events = append(events, event)
	}
	return events, rows.Err()
}

func (r *Repository) GetEvent(ctx context.Context, rawID string) (domain.Event, error) {
	id, err := uuid.Parse(rawID)
	if err != nil {
		return domain.Event{}, service.ErrNotFound
	}
	var event domain.Event
	var recurrence []byte
	err = r.pool.QueryRow(ctx, `SELECT id::text,calendar_id::text,title,description,location,starts_at,ends_at,all_day,timezone,recurrence,created_at,updated_at FROM tb_calendar_event WHERE id=$1`, id).Scan(&event.ID, &event.CalendarID, &event.Title, &event.Description, &event.Location, &event.StartAt, &event.EndAt, &event.AllDay, &event.TimeZone, &recurrence, &event.CreatedAt, &event.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Event{}, service.ErrNotFound
	}
	if err != nil {
		return domain.Event{}, fmt.Errorf("get calendar event: %w", err)
	}
	if err := json.Unmarshal(recurrence, &event.Recurrence); err != nil {
		return domain.Event{}, fmt.Errorf("decode event recurrence: %w", err)
	}
	return event, nil
}

func (r *Repository) CreateEvent(ctx context.Context, event *domain.Event) error {
	id := uuid.New()
	recurrence, err := json.Marshal(event.Recurrence)
	if err != nil {
		return fmt.Errorf("encode event recurrence: %w", err)
	}
	err = r.pool.QueryRow(ctx, `INSERT INTO tb_calendar_event(id,calendar_id,title,description,location,starts_at,ends_at,all_day,timezone,recurrence) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10) RETURNING created_at,updated_at`, id, event.CalendarID, event.Title, event.Description, event.Location, event.StartAt, event.EndAt, event.AllDay, event.TimeZone, recurrence).Scan(&event.CreatedAt, &event.UpdatedAt)
	if err != nil {
		return fmt.Errorf("insert calendar event: %w", err)
	}
	event.ID = id.String()
	return nil
}

func (r *Repository) UpdateEvent(ctx context.Context, event *domain.Event) error {
	id, err := uuid.Parse(event.ID)
	if err != nil {
		return service.ErrNotFound
	}
	recurrence, err := json.Marshal(event.Recurrence)
	if err != nil {
		return fmt.Errorf("encode event recurrence: %w", err)
	}
	err = r.pool.QueryRow(ctx, `UPDATE tb_calendar_event SET calendar_id=$2,title=$3,description=$4,location=$5,starts_at=$6,ends_at=$7,all_day=$8,timezone=$9,recurrence=$10,updated_at=NOW() WHERE id=$1 RETURNING created_at,updated_at`, id, event.CalendarID, event.Title, event.Description, event.Location, event.StartAt, event.EndAt, event.AllDay, event.TimeZone, recurrence).Scan(&event.CreatedAt, &event.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return service.ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("update calendar event: %w", err)
	}
	return nil
}

func (r *Repository) DeleteEvent(ctx context.Context, rawID string) error {
	id, err := uuid.Parse(rawID)
	if err != nil {
		return service.ErrNotFound
	}
	result, err := r.pool.Exec(ctx, `DELETE FROM tb_calendar_event WHERE id=$1`, id)
	if err != nil {
		return fmt.Errorf("delete calendar event: %w", err)
	}
	if result.RowsAffected() == 0 {
		return service.ErrNotFound
	}
	return nil
}
