package formatter

import (
	"time"

	"github.com/fr-son/tt/internal/styles"
)

// Time format constants
const (
	DateTimeFormat = "2006-01-02 15:04"
	TimeOnlyFormat = "15:04"
	DateOnlyFormat = "2006-01-02"
)

// FormatTime returns formatted time string or "active" for nil.
func FormatTime(t *time.Time) string {
	if t == nil {
		return "active"
	}
	return t.Format(DateTimeFormat)
}

// FormatTimeShort returns short time string or "active" for nil.
func FormatTimeShort(t *time.Time) string {
	if t == nil {
		return "active"
	}
	return t.Format(TimeOnlyFormat)
}

// FormatDuration calculates and formats duration, or returns "active" for ongoing.
func FormatDuration(start time.Time, end *time.Time) string {
	if end == nil {
		return styles.FormatDurationSimple(time.Since(start))
	}
	return styles.FormatDurationSimple(end.Sub(start))
}
