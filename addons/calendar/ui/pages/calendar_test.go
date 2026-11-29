package pages

import (
	"testing"
	"time"

	"github.com/GoEnterpricePlatform/goEP-core/addons/calendar/domain"
)

func TestBuildCalendarPageCreatesMondayFirstMonthGridAndKeepsSelection(t *testing.T) {
	now := time.Date(2026, time.November, 28, 12, 0, 0, 0, time.UTC)
	calendars := []domain.Calendar{{ID: "general", Name: "General", Color: "#123456"}, {ID: "team", Name: "Equipo", Color: "#654321"}}
	page := BuildCalendarPage(calendars, "team", "month", "2026-12-10", "", "", now)
	if !page.HasSelected || page.Selected.ID != "team" {
		t.Fatalf("selected calendar = %#v", page.Selected)
	}
	if page.View != "month" || len(page.Days) != 42 {
		t.Fatalf("expected 42 day month grid, got view=%q days=%d", page.View, len(page.Days))
	}
	if page.Days[0].Date.Weekday() != time.Monday {
		t.Fatalf("month starts on %s, want Monday", page.Days[0].Date.Weekday())
	}
	if page.Days[0].InPeriod {
		t.Fatal("first grid day should be outside December")
	}
	if page.Days[1].InPeriod != true {
		t.Fatal("December 1 should be inside the displayed month")
	}
	if page.CalendarItems[1].Href == "" || !page.CalendarItems[1].Selected {
		t.Fatal("calendar sidebar did not mark the selected entry")
	}
}

func TestBuildCalendarPageFallsBackToMonthAndSupportsAgenda(t *testing.T) {
	now := time.Date(2026, time.November, 28, 12, 0, 0, 0, time.UTC)
	page := BuildCalendarPage(nil, "", "unknown", "2026-11-28", "", "", now)
	if page.View != "month" || len(page.Days) != 42 {
		t.Fatalf("unknown view fallback = %q with %d days", page.View, len(page.Days))
	}
	page = BuildCalendarPage(nil, "", "agenda", "2026-11-28", "", "", now)
	if page.View != "agenda" || len(page.Days) != 14 {
		t.Fatalf("agenda = %q with %d days", page.View, len(page.Days))
	}
}
