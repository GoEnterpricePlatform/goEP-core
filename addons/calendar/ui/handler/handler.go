package handler

import (
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/GoEnterpricePlatform/goEP-core/addons/calendar/domain"
	"github.com/GoEnterpricePlatform/goEP-core/addons/calendar/port"
	"github.com/GoEnterpricePlatform/goEP-core/addons/calendar/service"
	"github.com/GoEnterpricePlatform/goEP-core/addons/calendar/ui/pages"
	"github.com/GoEnterpricePlatform/goEP-core/internal/shared/front/api/middlewares"
)

type Handler struct {
	Calendars  port.CalendarService
	Events     port.EventService
	MdwSrvTmpl *middlewares.MdwSrvTmpl
}

func NewHandler(calendars port.CalendarService, events port.EventService, mdwSrvTmpl *middlewares.MdwSrvTmpl) *Handler {
	return &Handler{Calendars: calendars, Events: events, MdwSrvTmpl: mdwSrvTmpl}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	if mux == nil {
		return
	}
	protect := func(next http.Handler) http.Handler {
		return h.MdwSrvTmpl.Authenticate(h.MdwSrvTmpl.RequirePermission(domain.PCalendarView, next))
	}
	mux.Handle("GET /goep-admin/modules/calendar", protect(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/v1/calendar/", http.StatusSeeOther)
	})))
	mux.HandleFunc("GET /calendar", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/v1/calendar/", http.StatusPermanentRedirect)
	})
	mux.Handle("GET /calendar/", protect(http.HandlerFunc(h.render)))
	mux.Handle("POST /calendar/create", protect(http.HandlerFunc(h.create)))
	mux.Handle("POST /calendar/update", protect(http.HandlerFunc(h.update)))
	mux.Handle("POST /calendar/delete", protect(http.HandlerFunc(h.delete)))
	mux.Handle("POST /calendar/event/create", protect(http.HandlerFunc(h.createEvent)))
	mux.Handle("POST /calendar/event/update", protect(http.HandlerFunc(h.updateEvent)))
	mux.Handle("POST /calendar/event/delete", protect(http.HandlerFunc(h.deleteEvent)))
}

func (h *Handler) render(w http.ResponseWriter, r *http.Request) {
	calendars, err := h.Calendars.List(r.Context())
	if err != nil {
		http.Error(w, "No se pudieron cargar los calendarios.", http.StatusInternalServerError)
		return
	}
	selectedID := r.URL.Query().Get("calendar")
	selectedFound := false
	for _, calendar := range calendars {
		if calendar.ID == selectedID {
			selectedFound = true
			break
		}
	}
	if !selectedFound && len(calendars) > 0 {
		selectedID = calendars[0].ID
	}
	var events []domain.Event
	if selectedID != "" {
		events, err = h.Events.List(r.Context(), selectedID)
		if err != nil {
			http.Error(w, "No se pudieron cargar los eventos.", http.StatusInternalServerError)
			return
		}
	}
	message := ""
	switch r.URL.Query().Get("error") {
	case "invalid":
		message = "Revisa el nombre y el color del calendario e inténtalo de nuevo."
	case "save":
		message = "No se pudo guardar el calendario. Inténtalo de nuevo."
	case "delete":
		message = "No se pudo eliminar el calendario. Inténtalo de nuevo."
	case "event-invalid":
		message = "Revisa los datos del evento, la hora final y la repetición."
	case "event-save":
		message = "No se pudo guardar el evento. Inténtalo de nuevo."
	case "event-delete":
		message = "No se pudo eliminar el evento. Inténtalo de nuevo."
	}
	now := time.Now()
	if zone := r.URL.Query().Get("tz"); zone != "" {
		if location, zoneErr := time.LoadLocation(zone); zoneErr == nil {
			now = now.In(location)
		}
	}
	data := pages.BuildCalendarPageWithEvents(calendars, events, selectedID, r.URL.Query().Get("view"), r.URL.Query().Get("date"), r.URL.Query().Get("dialog"), r.URL.Query().Get("event"), message, now)
	if err := pages.CalendarPage(data).Render(r.Context(), w); err != nil {
		http.Error(w, "No se pudo mostrar el calendario.", http.StatusInternalServerError)
	}
}

