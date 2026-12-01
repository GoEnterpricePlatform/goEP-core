package port

import (
	"context"

	"github.com/GoEnterpricePlatform/goEP-core/addons/calendar/domain"
)

type CalendarRepository interface {
	List(context.Context) ([]domain.Calendar, error)
	Get(context.Context, string) (domain.Calendar, error)
	Create(context.Context, *domain.Calendar) error
	Update(context.Context, *domain.Calendar) error
	Delete(context.Context, string) error
	SetVisibilityRoles(context.Context, string, bool, []string) error
}

type CalendarService interface {
	List(context.Context) ([]domain.Calendar, error)
	Get(context.Context, string) (domain.Calendar, error)
	Create(context.Context, domain.Calendar) (domain.Calendar, error)
	Update(context.Context, domain.Calendar) (domain.Calendar, error)
	Delete(context.Context, string) error
	SetVisibilityRoles(context.Context, string, bool, []string) error
}

type EventRepository interface {
	ListEvents(context.Context, string) ([]domain.Event, error)
	GetEvent(context.Context, string) (domain.Event, error)
	CreateEvent(context.Context, *domain.Event) error
	UpdateEvent(context.Context, *domain.Event) error
	DeleteEvent(context.Context, string) error
}

type EventService interface {
	List(context.Context, string) ([]domain.Event, error)
	Get(context.Context, string) (domain.Event, error)
	Create(context.Context, domain.Event) (domain.Event, error)
	Update(context.Context, domain.Event) (domain.Event, error)
	Delete(context.Context, string) error
}
