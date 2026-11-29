package domain

import (
	"time"
)

// ExpandEvent returns the event occurrences intersecting [from, to). The
// recurrence is evaluated in the event's time zone so its wall-clock time
// remains stable across daylight-saving transitions.
func ExpandEvent(event Event, from, to time.Time) []Event {
	if !to.After(from) {
		return nil
	}
	if event.Recurrence.Frequency == "" || event.Recurrence.Frequency == "none" {
		if event.EndAt.After(from) && event.StartAt.Before(to) {
			return []Event{event}
		}
		return nil
	}
	zone := event.TimeZone
	if zone == "" {
		zone = "UTC"
	}
	location, err := time.LoadLocation(zone)
	if err != nil {
		location = time.UTC
	}
	start := event.StartAt.In(location)
	end := event.EndAt.In(location)
	unit := event.Recurrence.Frequency
	if unit == "custom" {
		unit = event.Recurrence.Unit
	}
	interval := event.Recurrence.Interval
	if interval < 1 {
		interval = 1
	}
	weekdays := event.Recurrence.Weekdays
	if len(weekdays) == 0 && unit == "weekly" {
		weekdays = []int{int(start.Weekday())}
	}
	duration := end.Sub(start)
	localFrom := from.In(location)
	if localFrom.Before(start) {
		localFrom = start
	}
	date := time.Date(start.Year(), start.Month(), start.Day(), 0, 0, 0, 0, location)
	lastDate := time.Date(to.In(location).Year(), to.In(location).Month(), to.In(location).Day(), 0, 0, 0, 0, location).AddDate(0, 0, 1)
	count := 0
	result := make([]Event, 0)
	for !date.After(lastDate) {
		firstOccurrence := calendarDayNumber(date) == calendarDayNumber(start)
		if firstOccurrence || matchesRecurrence(start, date, unit, interval, weekdays, event.Recurrence.Position) {
			count++
			if event.Recurrence.EndType == "until" {
				until, parseErr := time.ParseInLocation("2006-01-02", event.Recurrence.Until, location)
				if parseErr == nil && date.After(until) {
					break
				}
			}
			if event.Recurrence.EndType == "count" && count > event.Recurrence.Count {
				break
			}
			occurrenceStart := time.Date(date.Year(), date.Month(), date.Day(), start.Hour(), start.Minute(), start.Second(), start.Nanosecond(), location)
			occurrenceEnd := occurrenceStart.Add(duration)
			if event.AllDay {
				daySpan := calendarDayNumber(end) - calendarDayNumber(start)
				occurrenceEnd = time.Date(date.Year(), date.Month(), date.Day(), end.Hour(), end.Minute(), end.Second(), end.Nanosecond(), location).AddDate(0, 0, daySpan)
			}
			if occurrenceEnd.After(localFrom) && occurrenceStart.Before(to.In(location)) {
				occurrence := event
				occurrence.StartAt, occurrence.EndAt = occurrenceStart, occurrenceEnd
				result = append(result, occurrence)
			}
		}
		date = date.AddDate(0, 0, 1)
	}
	return result
}

func matchesRecurrence(anchor, date time.Time, frequency string, interval int, weekdays []int, position int) bool {
	if date.Before(time.Date(anchor.Year(), anchor.Month(), anchor.Day(), 0, 0, 0, 0, anchor.Location())) {
		return false
	}
	switch frequency {
	case "daily":
		days := calendarDayNumber(date) - calendarDayNumber(anchor)
		return days%interval == 0
	case "weekly":
		anchorWeek, dateWeek := mondayOf(anchor), mondayOf(date)
		weeks := (calendarDayNumber(dateWeek) - calendarDayNumber(anchorWeek)) / 7
		if weeks%interval != 0 {
			return false
		}
		for _, day := range weekdays {
			if int(date.Weekday()) == day {
				return true
			}
		}
		return false
	case "monthly":
		months := (date.Year()-anchor.Year())*12 + int(date.Month()-anchor.Month())
		if months < 0 || months%interval != 0 {
			return false
		}
		if position != 0 && len(weekdays) == 1 {
			if int(date.Weekday()) != weekdays[0] {
				return false
			}
			if position == -1 {
				return date.AddDate(0, 0, 7).Month() != date.Month()
			}
			ordinal := (date.Day()-1)/7 + 1
			return ordinal == position
		}
		return date.Day() == anchor.Day()
	case "yearly":
		return (date.Year()-anchor.Year())%interval == 0 && date.Month() == anchor.Month() && date.Day() == anchor.Day()
	default:
		return false
	}
}

func calendarDayNumber(date time.Time) int {
	day := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
	return int(day.Unix() / 86400)
}

func mondayOf(date time.Time) time.Time {
	date = time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, date.Location())
	offset := (int(date.Weekday()) + 6) % 7
	return date.AddDate(0, 0, -offset)
}
