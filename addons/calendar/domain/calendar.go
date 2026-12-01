// Package domain contains the business types and rules for the calendar module.
package domain

import "time"

const PCalendarView = "calendar.view"
const PCalendarCreate = "calendar.create"
const PCalendarUpdate = "calendar.update"
const PCalendarDelete = "calendar.delete"
const PCalendarShare = "calendar.share"
const PEventCreate = "calendar.event.create"
const PEventUpdate = "calendar.event.update"
const PEventDelete = "calendar.event.delete"

// Calendar represents one independent calendar configuration.
type Calendar struct {
	ID                   string
	Name                 string
	Description          string
	Color                string
	VisibilityRoleIDs    []string
	VisibilityRestricted bool
	CreatedAt            time.Time
	UpdatedAt            time.Time
}
