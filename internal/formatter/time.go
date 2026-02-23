package formatter

import (
	"fmt"
	"time"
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
		return FormatDurationSimple(time.Since(start))
	}
	return FormatDurationSimple(end.Sub(start))
}

// FormatDurationSimple formats a duration without color.
func FormatDurationSimple(d time.Duration) string {
	d = d.Round(time.Second)

	hours := int(d.Hours())
	minutes := int(d.Minutes()) % 60
	seconds := int(d.Seconds()) % 60

	if hours > 0 {
		return fmt.Sprintf("%dh %dm %ds", hours, minutes, seconds)
	} else if minutes > 0 {
		return fmt.Sprintf("%dm %ds", minutes, seconds)
	}

	return fmt.Sprintf("%ds", seconds)
}
