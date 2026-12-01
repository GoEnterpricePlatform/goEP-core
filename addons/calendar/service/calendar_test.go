package service

import (
	"context"
	"testing"

	"github.com/GoEnterpricePlatform/goEP-core/addons/calendar/domain"
)

type memoryRepository struct{ saved domain.Calendar }

func (r *memoryRepository) List(context.Context) ([]domain.Calendar, error) { return nil, nil }
func (r *memoryRepository) Get(context.Context, string) (domain.Calendar, error) {
	return domain.Calendar{}, nil
}
func (r *memoryRepository) Create(_ context.Context, calendar *domain.Calendar) error {
	calendar.ID = "calendar-id"
	r.saved = *calendar
	return nil
}
func (r *memoryRepository) Update(context.Context, *domain.Calendar) error { return nil }
func (r *memoryRepository) Delete(context.Context, string) error           { return nil }
func (r *memoryRepository) SetVisibilityRoles(context.Context, string, bool, []string) error {
	return nil
}

func TestCreateNormalizesCalendarAndUsesDefaultColor(t *testing.T) {
	repo := &memoryRepository{}
	calendar, err := New(repo).Create(context.Background(), domain.Calendar{Name: "  Equipo  ", Description: "  Reuniones  "})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if calendar.Name != "Equipo" || calendar.Description != "Reuniones" {
		t.Fatalf("unexpected normalized calendar: %#v", calendar)
	}
	if calendar.Color != "#4f46e5" {
		t.Fatalf("default color = %q", calendar.Color)
	}
	if repo.saved.ID != "calendar-id" {
		t.Fatalf("repository did not assign ID: %#v", repo.saved)
	}
}

func TestCreateRejectsInvalidNameAndColor(t *testing.T) {
	for _, calendar := range []domain.Calendar{{Name: " "}, {Name: "Plan", Color: "blue"}} {
		_, err := New(&memoryRepository{}).Create(context.Background(), calendar)
		if err == nil {
			t.Fatalf("Create(%#v) expected validation error", calendar)
		}
	}
}
