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
	AllDayEvents    []EventOccurrence
	TimeSlots       []TimeSlot
	InPeriod        bool
	IsToday         bool
}

type TimeSlot struct {
	Hour   int
	Label  string
	Href   string
	Events []EventOccurrence
}

type YearMonth struct {
	Label string
	Days  []YearDay
}

type YearDay struct {
	Date      time.Time
	Label     string
	Href      string
	InMonth   bool
	IsToday   bool
	HasEvents bool
}

type EventOccurrence struct {
	domain.Event
	EditHref  string
	TimeLabel string
}

type CalendarPageData struct {
	Locale            string
	Calendars         []domain.Calendar
	CalendarItems     []CalendarNavItem
	Selected          domain.Calendar
	HasSelected       bool
	View              string
	ViewLabel         string
	SelectedDate      time.Time
	TimeZone          string
	PeriodLabel       string
	PreviousHref      string
	NextHref          string
	TodayHref         string
	CreateHref        string
	EditHref          string
	DeleteHref        string
	CreateEventHref   string
	YearHref          string
	EditingEvent      domain.Event
	HasEditingEvent   bool
	Days              []DayCell
	YearMonths        []YearMonth
	Weekdays          []string
	MonthHref         string
	WeekHref          string
	DayHref           string
	AgendaHref        string
	Dialog            string
	ErrorMessage      string
	Roles             []CalendarRole
	CanCreateCalendar bool
	CanCreateEvent    bool
	CanUpdateCalendar bool
	CanDeleteCalendar bool
	CanShareCalendar  bool
	CanUpdateEvent    bool
	CanDeleteEvent    bool
}

type CalendarNavItem struct {
	Calendar   domain.Calendar
	Href       string
	Selected   bool
	AccessHref string
}

type CalendarRole struct {
	ID       string
	Name     string
	Selected bool
}

var weekdays = []string{"Lun", "Mar", "Mié", "Jue", "Vie", "Sáb", "Dom"}

func BuildCalendarPage(calendars []domain.Calendar, selectedID, view, rawDate, dialog, message string, now time.Time) CalendarPageData {
	return BuildCalendarPageWithEvents(calendars, nil, selectedID, view, rawDate, dialog, "", message, now)
}

func BuildCalendarPageWithEvents(calendars []domain.Calendar, events []domain.Event, selectedID, view, rawDate, dialog, eventID, message string, now time.Time) CalendarPageData {
	return BuildCalendarPageWithEventsAtTime(calendars, events, selectedID, view, rawDate, "", dialog, eventID, message, now)
}

func BuildCalendarPageWithEventsAtTime(calendars []domain.Calendar, events []domain.Event, selectedID, view, rawDate, rawTime, dialog, eventID, message string, now time.Time) CalendarPageData {
	return BuildCalendarPageWithEventsAtTimeLocale(calendars, events, selectedID, view, rawDate, rawTime, dialog, eventID, message, now, "es")
}

