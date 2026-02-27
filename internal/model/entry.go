package model

import "time"

// TimeEntry represents a raw time tracking record in the database.
type TimeEntry struct {
	ID        int64
	ProjectID int64
	StartTime time.Time
	EndTime   *time.Time
}

// ActiveEntry represents a currently running timer with its project name.
type ActiveEntry struct {
	ID          int64
	ProjectName string
	StartTime   time.Time
}

// EntryWithProject represents a time entry joined with its project name.
type EntryWithProject struct {
	ID          int64
	ProjectName string
	StartTime   time.Time
	EndTime     *time.Time
}