func (h *Handler) createEvent(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Formulario no válido.", http.StatusBadRequest)
		return
	}
	event, err := eventFromForm(r)
	if err == nil {
		_, err = h.Events.Create(r.Context(), event)
	}
	if err != nil {
		h.redirectEventError(w, r, "event-create", err)
		return
	}
	http.Redirect(w, r, eventReturnURL(r), http.StatusSeeOther)
}

func (h *Handler) updateEvent(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Formulario no válido.", http.StatusBadRequest)
		return
	}
	event, err := eventFromForm(r)
	event.ID = r.FormValue("id")
	if err == nil {
		_, err = h.Events.Update(r.Context(), event)
	}
	if err != nil {
		h.redirectEventError(w, r, "event-edit", err)
		return
	}
	http.Redirect(w, r, eventReturnURL(r), http.StatusSeeOther)
}

func (h *Handler) deleteEvent(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Formulario no válido.", http.StatusBadRequest)
		return
	}
	if err := h.Events.Delete(r.Context(), r.FormValue("id")); err != nil {
		h.redirectEventError(w, r, "event-delete", err)
		return
	}
	http.Redirect(w, r, eventReturnURL(r), http.StatusSeeOther)
}

func eventFromForm(r *http.Request) (domain.Event, error) {
	zone := strings.TrimSpace(r.FormValue("timezone"))
	if zone == "" {
		zone = "UTC"
	}
	location, err := time.LoadLocation(zone)
	if err != nil {
		return domain.Event{}, service.ErrInvalidEvent
	}
	allDay := r.FormValue("all_day") == "on"
	startDate, err := time.ParseInLocation("2006-01-02", r.FormValue("start_date"), location)
	if err != nil {
		return domain.Event{}, service.ErrInvalidEvent
	}
	endDate, err := time.ParseInLocation("2006-01-02", r.FormValue("end_date"), location)
	if err != nil {
		return domain.Event{}, service.ErrInvalidEvent
	}
	start := startDate
	end := endDate
	if !allDay {
		startTime, parseErr := time.Parse("15:04", r.FormValue("start_time"))
		if parseErr != nil {
			return domain.Event{}, service.ErrInvalidEvent
		}
		endTime, parseErr := time.Parse("15:04", r.FormValue("end_time"))
		if parseErr != nil {
			return domain.Event{}, service.ErrInvalidEvent
		}
		start = time.Date(startDate.Year(), startDate.Month(), startDate.Day(), startTime.Hour(), startTime.Minute(), 0, 0, location)
		end = time.Date(endDate.Year(), endDate.Month(), endDate.Day(), endTime.Hour(), endTime.Minute(), 0, 0, location)
	} else {
		start = time.Date(startDate.Year(), startDate.Month(), startDate.Day(), 0, 0, 0, 0, location)
		end = time.Date(endDate.Year(), endDate.Month(), endDate.Day(), 0, 0, 0, 0, location).AddDate(0, 0, 1)
	}
	recurrence := domain.Recurrence{Frequency: r.FormValue("frequency"), Unit: r.FormValue("unit"), EndType: r.FormValue("end_type"), Until: r.FormValue("until")}
	if value, parseErr := strconv.Atoi(r.FormValue("interval")); parseErr == nil {
		recurrence.Interval = value
	}
	if value, parseErr := strconv.Atoi(r.FormValue("position")); parseErr == nil {
		recurrence.Position = value
	}
	if value, parseErr := strconv.Atoi(r.FormValue("count")); parseErr == nil {
		recurrence.Count = value
	}
	for _, value := range r.Form["weekdays"] {
		if day, parseErr := strconv.Atoi(value); parseErr == nil {
			recurrence.Weekdays = append(recurrence.Weekdays, day)
		}
	}
	return domain.Event{ID: r.FormValue("id"), CalendarID: r.FormValue("calendar_id"), Title: r.FormValue("title"), Description: r.FormValue("description"), Location: r.FormValue("location"), StartAt: start, EndAt: end, AllDay: allDay, TimeZone: zone, Recurrence: recurrence}, nil
}

