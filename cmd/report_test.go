package cmd

import (
	"strings"
	"testing"
	"time"

	"github.com/fr-son/tt/internal/model"
	"github.com/fr-son/tt/internal/styles"
)

func TestRenderPeriod_WeeklyReport(t *testing.T) {
	period := struct{ start, end time.Time }{
		start: time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC),
		end:   time.Date(2026, 1, 11, 23, 59, 59, 0, time.UTC),
	}

	report := &model.ProjectReport{
		ProjectName:     "test_project",
		PeriodStart:     period.start,
		PeriodEnd:       period.end,
		TargetDuration:  10 * time.Hour,
		TrackedDuration: 5 * time.Hour,
		DayBreakdowns: []model.DayBreakdown{
			{Weekday: time.Monday, Duration: 1 * time.Hour},
			{Weekday: time.Tuesday, Duration: 1 * time.Hour},
			{Weekday: time.Wednesday, Duration: 1 * time.Hour},
			{Weekday: time.Thursday, Duration: 1 * time.Hour},
			{Weekday: time.Friday, Duration: 1 * time.Hour},
			{Weekday: time.Saturday, Duration: 0},
			{Weekday: time.Sunday, Duration: 0},
		},
	}

	rendered := renderPeriod(report, period, true, false)

	if rendered == "" {
		t.Fatal("renderPeriod returned empty string")
	}

	// Check for expected elements
	if !strings.Contains(rendered, "Week:") {
		t.Error("Weekly report should contain 'Week:' header")
	}

	if !strings.Contains(rendered, "Metric") {
		t.Error("Rendered period should contain metrics table")
	}

	if !strings.Contains(rendered, "Day Breakdown") {
		t.Error("Weekly report should contain day breakdown")
	}

	if !strings.Contains(rendered, "Target Duration") {
		t.Error("Report should contain 'Target Duration'")
	}

	if !strings.Contains(rendered, "Tracked Duration") {
		t.Error("Report should contain 'Tracked Duration'")
	}

	if !strings.Contains(rendered, "Progress") {
		t.Error("Report should contain 'Progress'")
	}

	// Check all weekdays are present
	weekdays := []string{"Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"}
	for _, day := range weekdays {
		if !strings.Contains(rendered, day) {
			t.Errorf("Day breakdown should contain %s", day)
		}
	}
}

func TestRenderPeriod_MonthlyReport(t *testing.T) {
	period := struct{ start, end time.Time }{
		start: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		end:   time.Date(2026, 1, 31, 23, 59, 59, 0, time.UTC),
	}

	report := &model.ProjectReport{
		ProjectName:     "test_project",
		PeriodStart:     period.start,
		PeriodEnd:       period.end,
		TargetDuration:  40 * time.Hour,
		TrackedDuration: 20 * time.Hour,
		DayBreakdowns:   []model.DayBreakdown{}, // Monthly reports don't have day breakdown
	}

	rendered := renderPeriod(report, period, false, true)

	if rendered == "" {
		t.Fatal("renderPeriod returned empty string")
	}

	// Check for month header
	if !strings.Contains(rendered, "Month:") {
		t.Error("Monthly report should contain 'Month:' header")
	}

	if !strings.Contains(rendered, "January") {
		t.Error("Monthly report should contain month name")
	}

	// Monthly reports should NOT contain day breakdown
	if strings.Contains(rendered, "Day Breakdown") {
		t.Error("Monthly report should not contain day breakdown")
	}

	if !strings.Contains(rendered, "Metric") {
		t.Error("Rendered period should contain metrics table")
	}
}

