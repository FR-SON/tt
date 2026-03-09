package model

import (
	"math"
	"testing"
	"time"
)

func TestCalculateTarget(t *testing.T) {
	tests := []struct {
		name         string
		goalDuration time.Duration
		timeframe    GoalTimeframe
		periodStart  time.Time
		periodEnd    time.Time
		expected     time.Duration
	}{
		{
			name:         "weekly exact week",
			goalDuration: 40 * time.Hour,
			timeframe:    GoalWeekly,
			periodStart:  time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC),
			periodEnd:    time.Date(2026, 1, 12, 0, 0, 0, 0, time.UTC),
			expected:     40 * time.Hour,
		},
		{
			name:         "weekly two weeks",
			goalDuration: 40 * time.Hour,
			timeframe:    GoalWeekly,
			periodStart:  time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC),
			periodEnd:    time.Date(2026, 1, 19, 0, 0, 0, 0, time.UTC),
			expected:     80 * time.Hour,
		},
		{
			name:         "weekly partial 3 days",
			goalDuration: 40 * time.Hour,
			timeframe:    GoalWeekly,
			periodStart:  time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC),
			periodEnd:    time.Date(2026, 1, 8, 0, 0, 0, 0, time.UTC),
			expected:     time.Duration(math.Round(float64(40*time.Hour) / 7.0 * 3.0)),
		},
		{
			name:         "daily over 1 day",
			goalDuration: 8 * time.Hour,
			timeframe:    GoalDaily,
			periodStart:  time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC),
			periodEnd:    time.Date(2026, 1, 6, 0, 0, 0, 0, time.UTC),
			expected:     8 * time.Hour,
		},
		{
			name:         "daily over 7 days",
			goalDuration: 8 * time.Hour,
			timeframe:    GoalDaily,
			periodStart:  time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC),
			periodEnd:    time.Date(2026, 1, 12, 0, 0, 0, 0, time.UTC),
			expected:     56 * time.Hour,
		},
		{
			name:         "monthly full month jan 31 days",
			goalDuration: 160 * time.Hour,
			timeframe:    GoalMonthly,
			periodStart:  time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
			periodEnd:    time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC),
			expected:     160 * time.Hour,
		},
		{
			name:         "monthly full month feb 28 days",
			goalDuration: 160 * time.Hour,
			timeframe:    GoalMonthly,
			periodStart:  time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC),
			periodEnd:    time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC),
			expected:     160 * time.Hour,
		},
		{
			name:         "monthly partial 15 days in jan",
			goalDuration: 160 * time.Hour,
			timeframe:    GoalMonthly,
			periodStart:  time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
			periodEnd:    time.Date(2026, 1, 16, 0, 0, 0, 0, time.UTC),
			expected:     time.Duration(math.Round(float64(160*time.Hour) / 31.0 * 15.0)),
		},
		{
			name:         "yearly full non-leap year",
			goalDuration: 1800 * time.Hour,
			timeframe:    GoalYearly,
			periodStart:  time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
			periodEnd:    time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
			expected:     1800 * time.Hour,
		},
		{
			name:         "yearly full leap year",
			goalDuration: 1800 * time.Hour,
			timeframe:    GoalYearly,
			periodStart:  time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
			periodEnd:    time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
			expected:     1800 * time.Hour,
		},
		{
			name:         "yearly partial 30 days",
			goalDuration: 1800 * time.Hour,
			timeframe:    GoalYearly,
			periodStart:  time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
			periodEnd:    time.Date(2025, 1, 31, 0, 0, 0, 0, time.UTC),
			expected:     time.Duration(math.Round(float64(1800*time.Hour) / 365.0 * 30.0)),
		},
		{
			name:         "zero duration",
			goalDuration: 0,
			timeframe:    GoalWeekly,
			periodStart:  time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC),
			periodEnd:    time.Date(2026, 1, 12, 0, 0, 0, 0, time.UTC),
			expected:     0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CalculateTarget(tt.goalDuration, tt.timeframe, tt.periodStart, tt.periodEnd)
			// Allow 1 nanosecond tolerance for floating-point rounding
			diff := got - tt.expected
			if diff < 0 {
				diff = -diff
			}
			if diff > 1 {
				t.Errorf("CalculateTarget() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestDaysInMonthOf(t *testing.T) {
	tests := []struct {
		name     string
		year     int
		month    time.Month
		expected int
	}{
		{"January", 2026, time.January, 31},
		{"February non-leap", 2025, time.February, 28},
		{"February leap", 2024, time.February, 29},
		{"April", 2026, time.April, 30},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := DaysInMonthOf(tt.year, tt.month)
			if got != tt.expected {
				t.Errorf("DaysInMonthOf(%d, %v) = %d, want %d", tt.year, tt.month, got, tt.expected)
			}
		})
	}
}

func TestDaysInYearOf(t *testing.T) {
	tests := []struct {
		name     string
		year     int
		expected int
	}{
		{"leap year 2024", 2024, 366},
		{"non-leap year 2025", 2025, 365},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := DaysInYearOf(tt.year)
			if got != tt.expected {
				t.Errorf("DaysInYearOf(%d) = %d, want %d", tt.year, got, tt.expected)
			}
		})
	}
}
