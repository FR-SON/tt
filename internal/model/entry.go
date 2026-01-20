package model

import "time"

type TimeEntry struct {
	ID        int64
	ProjectID int64
	StartTime time.Time
	EndTime   *time.Time
}

type ActiveEntry struct {
	EntryID     int64
	ProjectName string
	StartTime   time.Time
}

type EntryWithProject struct {
	ID          int64
	ProjectName string
	StartTime   time.Time
	EndTime     *time.Time
}
