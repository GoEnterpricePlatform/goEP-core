package service

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/GoEnterpricePlatform/goEP-core/addons/calendar/domain"
	"github.com/GoEnterpricePlatform/goEP-core/addons/calendar/port"
)

var (
	ErrNotFound        = errors.New("calendar not found")
	ErrInvalidCalendar = errors.New("invalid calendar")
	colorPattern       = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
)

type Service struct{ repo port.CalendarRepository }

func New(repo port.CalendarRepository) *Service { return &Service{repo: repo} }

func (s *Service) List(ctx context.Context) ([]domain.Calendar, error) { return s.repo.List(ctx) }

func (s *Service) Get(ctx context.Context, id string) (domain.Calendar, error) {
	if strings.TrimSpace(id) == "" {
		return domain.Calendar{}, ErrNotFound
	}
	return s.repo.Get(ctx, id)
}

func (s *Service) Create(ctx context.Context, calendar domain.Calendar) (domain.Calendar, error) {
	if err := validate(&calendar); err != nil {
		return domain.Calendar{}, err
	}
	if err := s.repo.Create(ctx, &calendar); err != nil {
		return domain.Calendar{}, fmt.Errorf("create calendar: %w", err)
	}
	return calendar, nil
}

func (s *Service) Update(ctx context.Context, calendar domain.Calendar) (domain.Calendar, error) {
	if strings.TrimSpace(calendar.ID) == "" {
		return domain.Calendar{}, ErrNotFound
	}
	if err := validate(&calendar); err != nil {
		return domain.Calendar{}, err
	}
	if err := s.repo.Update(ctx, &calendar); err != nil {
		return domain.Calendar{}, fmt.Errorf("update calendar: %w", err)
	}
	return calendar, nil
}

func (s *Service) Delete(ctx context.Context, id string) error {
	if strings.TrimSpace(id) == "" {
		return ErrNotFound
	}
	return s.repo.Delete(ctx, id)
}

func (s *Service) SetVisibilityRoles(ctx context.Context, id string, restricted bool, roleIDs []string) error {
	if strings.TrimSpace(id) == "" {
		return ErrNotFound
	}
	return s.repo.SetVisibilityRoles(ctx, id, restricted, roleIDs)
}

func validate(calendar *domain.Calendar) error {
	calendar.Name = strings.TrimSpace(calendar.Name)
	calendar.Description = strings.TrimSpace(calendar.Description)
	calendar.Color = strings.TrimSpace(calendar.Color)
	if calendar.Name == "" || len([]rune(calendar.Name)) > 100 {
		return fmt.Errorf("%w: name is required and must be at most 100 characters", ErrInvalidCalendar)
	}
	if len([]rune(calendar.Description)) > 500 {
		return fmt.Errorf("%w: description must be at most 500 characters", ErrInvalidCalendar)
	}
	if calendar.Color == "" {
		calendar.Color = "#4f46e5"
	}
	if !colorPattern.MatchString(calendar.Color) {
		return fmt.Errorf("%w: color must be a six-digit hex value", ErrInvalidCalendar)
	}
	calendar.Color = strings.ToLower(calendar.Color)
	return nil
}
