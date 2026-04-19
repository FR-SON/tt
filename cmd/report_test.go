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

	rendered := renderPeriod(report, period, model.GoalWeekly)

	if rendered == "" {
		t.Fatal("renderPeriod returned empty string")
	}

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
		DateBreakdowns: []model.DateBreakdown{
			{Date: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), Duration: 4 * time.Hour},
			{Date: time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC), Duration: 3 * time.Hour},
			{Date: time.Date(2026, 1, 3, 0, 0, 0, 0, time.UTC), Duration: 0},
		},
	}

	rendered := renderPeriod(report, period, model.GoalMonthly)

	if rendered == "" {
		t.Fatal("renderPeriod returned empty string")
	}

	if !strings.Contains(rendered, "Month:") {
		t.Error("Monthly report should contain 'Month:' header")
	}

	if !strings.Contains(rendered, "January") {
		t.Error("Monthly report should contain month name")
	}

	// Monthly reports should contain day breakdown with date strings
	if !strings.Contains(rendered, "Day Breakdown") {
		t.Error("Monthly report should contain day breakdown")
	}

	if !strings.Contains(rendered, "2026-01-01") {
		t.Error("Monthly report should contain date strings like '2026-01-01'")
	}

	if !strings.Contains(rendered, "2026-01-02") {
		t.Error("Monthly report should contain date strings like '2026-01-02'")
	}

	if !strings.Contains(rendered, "Metric") {
		t.Error("Rendered period should contain metrics table")
	}
}

func TestRenderPeriod_DailyReport(t *testing.T) {
	period := struct{ start, end time.Time }{
		start: time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC),
		end:   time.Date(2026, 1, 5, 23, 59, 59, 0, time.UTC),
	}

	report := &model.ProjectReport{
		ProjectName:     "test_project",
		PeriodStart:     period.start,
		PeriodEnd:       period.end,
		TargetDuration:  8 * time.Hour,
		TrackedDuration: 4 * time.Hour,
	}

	rendered := renderPeriod(report, period, model.GoalDaily)

	if rendered == "" {
		t.Fatal("renderPeriod returned empty string")
	}

	if !strings.Contains(rendered, "Day:") {
		t.Error("Daily report should contain 'Day:' header")
	}

	if !strings.Contains(rendered, "Monday") {
		t.Error("Daily report should contain weekday name")
	}

	// Daily reports should NOT contain day breakdown
	if strings.Contains(rendered, "Day Breakdown") {
		t.Error("Daily report should not contain day breakdown")
	}
}

