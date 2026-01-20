package model

import "time"

type ProjectReport struct {
	ProjectName     string
	PeriodStart     time.Time
	PeriodEnd       time.Time
	TargetDuration  time.Duration
	TrackedDuration time.Duration
}
