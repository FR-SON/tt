package model

import "time"

type DayBreakdown struct {
	Weekday  time.Weekday
	Duration time.Duration
}

type DateBreakdown struct {
	Date     time.Time
	Duration time.Duration
}

type MonthBreakdown struct {
	Month    time.Month
	Duration time.Duration
}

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
