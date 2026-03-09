package cmd

import (
	"testing"
	"time"

	"github.com/fr-son/tt/internal/model"
)

func TestFormatProjectForSelection(t *testing.T) {
	tests := []struct {
		name     string
		project  model.Project
		expected string
	}{
		{
			name: "with weekly goal",
			project: model.Project{
				Name:          "My Project",
				GoalDuration:  40 * time.Hour,
				GoalTimeframe: model.GoalWeekly,
			},
			expected: "My Project | 40.0h Weekly",
		},
		{
			name: "with daily goal",
			project: model.Project{
				Name:          "Daily Task",
				GoalDuration:  8 * time.Hour,
				GoalTimeframe: model.GoalDaily,
			},
			expected: "Daily Task | 8.0h Daily",
		},
		{
			name: "no goal",
			project: model.Project{
				Name:          "No Goal",
				GoalDuration:  0,
				GoalTimeframe: model.GoalWeekly,
			},
			expected: "No Goal | no goal",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := formatProjectForSelection(tt.project)
			if got != tt.expected {
				t.Errorf("formatProjectForSelection() = %q, want %q", got, tt.expected)
			}
		})
	}
}

func TestFormatDurationForEdit(t *testing.T) {
	tests := []struct {
		name     string
		duration time.Duration
		expected string
	}{
		{"40 hours", 40 * time.Hour, "40h"},
		{"1h30m", 1*time.Hour + 30*time.Minute, "1h30m"},
		{"zero", 0, ""},
		{"8 hours", 8 * time.Hour, "8h"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := formatDurationForEdit(tt.duration)
			if got != tt.expected {
				t.Errorf("formatDurationForEdit() = %q, want %q", got, tt.expected)
			}
		})
	}
}
