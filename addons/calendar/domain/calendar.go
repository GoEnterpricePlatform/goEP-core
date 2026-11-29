// Package domain contains the business types and rules for the calendar module.
package domain

import "time"

// Calendar represents one independent calendar configuration.
type Calendar struct {
	ID          string
	Name        string
	Description string
	Color       string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
