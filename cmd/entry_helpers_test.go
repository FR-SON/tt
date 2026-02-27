package cmd

import (
	"strings"
	"testing"
	"time"

	"github.com/fr-son/tt/internal/model"
)

func TestFormatEntryForSelection(t *testing.T) {
	start := time.Date(2026, 1, 15, 9, 0, 0, 0, time.UTC)
	end := time.Date(2026, 1, 15, 10, 30, 0, 0, time.UTC)

	tests := []struct {
		name     string
		entry    model.EntryWithProject
		contains []string
	}{
		{
			name: "completed entry",
			entry: model.EntryWithProject{
				ID:          42,
				ProjectName: "MyProject",
				StartTime:   start,
				EndTime:     &end,
			},
			contains: []string{"42", "MyProject", "2026-01-15", "09:00", "10:30", "1h 30m 0s"},
		},
		{
			name: "active entry (nil end)",
			entry: model.EntryWithProject{
				ID:          7,
				ProjectName: "ActiveProject",
				StartTime:   start,
				EndTime:     nil,
			},
			contains: []string{"7", "ActiveProject", "active"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := formatEntryForSelection(tt.entry)
			for _, want := range tt.contains {
				if !strings.Contains(got, want) {
					t.Errorf("formatEntryForSelection output %q does not contain %q", got, want)
				}
			}
		})
	}
}