func BuildCalendarPageWithEventsAtTimeLocale(calendars []domain.Calendar, events []domain.Event, selectedID, view, rawDate, rawTime, dialog, eventID, message string, now time.Time, locale string) CalendarPageData {
	if locale != "en" {
		locale = "es"
	}
	if view != "week" && view != "day" && view != "agenda" && view != "year" {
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
	data := CalendarPageData{Locale: locale, Calendars: calendars, View: view, ViewLabel: viewName(view, locale), SelectedDate: date, TimeZone: now.Location().String(), Weekdays: weekdayLabels(locale), Dialog: dialog, ErrorMessage: message}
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
	data.YearHref = link("year", date)
	data.CreateHref = base + "?" + url.Values{"dialog": {"create"}, "calendar": {calendarID}, "tz": {now.Location().String()}}.Encode()
	data.EditHref = base + "?" + url.Values{"dialog": {"edit"}, "calendar": {calendarID}, "tz": {now.Location().String()}}.Encode()
	data.DeleteHref = base + "?" + url.Values{"dialog": {"delete"}, "calendar": {calendarID}, "tz": {now.Location().String()}}.Encode()
	data.PeriodLabel, data.Days = makePeriod(view, date, now, link, locale)
	if view == "year" {
		data.YearMonths = makeYearMonths(date, now, link, locale)
	}
	if data.HasSelected {
		data.CreateEventHref = eventCreateLink(base, data.Selected.ID, date, view, now.Location().String())
		if dialog == "event-create" {
			start := date.Add(9 * time.Hour)
			if parsed, err := time.Parse("15:04", rawTime); err == nil {
				start = time.Date(date.Year(), date.Month(), date.Day(), parsed.Hour(), parsed.Minute(), 0, 0, date.Location())
			}
			data.EditingEvent = domain.Event{CalendarID: data.Selected.ID, StartAt: start, EndAt: start.Add(time.Hour), Recurrence: domain.Recurrence{Frequency: "none"}}
		}
	}
	for i := range data.Days {
		data.Days[i].CreateEventHref = eventCreateLink(base, calendarID, data.Days[i].Date, view, now.Location().String())
		if view == "day" || view == "week" {
			for hour := 0; hour < 24; hour++ {
				data.Days[i].TimeSlots = append(data.Days[i].TimeSlots, TimeSlot{Hour: hour, Label: hourLabelLocalized(hour, locale), Href: eventCreateAtLink(base, calendarID, data.Days[i].Date, view, now.Location().String(), hour)})
			}
		}
	}
	if dialog == "event-edit" && eventID != "" {
		for _, event := range events {
			if event.ID == eventID {
				data.EditingEvent, data.HasEditingEvent = event, true
				break
			}
		}
	}
	if (len(data.Days) > 0 || view == "year") && len(events) > 0 {
		periodStart, periodEnd := date, date.AddDate(0, 0, 1)
		if len(data.Days) > 0 {
			periodStart = data.Days[0].Date
			periodEnd = data.Days[len(data.Days)-1].Date.AddDate(0, 0, 1)
		} else if view == "year" {
			periodStart = time.Date(date.Year(), time.January, 1, 0, 0, 0, 0, date.Location())
			periodEnd = periodStart.AddDate(1, 0, 0)
		}
		for _, event := range events {
			for _, occurrence := range domain.ExpandEvent(event, periodStart, periodEnd) {
				occurrence.StartAt = occurrence.StartAt.In(now.Location())
				occurrence.EndAt = occurrence.EndAt.In(now.Location())
				card := EventOccurrence{Event: occurrence, EditHref: eventEditLink(base, calendarID, view, date, event.ID, now.Location().String())}
				if occurrence.AllDay {
					card.TimeLabel = localize(locale, "All day", "Todo el día")
				} else {
					card.TimeLabel = occurrence.StartAt.Format("15:04")
				}
				for i := range data.Days {
					dayStart := data.Days[i].Date
					dayEnd := dayStart.AddDate(0, 0, 1)
					if occurrence.EndAt.After(dayStart) && occurrence.StartAt.Before(dayEnd) {
						dayCard := card
						if occurrence.StartAt.Before(dayStart) {
							dayCard.TimeLabel = localize(locale, "Continues", "Continúa")
						}
						data.Days[i].Events = append(data.Days[i].Events, dayCard)
						if occurrence.AllDay {
							data.Days[i].AllDayEvents = append(data.Days[i].AllDayEvents, dayCard)
						}
					}
				}
				if view == "year" {
					for monthIndex := range data.YearMonths {
						for dayIndex := range data.YearMonths[monthIndex].Days {
							calendarDay := data.YearMonths[monthIndex].Days[dayIndex].Date
							if occurrence.EndAt.After(calendarDay) && occurrence.StartAt.Before(calendarDay.AddDate(0, 0, 1)) {
								data.YearMonths[monthIndex].Days[dayIndex].HasEvents = true
							}
						}
					}
				}
			}
		}
		for i := range data.Days {
			sort.SliceStable(data.Days[i].Events, func(a, b int) bool { return data.Days[i].Events[a].StartAt.Before(data.Days[i].Events[b].StartAt) })
			for slotIndex := range data.Days[i].TimeSlots {
				slot := &data.Days[i].TimeSlots[slotIndex]
				for _, event := range data.Days[i].Events {
					if !event.AllDay && event.StartAt.Year() == data.Days[i].Date.Year() && event.StartAt.YearDay() == data.Days[i].Date.YearDay() && event.StartAt.Hour() == slot.Hour {
						slot.Events = append(slot.Events, event)
					}
				}
			}
		}
	}
	for _, calendar := range calendars {
		accessHref := base + "?" + url.Values{"dialog": {"access"}, "calendar": {calendar.ID}, "view": {view}, "date": {date.Format("2006-01-02")}, "tz": {now.Location().String()}}.Encode()
		data.CalendarItems = append(data.CalendarItems, CalendarNavItem{Calendar: calendar, Href: linkForCalendar(base, calendar.ID, view, date, now.Location().String()), Selected: calendar.ID == data.Selected.ID, AccessHref: accessHref})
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
	case "year":
		step = date.AddDate(-1, 0, 0)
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
	case "year":
		step = date.AddDate(1, 0, 0)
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

func eventCreateAtLink(base, calendarID string, date time.Time, view, timezone string, hour int) string {
	query := url.Values{"dialog": {"event-create"}, "date": {date.Format("2006-01-02")}, "time": {fmt.Sprintf("%02d:00", hour)}, "view": {view}, "tz": {timezone}}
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

func linkForCalendar(base, id, view string, date time.Time, timezone string) string {
	query := url.Values{"calendar": {id}, "view": {view}, "date": {date.Format("2006-01-02")}, "tz": {timezone}}
	return base + "?" + query.Encode()
}

func viewName(view, locale string) string {
	switch view {
	case "week":
		return localize(locale, "Week", "Semana")
	case "day":
		return localize(locale, "Day", "Día")
	case "agenda":
		return "Agenda"
	case "year":
		return localize(locale, "Year", "Año")
	default:
		return localize(locale, "Month", "Mes")
	}
}

func makePeriod(view string, date, now time.Time, link func(string, time.Time) string, locale string) (string, []DayCell) {
	var start time.Time
	count := 42
	label := ""
	switch view {
	case "year":
		return fmt.Sprint(date.Year()), nil
	case "week":
		start = mondayOf(date)
		count = 7
		label = dateRangeLabel(start, start.AddDate(0, 0, 6), locale)
	case "day":
		start, count = date, 1
		label = localizedDate(locale, date)
	case "agenda":
		start, count = date, 14
		label = dateRangeLabel(start, start.AddDate(0, 0, 13), locale)
	default:
		start = mondayOf(time.Date(date.Year(), date.Month(), 1, 0, 0, 0, 0, date.Location()))
		label = fmt.Sprintf("%s %d", localizedMonth(locale, date.Month()), date.Year())
	}
	days := make([]DayCell, count)
	for i := range days {
		day := start.AddDate(0, 0, i)
		days[i] = DayCell{Date: day, Label: fmt.Sprintf("%d", day.Day()), Href: link("day", day), InPeriod: view != "month" || day.Month() == date.Month(), IsToday: day.Year() == now.Year() && day.YearDay() == now.YearDay()}
	}
	return label, days
}

func makeYearMonths(date, now time.Time, link func(string, time.Time) string, locale string) []YearMonth {
	months := make([]YearMonth, 12)
	for monthIndex := 0; monthIndex < 12; monthIndex++ {
		first := time.Date(date.Year(), time.Month(monthIndex+1), 1, 0, 0, 0, 0, date.Location())
		start := mondayOf(first)
		month := YearMonth{Label: localizedMonth(locale, first.Month())}
		for dayIndex := 0; dayIndex < 42; dayIndex++ {
			day := start.AddDate(0, 0, dayIndex)
			month.Days = append(month.Days, YearDay{
				Date: day, Label: fmt.Sprint(day.Day()), Href: link("day", day),
				InMonth: day.Month() == first.Month(), IsToday: day.Year() == now.Year() && day.YearDay() == now.YearDay(),
			})
		}
		months[monthIndex] = month
	}
	return months
}

func hourLabel(hour int) string {
	return hourLabelLocalized(hour, "es")
}

func hourLabelLocalized(hour int, locale string) string {
	if locale != "en" {
		return fmt.Sprintf("%02d:00", hour)
	}
	suffix := "AM"
	displayHour := hour
	if hour == 0 {
		displayHour = 12
	} else if hour == 12 {
		suffix = "PM"
	} else if hour > 12 {
		displayHour, suffix = hour-12, "PM"
	}
	return fmt.Sprintf("%d %s", displayHour, suffix)
}

func localizedDate(locale string, date time.Time) string {
	if locale == "en" {
		return fmt.Sprintf("%s %d, %d", localizedMonth(locale, date.Month()), date.Day(), date.Year())
	}
	return fmt.Sprintf("%d de %s de %d", date.Day(), localizedMonth(locale, date.Month()), date.Year())
}

func localizedShortDate(locale string, date time.Time) string {
	if locale == "en" {
		return fmt.Sprintf("%s %d", localizedMonth(locale, date.Month())[:3], date.Day())
	}
	return fmt.Sprintf("%d %s", date.Day(), localizedMonth(locale, date.Month())[:3])
}

func dateRangeLabel(start, end time.Time, locale string) string {
	if locale == "en" {
		if start.Month() == end.Month() && start.Year() == end.Year() {
			return fmt.Sprintf("%s %d–%d, %d", localizedMonth(locale, end.Month()), start.Day(), end.Day(), end.Year())
		}
		return fmt.Sprintf("%s %d – %s %d, %d", localizedMonth(locale, start.Month()), start.Day(), localizedMonth(locale, end.Month()), end.Day(), end.Year())
	}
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

func localizedMonth(locale string, month time.Month) string {
	name := [...]string{"January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"}[month-1]
	if locale == "en" {
		return name
	}
	return spanishMonth(month)
}

func weekdayLabels(locale string) []string {
	if locale == "en" {
		return []string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}
	}
	return weekdays
}

func localize(locale, english, spanish string) string {
	if locale == "en" {
		return english
	}
	return spanish
}