func TestRenderPeriod_EmptyReport(t *testing.T) {
	period := struct{ start, end time.Time }{
		start: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		end:   time.Date(2026, 1, 7, 23, 59, 59, 0, time.UTC),
	}

	report := &model.ProjectReport{
		ProjectName:     "empty_project",
		PeriodStart:     period.start,
		PeriodEnd:       period.end,
		TargetDuration:  10 * time.Hour,
		TrackedDuration: 0,
		DayBreakdowns:   []model.DayBreakdown{},
	}

	rendered := renderPeriod(report, period, true, false)

	if rendered == "" {
		t.Fatal("renderPeriod should return content even for empty report")
	}

	// Should still contain structure
	if !strings.Contains(rendered, "Metric") {
		t.Error("Empty report should still contain metrics table")
	}

	if !strings.Contains(rendered, "0s") {
		t.Error("Empty report should show 0s for tracked duration")
	}
}

func TestRenderPeriod_NoTarget(t *testing.T) {
	period := struct{ start, end time.Time }{
		start: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		end:   time.Date(2026, 1, 7, 23, 59, 59, 0, time.UTC),
	}

	report := &model.ProjectReport{
		ProjectName:     "no_target_project",
		PeriodStart:     period.start,
		PeriodEnd:       period.end,
		TargetDuration:  0, // No target
		TrackedDuration: 5 * time.Hour,
		DayBreakdowns: []model.DayBreakdown{
			{Weekday: time.Monday, Duration: 5 * time.Hour},
		},
	}

	rendered := renderPeriod(report, period, true, false)

	if rendered == "" {
		t.Fatal("renderPeriod returned empty string")
	}

	// Should not show progress when there's no target
	lines := strings.Split(rendered, "\n")
	progressLineFound := false
	for _, line := range lines {
		if strings.Contains(line, "Progress") && strings.Contains(line, "%") {
			progressLineFound = true
			break
		}
	}

	if progressLineFound {
		t.Error("Report without target should not show progress percentage")
	}
}

func TestSplitIntoPeriods_Weekly(t *testing.T) {
	tests := []struct {
		name          string
		start         time.Time
		end           time.Time
		expectedCount int
	}{
		{
			name:          "Single week",
			start:         time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC),
			end:           time.Date(2026, 1, 11, 23, 59, 59, 0, time.UTC),
			expectedCount: 1,
		},
		{
			name:          "Two weeks",
			start:         time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC),
			end:           time.Date(2026, 1, 18, 23, 59, 59, 0, time.UTC),
			expectedCount: 2,
		},
		{
			name:          "Partial week at start",
			start:         time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
			end:           time.Date(2026, 1, 4, 23, 59, 59, 0, time.UTC),
			expectedCount: 1,
		},
		{
			name:          "Full month (January 2026)",
			start:         time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
			end:           time.Date(2026, 1, 31, 23, 59, 59, 0, time.UTC),
			expectedCount: 5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			periods := splitIntoPeriods(tt.start, tt.end, false)
			if len(periods) != tt.expectedCount {
				t.Errorf("splitIntoPeriods() returned %d periods; want %d", len(periods), tt.expectedCount)
			}

			// Verify periods are within bounds
			for i, period := range periods {
				if period.start.Before(tt.start) {
					t.Errorf("Period %d start %v is before range start %v", i, period.start, tt.start)
				}
				if period.end.After(tt.end) {
					t.Errorf("Period %d end %v is after range end %v", i, period.end, tt.end)
				}
			}
		})
	}
}

func TestSplitIntoPeriods_Monthly(t *testing.T) {
	tests := []struct {
		name          string
		start         time.Time
		end           time.Time
		expectedCount int
	}{
		{
			name:          "Single month",
			start:         time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
			end:           time.Date(2026, 1, 31, 23, 59, 59, 0, time.UTC),
			expectedCount: 1,
		},
		{
			name:          "Three months",
			start:         time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
			end:           time.Date(2026, 3, 31, 23, 59, 59, 0, time.UTC),
			expectedCount: 3,
		},
		{
			name:          "Partial month",
			start:         time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC),
			end:           time.Date(2026, 1, 20, 23, 59, 59, 0, time.UTC),
			expectedCount: 1,
		},
		{
			name:          "Spanning year boundary",
			start:         time.Date(2025, 11, 1, 0, 0, 0, 0, time.UTC),
			end:           time.Date(2026, 1, 31, 23, 59, 59, 0, time.UTC),
			expectedCount: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			periods := splitIntoPeriods(tt.start, tt.end, true)
			if len(periods) != tt.expectedCount {
				t.Errorf("splitIntoPeriods() returned %d periods; want %d", len(periods), tt.expectedCount)
			}

			// Verify periods are within bounds
			for i, period := range periods {
				if period.start.Before(tt.start) {
					t.Errorf("Period %d start is before range start", i)
				}
				if period.end.After(tt.end) {
					t.Errorf("Period %d end is after range end", i)
				}
			}
		})
	}
}

