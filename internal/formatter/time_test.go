package formatter

import (
	"testing"
	"time"
)

func TestFormatDurationSimple(t *testing.T) {
	tests := []struct {
		name     string
		duration time.Duration
		want     string
	}{
		{"hours minutes seconds", 2*time.Hour + 30*time.Minute + 45*time.Second, "2h 30m 45s"},
		{"minutes and seconds", 15*time.Minute + 30*time.Second, "15m 30s"},
		{"seconds only", 45 * time.Second, "45s"},
		{"zero", 0, "0s"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := FormatDurationSimple(tt.duration)
			if got != tt.want {
				t.Errorf("FormatDurationSimple(%v) = %q, want %q", tt.duration, got, tt.want)
			}
		})
	}
}

func TestFormatDuration(t *testing.T) {
	start := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	end := time.Date(2026, 1, 1, 11, 30, 0, 0, time.UTC)

	t.Run("nil end (active)", func(t *testing.T) {
		got := FormatDuration(start, nil)
		// Result must be non-empty; exact value depends on current time
		if got == "" {
			t.Error("FormatDuration with nil end returned empty string")
		}
	})

	t.Run("non-nil end", func(t *testing.T) {
		got := FormatDuration(start, &end)
		want := "1h 30m 0s"
		if got != want {
			t.Errorf("FormatDuration = %q, want %q", got, want)
		}
	})
}

func TestFormatTime(t *testing.T) {
	ts := time.Date(2026, 1, 15, 14, 30, 0, 0, time.UTC)

	t.Run("nil input", func(t *testing.T) {
		got := FormatTime(nil)
		if got != "active" {
			t.Errorf("FormatTime(nil) = %q, want %q", got, "active")
		}
	})

	t.Run("non-nil input", func(t *testing.T) {
		got := FormatTime(&ts)
		want := "2026-01-15 14:30"
		if got != want {
			t.Errorf("FormatTime = %q, want %q", got, want)
		}
	})
}

func TestFormatTimeShort(t *testing.T) {
	ts := time.Date(2026, 1, 15, 14, 30, 0, 0, time.UTC)

	t.Run("nil input", func(t *testing.T) {
		got := FormatTimeShort(nil)
		if got != "active" {
			t.Errorf("FormatTimeShort(nil) = %q, want %q", got, "active")
		}
	})

	t.Run("non-nil input", func(t *testing.T) {
		got := FormatTimeShort(&ts)
		want := "14:30"
		if got != want {
			t.Errorf("FormatTimeShort = %q, want %q", got, want)
		}
	})
}
