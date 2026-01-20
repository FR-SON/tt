package model

import "time"

type DayBreakdown struct {
	Weekday  time.Weekday
	Duration time.Duration
}

type ProjectReport struct {
	ProjectName     string
	PeriodStart     time.Time
	PeriodEnd       time.Time
	TargetDuration  time.Duration
	TrackedDuration time.Duration
	DayBreakdowns   []DayBreakdown
}