func TestGetWeekBounds(t *testing.T) {
	tests := []struct {
		name             string
		input            time.Time
		expectedDayStart time.Weekday
		expectedDayEnd   time.Weekday
	}{
		{
			name:             "Monday",
			input:            time.Date(2026, 1, 5, 10, 30, 0, 0, time.UTC),
			expectedDayStart: time.Monday,
			expectedDayEnd:   time.Sunday,
		},
		{
			name:             "Sunday",
			input:            time.Date(2026, 1, 11, 10, 30, 0, 0, time.UTC),
			expectedDayStart: time.Monday,
			expectedDayEnd:   time.Sunday,
		},
		{
			name:             "Wednesday",
			input:            time.Date(2026, 1, 7, 10, 30, 0, 0, time.UTC),
			expectedDayStart: time.Monday,
			expectedDayEnd:   time.Sunday,
		},
		{
			name:             "Friday",
			input:            time.Date(2026, 1, 9, 15, 45, 30, 0, time.UTC),
			expectedDayStart: time.Monday,
			expectedDayEnd:   time.Sunday,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			start, end := getWeekBounds(tt.input)

			if start.Weekday() != tt.expectedDayStart {
				t.Errorf("Week start is %v; want %v", start.Weekday(), tt.expectedDayStart)
			}
			if end.Weekday() != tt.expectedDayEnd {
				t.Errorf("Week end is %v; want %v", end.Weekday(), tt.expectedDayEnd)
			}

			// Verify start is at midnight
			if start.Hour() != 0 || start.Minute() != 0 || start.Second() != 0 {
				t.Errorf("Week start should be at midnight, got %v", start)
			}

			// Verify end is at 23:59:59
			if end.Hour() != 23 || end.Minute() != 59 || end.Second() != 59 {
				t.Errorf("Week end should be at 23:59:59, got %v", end)
			}

			// Verify week spans 7 days
			duration := end.Sub(start)
			expectedDuration := 7*24*time.Hour - 1*time.Second
			if duration != expectedDuration {
				t.Errorf("Week duration is %v; want %v", duration, expectedDuration)
			}
		})
	}
}

func TestGetMonthBounds(t *testing.T) {
	tests := []struct {
		name            string
		input           time.Time
		expectedDay1    int
		expectedDayLast int
	}{
		{
			name:            "January",
			input:           time.Date(2026, 1, 15, 10, 30, 0, 0, time.UTC),
			expectedDay1:    1,
			expectedDayLast: 31,
		},
		{
			name:            "February (non-leap year)",
			input:           time.Date(2026, 2, 15, 10, 30, 0, 0, time.UTC),
			expectedDay1:    1,
			expectedDayLast: 28,
		},
		{
			name:            "February (leap year)",
			input:           time.Date(2024, 2, 15, 10, 30, 0, 0, time.UTC),
			expectedDay1:    1,
			expectedDayLast: 29,
		},
		{
			name:            "December",
			input:           time.Date(2026, 12, 25, 10, 30, 0, 0, time.UTC),
			expectedDay1:    1,
			expectedDayLast: 31,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			start, end := getMonthBounds(tt.input)

			if start.Day() != tt.expectedDay1 {
				t.Errorf("Month start day is %d; want %d", start.Day(), tt.expectedDay1)
			}
			if end.Day() != tt.expectedDayLast {
				t.Errorf("Month end day is %d; want %d", end.Day(), tt.expectedDayLast)
			}

			// Verify same month
			if start.Month() != tt.input.Month() {
				t.Errorf("Month start month doesn't match input")
			}
			if end.Month() != tt.input.Month() {
				t.Errorf("Month end month doesn't match input")
			}

			// Verify start is at midnight
			if start.Hour() != 0 || start.Minute() != 0 || start.Second() != 0 {
				t.Errorf("Month start should be at midnight, got %v", start)
			}
		})
	}
}

