package model

import "time"

type Project struct {
	ID           int64
	Name         string
	WeeklyTarget time.Duration
}
