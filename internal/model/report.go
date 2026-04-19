package model

import "time"

// DayBreakdown holds the total tracked duration for a single weekday.
type DayBreakdown struct {
	Weekday  time.Weekday
	Duration time.Duration
}

// DateBreakdown holds the total tracked duration for a single calendar date.
type DateBreakdown struct {
	Date     time.Time
	Duration time.Duration
}

// MonthBreakdown holds the total tracked duration for a single month.
type MonthBreakdown struct {
	Month    time.Month
	Duration time.Duration
}

// ProjectReport holds aggregated tracking data for a project within a time period.
type ProjectReport struct {
	ProjectName     string
	PeriodStart     time.Time
	PeriodEnd       time.Time
	TargetDuration  time.Duration
	TrackedDuration time.Duration
	DayBreakdowns   []DayBreakdown
	DateBreakdowns  []DateBreakdown
	MonthBreakdowns []MonthBreakdown
}
