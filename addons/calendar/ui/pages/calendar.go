package pages

import (
	"fmt"
	"net/url"
	"sort"
	"time"

	"github.com/GoEnterpricePlatform/goEP-core/addons/calendar/domain"
)

type DayCell struct {
	Date            time.Time
	Label           string
	Href            string
	CreateEventHref string
	Events          []EventOccurrence
	InPeriod        bool
	IsToday         bool
}

type EventOccurrence struct {
	domain.Event
	EditHref  string
	TimeLabel string
}

type CalendarPageData struct {
	Calendars       []domain.Calendar
	CalendarItems   []CalendarNavItem
	Selected        domain.Calendar
	HasSelected     bool
	View            string
	ViewLabel       string
	SelectedDate    time.Time
	TimeZone        string
	PeriodLabel     string
	PreviousHref    string
	NextHref        string
	TodayHref       string
	CreateHref      string
	EditHref        string
	DeleteHref      string
	CreateEventHref string
	EditingEvent    domain.Event
	HasEditingEvent bool
	Days            []DayCell
	Weekdays        []string
	MonthHref       string
	WeekHref        string
	DayHref         string
	AgendaHref      string
	Dialog          string
	ErrorMessage    string
}

type CalendarNavItem struct {
	Calendar domain.Calendar
	Href     string
	Selected bool
}

var weekdays = []string{"Lun", "Mar", "Mié", "Jue", "Vie", "Sáb", "Dom"}

func BuildCalendarPage(calendars []domain.Calendar, selectedID, view, rawDate, dialog, message string, now time.Time) CalendarPageData {
	return BuildCalendarPageWithEvents(calendars, nil, selectedID, view, rawDate, dialog, "", message, now)
}

func BuildCalendarPageWithEvents(calendars []domain.Calendar, events []domain.Event, selectedID, view, rawDate, dialog, eventID, message string, now time.Time) CalendarPageData {
	if view != "week" && view != "day" && view != "agenda" {
		view = "month"
	}
	if now.IsZero() {
		now = time.Now()
	}
	date := now
	if parsed, err := time.ParseInLocation("2006-01-02", rawDate, now.Location()); err == nil {
		date = parsed
	}
	date = time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, date.Location())
	data := CalendarPageData{Calendars: calendars, View: view, ViewLabel: viewName(view), SelectedDate: date, TimeZone: now.Location().String(), Weekdays: weekdays, Dialog: dialog, ErrorMessage: message}
	for _, calendar := range calendars {
		if calendar.ID == selectedID {
			data.Selected, data.HasSelected = calendar, true
			break
		}
	}
	if !data.HasSelected && len(calendars) > 0 {
		data.Selected, data.HasSelected = calendars[0], true
	}
	base := "/v1/calendar/"
	calendarID := ""
	if data.HasSelected {
		calendarID = data.Selected.ID
	}
	link := func(v string, d time.Time) string {
		query := url.Values{}
		if calendarID != "" {
			query.Set("calendar", calendarID)
		}
		query.Set("view", v)
		query.Set("date", d.Format("2006-01-02"))
		query.Set("tz", now.Location().String())
		return base + "?" + query.Encode()
	}
	data.TodayHref = link(view, now)
	data.MonthHref = link("month", date)
	data.WeekHref = link("week", date)
	data.DayHref = link("day", date)
	data.AgendaHref = link("agenda", date)
	data.CreateHref = base + "?" + url.Values{"dialog": {"create"}, "calendar": {calendarID}, "tz": {now.Location().String()}}.Encode()
	data.EditHref = base + "?" + url.Values{"dialog": {"edit"}, "calendar": {calendarID}, "tz": {now.Location().String()}}.Encode()
	data.DeleteHref = base + "?" + url.Values{"dialog": {"delete"}, "calendar": {calendarID}, "tz": {now.Location().String()}}.Encode()
	data.PeriodLabel, data.Days = makePeriod(view, date, now, link)
	if data.HasSelected {
		data.CreateEventHref = eventCreateLink(base, data.Selected.ID, date, view, now.Location().String())
		if dialog == "event-create" {
			data.EditingEvent = domain.Event{CalendarID: data.Selected.ID, StartAt: date.Add(9 * time.Hour), EndAt: date.Add(10 * time.Hour), Recurrence: domain.Recurrence{Frequency: "none"}}
		}
	}
	for i := range data.Days {
		data.Days[i].CreateEventHref = eventCreateLink(base, calendarID, data.Days[i].Date, view, now.Location().String())
	}
	if dialog == "event-edit" && eventID != "" {
		for _, event := range events {
			if event.ID == eventID {
				data.EditingEvent, data.HasEditingEvent = event, true
				break
			}
		}
	}
	if len(data.Days) > 0 && len(events) > 0 {
		periodStart := data.Days[0].Date
		periodEnd := data.Days[len(data.Days)-1].Date.AddDate(0, 0, 1)
		for _, event := range events {
			for _, occurrence := range domain.ExpandEvent(event, periodStart, periodEnd) {
				occurrence.StartAt = occurrence.StartAt.In(now.Location())
				occurrence.EndAt = occurrence.EndAt.In(now.Location())
				card := EventOccurrence{Event: occurrence, EditHref: eventEditLink(base, calendarID, view, date, event.ID, now.Location().String())}
				if occurrence.AllDay {
					card.TimeLabel = "Todo el día"
				} else {
					card.TimeLabel = occurrence.StartAt.Format("15:04")
				}
				for i := range data.Days {
					dayStart := data.Days[i].Date
					dayEnd := dayStart.AddDate(0, 0, 1)
					if occurrence.EndAt.After(dayStart) && occurrence.StartAt.Before(dayEnd) {
						dayCard := card
						if occurrence.StartAt.Before(dayStart) {
							dayCard.TimeLabel = "Continúa"
						}
						data.Days[i].Events = append(data.Days[i].Events, dayCard)
					}
				}
			}
		}
		for i := range data.Days {
			sort.SliceStable(data.Days[i].Events, func(a, b int) bool { return data.Days[i].Events[a].StartAt.Before(data.Days[i].Events[b].StartAt) })
		}
	}
	for _, calendar := range calendars {
		data.CalendarItems = append(data.CalendarItems, CalendarNavItem{Calendar: calendar, Href: linkForCalendar(base, calendar.ID, view, date), Selected: calendar.ID == data.Selected.ID})
	}
	step := date
	switch view {
	case "month":
		step = date.AddDate(0, -1, 0)
	case "week":
		step = date.AddDate(0, 0, -7)
	case "day":
		step = date.AddDate(0, 0, -1)
	case "agenda":
		step = date.AddDate(0, 0, -14)
	}
	data.PreviousHref = link(view, step)
	step = date
	switch view {
	case "month":
		step = date.AddDate(0, 1, 0)
	case "week":
		step = date.AddDate(0, 0, 7)
	case "day":
		step = date.AddDate(0, 0, 1)
	case "agenda":
		step = date.AddDate(0, 0, 14)
	}
	data.NextHref = link(view, step)
	return data
}

