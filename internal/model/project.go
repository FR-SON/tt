package model

import "time"

// Project represents a time-tracking project with an optional weekly target.
type Project struct {
	ID           int64
	Name         string
	WeeklyTarget time.Duration
}