func eventReturnURL(r *http.Request) string {
	timezone := r.FormValue("return_tz")
	if timezone == "" {
		timezone = r.FormValue("timezone")
	}
	query := url.Values{"calendar": {r.FormValue("calendar_id")}, "view": {r.FormValue("view")}, "date": {r.FormValue("date")}, "tz": {timezone}}
	return "/v1/calendar/?" + query.Encode()
}

func (h *Handler) redirectEventError(w http.ResponseWriter, r *http.Request, dialog string, err error) {
	code := "event-save"
	if errors.Is(err, service.ErrInvalidEvent) || errors.Is(err, service.ErrInvalidRule) {
		code = "event-invalid"
	} else if dialog == "event-delete" {
		code = "event-delete"
		dialog = "event-edit"
	}
	timezone := r.FormValue("return_tz")
	if timezone == "" {
		timezone = r.FormValue("timezone")
	}
	query := url.Values{"dialog": {dialog}, "error": {code}, "calendar": {r.FormValue("calendar_id")}, "view": {r.FormValue("view")}, "date": {r.FormValue("date")}, "event": {r.FormValue("id")}, "tz": {timezone}}
	http.Redirect(w, r, "/v1/calendar/?"+query.Encode(), http.StatusSeeOther)
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Formulario no válido.", http.StatusBadRequest)
		return
	}
	calendar, err := h.Calendars.Create(r.Context(), domain.Calendar{Name: r.FormValue("name"), Description: r.FormValue("description"), Color: r.FormValue("color")})
	if err != nil {
		h.redirectError(w, r, "create", err)
		return
	}
	http.Redirect(w, r, calendarURL(calendar.ID), http.StatusSeeOther)
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Formulario no válido.", http.StatusBadRequest)
		return
	}
	calendar, err := h.Calendars.Update(r.Context(), domain.Calendar{ID: r.FormValue("id"), Name: r.FormValue("name"), Description: r.FormValue("description"), Color: r.FormValue("color")})
	if err != nil {
		h.redirectError(w, r, "edit", err)
		return
	}
	http.Redirect(w, r, calendarURL(calendar.ID), http.StatusSeeOther)
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Formulario no válido.", http.StatusBadRequest)
		return
	}
	id := strings.TrimSpace(r.FormValue("id"))
	if err := h.Calendars.Delete(r.Context(), id); err != nil {
		h.redirectError(w, r, "delete", err)
		return
	}
	calendars, err := h.Calendars.List(r.Context())
	if err != nil {
		http.Redirect(w, r, "/v1/calendar/?error=delete", http.StatusSeeOther)
		return
	}
	if len(calendars) == 0 {
		http.Redirect(w, r, "/v1/calendar/", http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, calendarURL(calendars[0].ID), http.StatusSeeOther)
}

func (h *Handler) redirectError(w http.ResponseWriter, r *http.Request, action string, err error) {
	message := "save"
	if errors.Is(err, service.ErrInvalidCalendar) {
		message = "invalid"
	}
	if action == "delete" && !errors.Is(err, service.ErrNotFound) {
		message = "delete"
	}
	query := url.Values{"dialog": {action}, "error": {message}}
	if id := r.FormValue("id"); id != "" {
		query.Set("calendar", id)
	}
	http.Redirect(w, r, "/v1/calendar/?"+query.Encode(), http.StatusSeeOther)
}

func calendarURL(id string) string {
	return "/v1/calendar/?" + url.Values{"calendar": {id}, "view": {"month"}, "date": {time.Now().Format("2006-01-02")}}.Encode()
}

func modulePage(path string) (string, string) {
	page := strings.Trim(path, "/")
	page = strings.TrimPrefix(page, "v1/")
	if page == "calendar" || page == "" {
		return "overview", "Calendar"
	}
	return "overview", "Calendar"
}