func eventCreateLink(base, calendarID string, date time.Time, view, timezone string) string {
	query := url.Values{"dialog": {"event-create"}, "date": {date.Format("2006-01-02")}, "view": {view}, "tz": {timezone}}
	if calendarID != "" {
		query.Set("calendar", calendarID)
	}
	return base + "?" + query.Encode()
}

func eventEditLink(base, calendarID, view string, date time.Time, eventID, timezone string) string {
	query := url.Values{"dialog": {"event-edit"}, "event": {eventID}, "date": {date.Format("2006-01-02")}, "view": {view}, "tz": {timezone}}
	if calendarID != "" {
		query.Set("calendar", calendarID)
	}
	return base + "?" + query.Encode()
}

func linkForCalendar(base, id, view string, date time.Time) string {
	query := url.Values{"calendar": {id}, "view": {view}, "date": {date.Format("2006-01-02")}}
	return base + "?" + query.Encode()
}

func viewName(view string) string {
	switch view {
	case "week":
		return "Semana"
	case "day":
		return "Día"
	case "agenda":
		return "Agenda"
	default:
		return "Mes"
	}
}

func makePeriod(view string, date, now time.Time, link func(string, time.Time) string) (string, []DayCell) {
	var start time.Time
	count := 42
	label := ""
	switch view {
	case "week":
		start = mondayOf(date)
		count = 7
		label = dateRangeLabel(start, start.AddDate(0, 0, 6))
	case "day":
		start, count = date, 1
		label = fmt.Sprintf("%d de %s de %d", date.Day(), spanishMonth(date.Month()), date.Year())
	case "agenda":
		start, count = date, 14
		label = dateRangeLabel(start, start.AddDate(0, 0, 13))
	default:
		start = mondayOf(time.Date(date.Year(), date.Month(), 1, 0, 0, 0, 0, date.Location()))
		label = fmt.Sprintf("%s %d", spanishMonth(date.Month()), date.Year())
	}
	days := make([]DayCell, count)
	for i := range days {
		day := start.AddDate(0, 0, i)
		days[i] = DayCell{Date: day, Label: fmt.Sprintf("%d", day.Day()), Href: link("day", day), InPeriod: view != "month" || day.Month() == date.Month(), IsToday: day.Year() == now.Year() && day.YearDay() == now.YearDay()}
	}
	return label, days
}

func dateRangeLabel(start, end time.Time) string {
	if start.Month() == end.Month() && start.Year() == end.Year() {
		return fmt.Sprintf("%d–%d %s %d", start.Day(), end.Day(), spanishMonth(end.Month()), end.Year())
	}
	return fmt.Sprintf("%d %s – %d %s %d", start.Day(), spanishMonth(start.Month()), end.Day(), spanishMonth(end.Month()), end.Year())
}

func mondayOf(date time.Time) time.Time {
	date = time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, date.Location())
	offset := (int(date.Weekday()) + 6) % 7
	return date.AddDate(0, 0, -offset)
}

func spanishMonth(month time.Month) string {
	return [...]string{"enero", "febrero", "marzo", "abril", "mayo", "junio", "julio", "agosto", "septiembre", "octubre", "noviembre", "diciembre"}[month-1]
}
