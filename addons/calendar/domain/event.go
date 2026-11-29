package domain

import "time"

type Event struct {
	ID          string
	CalendarID  string
	Title       string
	Description string
	Location    string
	StartAt     time.Time
	EndAt       time.Time
	AllDay      bool
	TimeZone    string
	Recurrence  Recurrence
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type Recurrence struct {
	Frequency string `json:"frequency"`
	Unit      string `json:"unit,omitempty"`
	Interval  int    `json:"interval,omitempty"`
	Weekdays  []int  `json:"weekdays,omitempty"`
	Position  int    `json:"position,omitempty"`
	EndType   string `json:"end_type,omitempty"`
	Until     string `json:"until,omitempty"`
	Count     int    `json:"count,omitempty"`
}
