package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/GoEnterpricePlatform/goEP-core/addons/calendar/domain"
	"github.com/GoEnterpricePlatform/goEP-core/addons/calendar/port"
)

var (
	ErrInvalidEvent = errors.New("invalid calendar event")
	ErrInvalidRule  = errors.New("invalid event recurrence")
)

type EventService struct{ repo port.EventRepository }

func NewEventService(repo port.EventRepository) *EventService { return &EventService{repo: repo} }

func (s *EventService) List(ctx context.Context, calendarID string) ([]domain.Event, error) {
	return s.repo.ListEvents(ctx, strings.TrimSpace(calendarID))
}

func (s *EventService) Get(ctx context.Context, id string) (domain.Event, error) {
	if strings.TrimSpace(id) == "" {
		return domain.Event{}, ErrNotFound
	}
	return s.repo.GetEvent(ctx, id)
}

func (s *EventService) Create(ctx context.Context, event domain.Event) (domain.Event, error) {
	if err := validateEvent(&event); err != nil {
		return domain.Event{}, err
	}
	if err := s.repo.CreateEvent(ctx, &event); err != nil {
		return domain.Event{}, fmt.Errorf("create event: %w", err)
	}
	return event, nil
}

func (s *EventService) Update(ctx context.Context, event domain.Event) (domain.Event, error) {
	if strings.TrimSpace(event.ID) == "" {
		return domain.Event{}, ErrNotFound
	}
	if err := validateEvent(&event); err != nil {
		return domain.Event{}, err
	}
	if err := s.repo.UpdateEvent(ctx, &event); err != nil {
		return domain.Event{}, fmt.Errorf("update event: %w", err)
	}
	return event, nil
}

func (s *EventService) Delete(ctx context.Context, id string) error {
	if strings.TrimSpace(id) == "" {
		return ErrNotFound
	}
	return s.repo.DeleteEvent(ctx, id)
}

func validateEvent(event *domain.Event) error {
	event.Title = strings.TrimSpace(event.Title)
	event.Description = strings.TrimSpace(event.Description)
	event.Location = strings.TrimSpace(event.Location)
	event.CalendarID = strings.TrimSpace(event.CalendarID)
	if event.Title == "" || len([]rune(event.Title)) > 200 || len([]rune(event.Description)) > 4000 || len([]rune(event.Location)) > 300 || event.CalendarID == "" {
		return fmt.Errorf("%w: check the required title and field lengths", ErrInvalidEvent)
	}
	if event.StartAt.IsZero() || event.EndAt.IsZero() || !event.EndAt.After(event.StartAt) {
		return fmt.Errorf("%w: end must be after start", ErrInvalidEvent)
	}
	if event.TimeZone == "" {
		event.TimeZone = "UTC"
	}
	if _, err := time.LoadLocation(event.TimeZone); err != nil {
		return fmt.Errorf("%w: invalid time zone", ErrInvalidEvent)
	}
	if err := validateRecurrence(&event.Recurrence); err != nil {
		return err
	}
	if event.Recurrence.EndType == "until" {
		location, _ := time.LoadLocation(event.TimeZone)
		until, _ := time.ParseInLocation("2006-01-02", event.Recurrence.Until, location)
		startDate := time.Date(event.StartAt.In(location).Year(), event.StartAt.In(location).Month(), event.StartAt.In(location).Day(), 0, 0, 0, 0, location)
		if until.Before(startDate) {
			return fmt.Errorf("%w: recurrence must end on or after it starts", ErrInvalidRule)
		}
	}
	return nil
}

func validateRecurrence(rule *domain.Recurrence) error {
	if rule.Frequency == "" || rule.Frequency == "none" {
		*rule = domain.Recurrence{Frequency: "none"}
		return nil
	}
	freq := rule.Frequency
	if freq == "custom" {
		freq = rule.Unit
	}
	switch freq {
	case "daily", "weekly", "monthly", "yearly":
	default:
		return fmt.Errorf("%w: unsupported frequency", ErrInvalidRule)
	}
	if rule.Interval < 1 || rule.Interval > 365 {
		return fmt.Errorf("%w: interval must be between 1 and 365", ErrInvalidRule)
	}
	seen := map[int]bool{}
	for _, day := range rule.Weekdays {
		if day < 0 || day > 6 || seen[day] {
			return fmt.Errorf("%w: choose valid, unique weekdays", ErrInvalidRule)
		}
		seen[day] = true
	}
	if freq == "weekly" && len(rule.Weekdays) == 0 {
		return fmt.Errorf("%w: choose at least one weekday", ErrInvalidRule)
	}
	if rule.Position != 0 && (freq != "monthly" || len(rule.Weekdays) != 1 || (rule.Position < -1 || rule.Position > 5)) {
		return fmt.Errorf("%w: a monthly ordinal needs one weekday and a valid position", ErrInvalidRule)
	}
	switch rule.EndType {
	case "", "never":
		rule.EndType = "never"
		rule.Until, rule.Count = "", 0
	case "until":
		if _, err := time.Parse("2006-01-02", rule.Until); err != nil {
			return fmt.Errorf("%w: choose a valid end date", ErrInvalidRule)
		}
		rule.Count = 0
	case "count":
		if rule.Count < 1 || rule.Count > 1000 {
			return fmt.Errorf("%w: occurrence count must be between 1 and 1000", ErrInvalidRule)
		}
		rule.Until = ""
	default:
		return fmt.Errorf("%w: invalid recurrence ending", ErrInvalidRule)
	}
	if rule.Frequency != "custom" {
		rule.Unit = ""
	}
	if _, err := json.Marshal(rule); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidRule, err)
	}
	return nil
}
