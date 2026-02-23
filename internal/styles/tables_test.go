package styles

import (
	"strings"
	"testing"
	"time"
)

func TestNewStyledTable(t *testing.T) {
	table := NewStyledTable()
	if table == nil {
		t.Fatal("NewStyledTable returned nil")
	}
}

func TestNewHighlightTable(t *testing.T) {
	table := NewHighlightTable()
	if table == nil {
		t.Fatal("NewHighlightTable returned nil")
	}
}

func TestStyleHeaderRow(t *testing.T) {
	style := StyleHeaderRow(0, 0)
	rendered := style.Render("Header")
	if rendered == "" {
		t.Error("StyleHeaderRow failed to render text")
	}
}

func TestStyleDataRow(t *testing.T) {
	tests := []struct {
		name string
		row  int
		col  int
	}{
		{"Header row", 0, 0},
		{"Even data row", 2, 0},
		{"Odd data row", 3, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			style := StyleDataRow(tt.row, tt.col)
			rendered := style.Render("Data")
			if rendered == "" {
				t.Errorf("StyleDataRow failed to render text for %s", tt.name)
			}
		})
	}
}

func TestStyleHighlightRow(t *testing.T) {
	tests := []struct {
		name string
		row  int
		col  int
	}{
		{"Header row", 0, 0},
		{"Data row", 1, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			style := StyleHighlightRow(tt.row, tt.col)
			rendered := style.Render("Data")
			if rendered == "" {
				t.Errorf("StyleHighlightRow failed to render text for %s", tt.name)
			}
		})
	}
}

func TestFormatDuration(t *testing.T) {
	tests := []struct {
		name     string
		duration time.Duration
		contains string
	}{
		{
			name:     "Hours, minutes, seconds",
			duration: 2*time.Hour + 30*time.Minute + 45*time.Second,
			contains: "2h 30m 45s",
		},
		{
			name:     "Minutes and seconds",
			duration: 15*time.Minute + 30*time.Second,
			contains: "15m 30s",
		},
		{
			name:     "Only seconds",
			duration: 45 * time.Second,
			contains: "45s",
		},
		{
			name:     "Long duration (8+ hours)",
			duration: 10 * time.Hour,
			contains: "10h 0m 0s",
		},
		{
			name:     "Zero duration",
			duration: 0,
			contains: "0s",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FormatDuration(tt.duration)
			if result == "" {
				t.Error("FormatDuration returned empty string")
			}
			if !strings.Contains(result, tt.contains) {
				t.Errorf("FormatDuration(%v) should contain %q, got %q", tt.duration, tt.contains, result)
			}
		})
	}
}

func TestFormatDurationSimple(t *testing.T) {
	tests := []struct {
		name     string
		duration time.Duration
		want     string
	}{
		{
			name:     "Hours, minutes, seconds",
			duration: 2*time.Hour + 30*time.Minute + 45*time.Second,
			want:     "2h 30m 45s",
		},
		{
			name:     "Minutes and seconds",
			duration: 15*time.Minute + 30*time.Second,
			want:     "15m 30s",
		},
		{
			name:     "Only seconds",
			duration: 45 * time.Second,
			want:     "45s",
		},
		{
			name:     "Zero duration",
			duration: 0,
			want:     "0s",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FormatDurationSimple(tt.duration)
			if result != tt.want {
				t.Errorf("FormatDurationSimple(%v) = %q, want %q", tt.duration, result, tt.want)
			}
		})
	}
}

func TestFormatPercentage(t *testing.T) {
	tests := []struct {
		name     string
		value    float64
		contains string
	}{
		{
			name:     "High percentage (success)",
			value:    95.5,
			contains: "95.5%",
		},
		{
			name:     "Medium percentage (muted)",
			value:    75.0,
			contains: "75.0%",
		},
		{
			name:     "Low percentage (warning)",
			value:    25.0,
			contains: "25.0%",
		},
		{
			name:     "Zero percentage",
			value:    0.0,
			contains: "0.0%",
		},
		{
			name:     "Over 100%",
			value:    125.5,
			contains: "125.5%",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FormatPercentage(tt.value)
			if result == "" {
				t.Error("FormatPercentage returned empty string")
			}
			if !strings.Contains(result, tt.contains) {
				t.Errorf("FormatPercentage(%v) should contain %q, got %q", tt.value, tt.contains, result)
			}
		})
	}
}

func TestTableCreationWithData(t *testing.T) {
	table := NewStyledTable()
	table.Headers("Name", "Value", "Status")
	table.Row("Item 1", "100", "Active")
	table.Row("Item 2", "200", "Inactive")

	result := table.Render()
	if result == "" {
		t.Error("Table render returned empty string")
	}

	if !strings.Contains(result, "Name") {
		t.Error("Table should contain header 'Name'")
	}
	if !strings.Contains(result, "Item 1") {
		t.Error("Table should contain row data 'Item 1'")
	}
}

func TestRenderTable(t *testing.T) {
	table := NewStyledTable()
	table.Headers("Col1", "Col2")
	table.Row("Value1", "Value2")

	result := RenderTable(table)
	if result == "" {
		t.Error("RenderTable returned empty string")
	}

	if !strings.Contains(result, "Col1") {
		t.Error("RenderTable should contain header 'Col1'")
	}
	if !strings.Contains(result, "Value1") {
		t.Error("RenderTable should contain row data 'Value1'")
	}
}

func TestRenderTableWithMargin(t *testing.T) {
	table := NewStyledTable()
	table.Headers("Test")
	table.Row("Data")

	rendered := RenderTable(table)
	lines := strings.Split(rendered, "\n")

	// All lines should have left padding
	for i, line := range lines {
		if line != "" && !strings.HasPrefix(line, "  ") {
			t.Errorf("Line %d should have left padding: %q", i, line)
		}
	}
}