func TestRenderPeriod_YearlyReport(t *testing.T) {
	period := struct{ start, end time.Time }{
		start: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		end:   time.Date(2026, 12, 31, 23, 59, 59, 0, time.UTC),
	}

	report := &model.ProjectReport{
		ProjectName:     "test_project",
		PeriodStart:     period.start,
		PeriodEnd:       period.end,
		TargetDuration:  1800 * time.Hour,
		TrackedDuration: 900 * time.Hour,
		MonthBreakdowns: []model.MonthBreakdown{
			{Month: time.January, Duration: 80 * time.Hour},
			{Month: time.February, Duration: 70 * time.Hour},
		},
	}

	rendered := renderPeriod(report, period, model.GoalYearly)

	if rendered == "" {
		t.Fatal("renderPeriod returned empty string")
	}

	if !strings.Contains(rendered, "Year:") {
		t.Error("Yearly report should contain 'Year:' header")
	}

	if !strings.Contains(rendered, "2026") {
		t.Error("Yearly report should contain year number")
	}

	if !strings.Contains(rendered, "Month Breakdown") {
		t.Error("Yearly report should contain month breakdown")
	}

	if !strings.Contains(rendered, "January") {
		t.Error("Yearly report month breakdown should contain January")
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

	rendered := renderPeriod(report, period, model.GoalWeekly)

	if rendered == "" {
		t.Fatal("renderPeriod should return content even for empty report")
	}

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
		TargetDuration:  0,
		TrackedDuration: 5 * time.Hour,
		DayBreakdowns: []model.DayBreakdown{
			{Weekday: time.Monday, Duration: 5 * time.Hour},
		},
	}

	rendered := renderPeriod(report, period, model.GoalWeekly)

	if rendered == "" {
		t.Fatal("renderPeriod returned empty string")
	}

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
			periods := splitIntoPeriods(tt.start, tt.end, model.GoalWeekly)
			if len(periods) != tt.expectedCount {
				t.Errorf("splitIntoPeriods() returned %d periods; want %d", len(periods), tt.expectedCount)
			}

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
			periods := splitIntoPeriods(tt.start, tt.end, model.GoalMonthly)
			if len(periods) != tt.expectedCount {
				t.Errorf("splitIntoPeriods() returned %d periods; want %d", len(periods), tt.expectedCount)
			}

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

func TestSplitIntoPeriods_Daily(t *testing.T) {
	tests := []struct {
		name          string
		start         time.Time
		end           time.Time
		expectedCount int
	}{
		{
			name:          "Single day",
			start:         time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC),
			end:           time.Date(2026, 1, 5, 23, 59, 59, 0, time.UTC),
			expectedCount: 1,
		},
		{
			name:          "Three days",
			start:         time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC),
			end:           time.Date(2026, 1, 7, 23, 59, 59, 0, time.UTC),
			expectedCount: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			periods := splitIntoPeriods(tt.start, tt.end, model.GoalDaily)
			if len(periods) != tt.expectedCount {
				t.Errorf("splitIntoPeriods() returned %d periods; want %d", len(periods), tt.expectedCount)
			}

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

func TestSplitIntoPeriods_Yearly(t *testing.T) {
	tests := []struct {
		name          string
		start         time.Time
		end           time.Time
		expectedCount int
	}{
		{
			name:          "Single year",
			start:         time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
			end:           time.Date(2026, 12, 31, 23, 59, 59, 0, time.UTC),
			expectedCount: 1,
		},
		{
			name:          "Two years",
			start:         time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
			end:           time.Date(2026, 12, 31, 23, 59, 59, 0, time.UTC),
			expectedCount: 2,
		},
		{
			name:          "Partial years spanning boundary",
			start:         time.Date(2025, 6, 1, 0, 0, 0, 0, time.UTC),
			end:           time.Date(2026, 6, 30, 23, 59, 59, 0, time.UTC),
			expectedCount: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			periods := splitIntoPeriods(tt.start, tt.end, model.GoalYearly)
			if len(periods) != tt.expectedCount {
				t.Errorf("splitIntoPeriods() returned %d periods; want %d", len(periods), tt.expectedCount)
			}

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

			if start.Hour() != 0 || start.Minute() != 0 || start.Second() != 0 {
				t.Errorf("Week start should be at midnight, got %v", start)
			}

			if end.Hour() != 23 || end.Minute() != 59 || end.Second() != 59 {
				t.Errorf("Week end should be at 23:59:59, got %v", end)
			}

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

			if start.Month() != tt.input.Month() {
				t.Errorf("Month start month doesn't match input")
			}
			if end.Month() != tt.input.Month() {
				t.Errorf("Month end month doesn't match input")
			}

			if start.Hour() != 0 || start.Minute() != 0 || start.Second() != 0 {
				t.Errorf("Month start should be at midnight, got %v", start)
			}
		})
	}
}

func TestGetDayBounds(t *testing.T) {
	input := time.Date(2026, 3, 15, 14, 30, 0, 0, time.UTC)
	start, end := getDayBounds(input)

	if start.Hour() != 0 || start.Minute() != 0 || start.Second() != 0 {
		t.Errorf("Day start should be at 00:00:00, got %v", start)
	}
	if end.Hour() != 23 || end.Minute() != 59 || end.Second() != 59 {
		t.Errorf("Day end should be at 23:59:59, got %v", end)
	}
	if start.Day() != 15 || end.Day() != 15 {
		t.Errorf("Day bounds should be for day 15, got start=%d end=%d", start.Day(), end.Day())
	}
}

func TestGetYearBounds(t *testing.T) {
	input := time.Date(2026, 6, 15, 14, 30, 0, 0, time.UTC)
	start, end := getYearBounds(input)

	if start.Month() != time.January || start.Day() != 1 {
		t.Errorf("Year start should be Jan 1, got %v", start)
	}
	if end.Month() != time.December || end.Day() != 31 {
		t.Errorf("Year end should be Dec 31, got %v", end)
	}
	if start.Hour() != 0 || start.Minute() != 0 || start.Second() != 0 {
		t.Errorf("Year start should be at midnight, got %v", start)
	}
	if end.Hour() != 23 || end.Minute() != 59 || end.Second() != 59 {
		t.Errorf("Year end should be at 23:59:59, got %v", end)
	}
}

func TestMultiColumnLayout_Integration(t *testing.T) {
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
		rendered := renderPeriod(report, period, model.GoalWeekly)
		renderedPeriods = append(renderedPeriods, rendered)
	}

	if len(renderedPeriods) != 3 {
		t.Fatalf("Expected 3 rendered periods, got %d", len(renderedPeriods))
	}

	result1 := styles.RenderColumnsInRows(renderedPeriods, 1)
	if result1 == "" {
		t.Error("Single column layout should not be empty")
	}
	weekCount1 := strings.Count(result1, "Week:")
	if weekCount1 != len(renderedPeriods) {
		t.Errorf("Single column should have %d periods, got %d", len(renderedPeriods), weekCount1)
	}

	result2 := styles.RenderColumnsInRows(renderedPeriods, 2)
	if result2 == "" {
		t.Error("Two column layout should not be empty")
	}
	weekCount2 := strings.Count(result2, "Week:")
	if weekCount2 != len(renderedPeriods) {
		t.Errorf("Two column layout should have %d periods, got %d", len(renderedPeriods), weekCount2)
	}

	result3 := styles.RenderColumnsInRows(renderedPeriods, 3)
	if result3 == "" {
		t.Error("Three column layout should not be empty")
	}
	weekCount3 := strings.Count(result3, "Week:")
	if weekCount3 != len(renderedPeriods) {
		t.Errorf("Three column layout should have %d periods, got %d", len(renderedPeriods), weekCount3)
	}

	if len(renderedPeriods) > 0 {
		width := styles.MeasureContent(renderedPeriods[0])
		if width == 0 {
			t.Error("Content width measurement should not be zero")
		}
	}
}