func TestMultiColumnLayout_Integration(t *testing.T) {
	// Test that the multi-column layout can handle multiple periods
	periods := []struct{ start, end time.Time }{
		{
			start: time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC),
			end:   time.Date(2026, 1, 11, 23, 59, 59, 0, time.UTC),
		},
		{
			start: time.Date(2026, 1, 12, 0, 0, 0, 0, time.UTC),
			end:   time.Date(2026, 1, 18, 23, 59, 59, 0, time.UTC),
		},
		{
			start: time.Date(2026, 1, 19, 0, 0, 0, 0, time.UTC),
			end:   time.Date(2026, 1, 25, 23, 59, 59, 0, time.UTC),
		},
	}

	var renderedPeriods []string
	for _, period := range periods {
		report := &model.ProjectReport{
			ProjectName:     "test_project",
			PeriodStart:     period.start,
			PeriodEnd:       period.end,
			TargetDuration:  10 * time.Hour,
			TrackedDuration: 5 * time.Hour,
			DayBreakdowns: []model.DayBreakdown{
				{Weekday: time.Monday, Duration: 1 * time.Hour},
				{Weekday: time.Tuesday, Duration: 1 * time.Hour},
				{Weekday: time.Wednesday, Duration: 1 * time.Hour},
				{Weekday: time.Thursday, Duration: 1 * time.Hour},
				{Weekday: time.Friday, Duration: 1 * time.Hour},
				{Weekday: time.Saturday, Duration: 0},
				{Weekday: time.Sunday, Duration: 0},
			},
		}
		rendered := renderPeriod(report, period, true, false)
		renderedPeriods = append(renderedPeriods, rendered)
	}

	if len(renderedPeriods) != 3 {
		t.Fatalf("Expected 3 rendered periods, got %d", len(renderedPeriods))
	}

	// Test single column layout
	result1 := styles.RenderColumnsInRows(renderedPeriods, 1)
	if result1 == "" {
		t.Error("Single column layout should not be empty")
	}
	// Single column should be stacked vertically with blank lines between
	lines1 := strings.Split(result1, "\n\n")
	if len(lines1) != len(renderedPeriods) {
		t.Errorf("Single column should have %d sections separated by blank lines, got %d", len(renderedPeriods), len(lines1))
	}

	// Test two column layout
	result2 := styles.RenderColumnsInRows(renderedPeriods, 2)
	if result2 == "" {
		t.Error("Two column layout should not be empty")
	}
	// Two columns with 3 periods should create 2 rows (2 periods + 1 period)
	rows2 := strings.Split(result2, "\n\n")
	if len(rows2) != 2 {
		t.Errorf("Two column layout with 3 periods should have 2 rows, got %d", len(rows2))
	}

	// Test three column layout
	result3 := styles.RenderColumnsInRows(renderedPeriods, 3)
	if result3 == "" {
		t.Error("Three column layout should not be empty")
	}
	// Three columns with 3 periods should create 1 row
	rows3 := strings.Split(result3, "\n\n")
	if len(rows3) != 1 {
		t.Errorf("Three column layout with 3 periods should have 1 row, got %d", len(rows3))
	}

	// Verify content width measurement
	if len(renderedPeriods) > 0 {
		width := styles.MeasureContent(renderedPeriods[0])
		if width == 0 {
			t.Error("Content width measurement should not be zero")
		}
	}
}
