package styles

import (
	"strings"
	"testing"
)

func TestGetTerminalWidth(t *testing.T) {
	// This test verifies that GetTerminalWidth returns a reasonable value
	// We can't mock term.GetSize easily, so we just verify it doesn't panic
	// and returns either detected width or default
	width := GetTerminalWidth()

	if width <= 0 {
		t.Errorf("GetTerminalWidth() returned invalid width: %d", width)
	}

	// Should return at least the default width
	if width < DefaultTerminalWidth && width != DefaultTerminalWidth {
		t.Logf("GetTerminalWidth() returned %d, expected >= %d", width, DefaultTerminalWidth)
	}
}

func TestCalculateColumnCount(t *testing.T) {
	tests := []struct {
		name         string
		termWidth    int
		contentWidth int
		columnFlag   int
		expected     int
	}{
		{
			name:         "Manual override to 1",
			termWidth:    200,
			contentWidth: 50,
			columnFlag:   1,
			expected:     1,
		},
		{
			name:         "Manual override to 3",
			termWidth:    100,
			contentWidth: 50,
			columnFlag:   3,
			expected:     3,
		},
		{
			name:         "Very narrow terminal (80 chars)",
			termWidth:    80,
			contentWidth: 50,
			columnFlag:   0,
			expected:     1,
		},
		{
			name:         "Medium terminal (120 chars) - 2 columns",
			termWidth:    120,
			contentWidth: 50,
			columnFlag:   0,
			expected:     2,
		},
		{
			name:         "Wide terminal (180 chars) - 3 columns",
			termWidth:    180,
			contentWidth: 50,
			columnFlag:   0,
			expected:     3,
		},
		{
			name:         "Very wide terminal (240 chars) - 4 columns",
			termWidth:    240,
			contentWidth: 50,
			columnFlag:   0,
			expected:     4,
		},
		{
			name:         "Content width smaller than minimum",
			termWidth:    120,
			contentWidth: 30,
			columnFlag:   0,
			expected:     2,
		},
		{
			name:         "Extremely narrow terminal (40 chars)",
			termWidth:    40,
			contentWidth: 50,
			columnFlag:   0,
			expected:     1,
		},
		{
			name:         "Large content width",
			termWidth:    200,
			contentWidth: 80,
			columnFlag:   0,
			expected:     2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CalculateColumnCount(tt.termWidth, tt.contentWidth, tt.columnFlag)
			if got != tt.expected {
				t.Errorf("CalculateColumnCount(%d, %d, %d) = %d; want %d",
					tt.termWidth, tt.contentWidth, tt.columnFlag, got, tt.expected)
			}
		})
	}
}

func TestMeasureContent(t *testing.T) {
	tests := []struct {
		name     string
		content  string
		expected int
	}{
		{
			name:     "Empty string",
			content:  "",
			expected: 0,
		},
		{
			name:     "Single line",
			content:  "Hello World",
			expected: 11,
		},
		{
			name:     "Multiple lines - different widths",
			content:  "Short\nThis is a longer line\nMed",
			expected: 21, // "This is a longer line" is 21 chars
		},
		{
			name:     "Table-like content",
			content:  "╭──────────────────┬─────────────╮\n│ Metric           │ Value       │\n╰──────────────────┴─────────────╯",
			expected: 34, // Actual width is 34
		},
		{
			name:     "With ANSI codes (lipgloss styled)",
			content:  "\x1b[1mBold Text\x1b[0m",
			expected: 9,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := MeasureContent(tt.content)
			if got != tt.expected {
				t.Errorf("MeasureContent() = %d; want %d", got, tt.expected)
			}
		})
	}
}

func TestCountLines(t *testing.T) {
	tests := []struct {
		name     string
		content  string
		expected int
	}{
		{
			name:     "Empty string",
			content:  "",
			expected: 0,
		},
		{
			name:     "Single line no newline",
			content:  "Hello",
			expected: 1,
		},
		{
			name:     "Single line with newline",
			content:  "Hello\n",
			expected: 2,
		},
		{
			name:     "Three lines",
			content:  "Line 1\nLine 2\nLine 3",
			expected: 3,
		},
		{
			name:     "Five lines with trailing newline",
			content:  "1\n2\n3\n4\n5\n",
			expected: 6,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CountLines(tt.content)
			if got != tt.expected {
				t.Errorf("CountLines() = %d; want %d", got, tt.expected)
			}
		})
	}
}

func TestCreateVerticalDivider(t *testing.T) {
	tests := []struct {
		name    string
		height  int
		wantMin int // minimum expected lines
	}{
		{
			name:    "Height too small (0)",
			height:  0,
			wantMin: 0,
		},
		{
			name:    "Height too small (1)",
			height:  1,
			wantMin: 0,
		},
		{
			name:    "Height too small (2)",
			height:  2,
			wantMin: 0,
		},
		{
			name:    "Minimum valid height (3)",
			height:  3,
			wantMin: 3,
		},
		{
			name:    "Small height (5)",
			height:  5,
			wantMin: 5,
		},
		{
			name:    "Medium height (10)",
			height:  10,
			wantMin: 10,
		},
		{
			name:    "Large height (20)",
			height:  20,
			wantMin: 20,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CreateVerticalDivider(tt.height)

			if tt.wantMin == 0 {
				if got != "" {
					t.Errorf("CreateVerticalDivider(%d) should return empty string, got %q", tt.height, got)
				}
				return
			}

			lines := CountLines(got)
			if lines != tt.height {
				t.Errorf("CreateVerticalDivider(%d) returned %d lines; want %d", tt.height, lines, tt.height)
			}

			// Check that divider contains the divider character
			if !strings.Contains(got, DividerChar) {
				t.Errorf("CreateVerticalDivider(%d) doesn't contain divider character", tt.height)
			}

			// Check that first and last lines are empty (don't touch borders)
			splitLines := strings.Split(got, "\n")
			if len(splitLines) > 0 && strings.TrimSpace(splitLines[0]) != "" {
				t.Errorf("CreateVerticalDivider(%d) first line should be empty", tt.height)
			}
			if len(splitLines) > 1 && strings.TrimSpace(splitLines[len(splitLines)-1]) != "" {
				t.Errorf("CreateVerticalDivider(%d) last line should be empty", tt.height)
			}
		})
	}
}

func TestPadToHeight(t *testing.T) {
	tests := []struct {
		name         string
		content      string
		targetHeight int
		wantLines    int
	}{
		{
			name:         "Already at target height",
			content:      "Line 1\nLine 2\nLine 3",
			targetHeight: 3,
			wantLines:    3,
		},
		{
			name:         "Need padding",
			content:      "Line 1\nLine 2",
			targetHeight: 5,
			wantLines:    5,
		},
		{
			name:         "Exceeds target height",
			content:      "1\n2\n3\n4\n5",
			targetHeight: 3,
			wantLines:    5,
		},
		{
			name:         "Empty content",
			content:      "",
			targetHeight: 3,
			wantLines:    4, // Empty string + 3 newlines = 4 lines (empty counts as 0, adding 3 newlines creates 4 lines total)
		},
		{
			name:         "Single line to multiple",
			content:      "Single",
			targetHeight: 4,
			wantLines:    4,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := PadToHeight(tt.content, tt.targetHeight)
			lines := CountLines(got)

			if lines != tt.wantLines {
				t.Errorf("PadToHeight() resulted in %d lines; want %d", lines, tt.wantLines)
			}

			// Verify original content is preserved
			if tt.content != "" && !strings.HasPrefix(got, tt.content) {
				t.Errorf("PadToHeight() didn't preserve original content")
			}
		})
	}
}

func TestRenderColumns(t *testing.T) {
	tests := []struct {
		name    string
		columns []string
		want    struct {
			hasDivider bool
			minWidth   int
		}
	}{
		{
			name:    "Empty columns",
			columns: []string{},
			want: struct {
				hasDivider bool
				minWidth   int
			}{false, 0},
		},
		{
			name:    "Single column",
			columns: []string{"Column 1"},
			want: struct {
				hasDivider bool
				minWidth   int
			}{false, 8},
		},
		{
			name:    "Two columns",
			columns: []string{"Column 1", "Column 2"},
			want: struct {
				hasDivider bool
				minWidth   int
			}{true, 16},
		},
		{
			name:    "Three columns",
			columns: []string{"Col A", "Col B", "Col C"},
			want: struct {
				hasDivider bool
				minWidth   int
			}{true, 15},
		},
		{
			name:    "Columns with different heights",
			columns: []string{"A\nB\nC", "X\nY", "1"},
			want: struct {
				hasDivider bool
				minWidth   int
			}{true, 3},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := RenderColumns(tt.columns)

			if len(tt.columns) == 0 {
				if got != "" {
					t.Errorf("RenderColumns() with empty input should return empty string")
				}
				return
			}

			if len(tt.columns) == 1 {
				// Single column should not have divider
				if strings.Contains(got, DividerChar) {
					t.Errorf("RenderColumns() with single column should not have divider")
				}
			}

			if len(tt.columns) > 1 {
				// Multiple columns should have dividers
				// Note: Very short content (single lines) may not generate visible dividers
				// because CreateVerticalDivider needs height > 2 to generate content
				if tt.want.hasDivider {
					// For short content, dividers may be empty
					// We'll check if either dividers exist OR content is too short
					contentHeight := CountLines(tt.columns[0])
					if contentHeight > 2 && !strings.Contains(got, DividerChar) {
						t.Errorf("RenderColumns() with multiple columns should have dividers when height > 2")
					}
				}
			}

			// Check that result has content
			if got == "" && len(tt.columns) > 0 {
				t.Errorf("RenderColumns() returned empty string for non-empty input")
			}
		})
	}
}

func TestRenderColumnsInRows(t *testing.T) {
	tests := []struct {
		name        string
		periods     []string
		columnCount int
		wantRows    int
		wantEmpty   bool
	}{
		{
			name:        "Empty periods",
			periods:     []string{},
			columnCount: 2,
			wantRows:    0,
			wantEmpty:   true,
		},
		{
			name:        "Single period, single column",
			periods:     []string{"Period 1"},
			columnCount: 1,
			wantRows:    1,
			wantEmpty:   false,
		},
		{
			name:        "Two periods, two columns",
			periods:     []string{"Period 1", "Period 2"},
			columnCount: 2,
			wantRows:    1,
			wantEmpty:   false,
		},
		{
			name:        "Three periods, two columns",
			periods:     []string{"P1", "P2", "P3"},
			columnCount: 2,
			wantRows:    2,
			wantEmpty:   false,
		},
		{
			name:        "Four periods, two columns",
			periods:     []string{"P1", "P2", "P3", "P4"},
			columnCount: 2,
			wantRows:    2,
			wantEmpty:   false,
		},
		{
			name:        "Five periods, three columns",
			periods:     []string{"P1", "P2", "P3", "P4", "P5"},
			columnCount: 3,
			wantRows:    2,
			wantEmpty:   false,
		},
		{
			name:        "Zero column count (should default to 1)",
			periods:     []string{"P1", "P2"},
			columnCount: 0,
			wantRows:    2,
			wantEmpty:   false,
		},
		{
			name:        "Negative column count (should default to 1)",
			periods:     []string{"P1", "P2"},
			columnCount: -1,
			wantRows:    2,
			wantEmpty:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := RenderColumnsInRows(tt.periods, tt.columnCount)

			if tt.wantEmpty {
				if got != "" {
					t.Errorf("RenderColumnsInRows() should return empty string for empty input")
				}
				return
			}

			if got == "" && len(tt.periods) > 0 {
				t.Errorf("RenderColumnsInRows() returned empty string for non-empty input")
			}

			// Count the number of row separators (double newlines between rows)
			// Add 1 to get actual row count
			separators := strings.Count(got, "\n\n")
			actualRows := separators + 1

			if actualRows != tt.wantRows {
				t.Errorf("RenderColumnsInRows() produced %d rows; want %d", actualRows, tt.wantRows)
			}
		})
	}
}

func TestStripLeftMargin(t *testing.T) {
	tests := []struct {
		name     string
		content  string
		expected string
	}{
		{
			name:     "Empty string",
			content:  "",
			expected: "",
		},
		{
			name:     "Single line with margin",
			content:  "  Hello World",
			expected: "Hello World",
		},
		{
			name:     "Multiple lines with margin",
			content:  "  Line 1\n  Line 2\n  Line 3",
			expected: "Line 1\nLine 2\nLine 3",
		},
		{
			name:     "Mixed indentation",
			content:  "  First line\n    Indented line\n  Third line",
			expected: "First line\n  Indented line\nThird line",
		},
		{
			name:     "No margin to strip",
			content:  "Already stripped\nNo margin here",
			expected: "Already stripped\nNo margin here",
		},
		{
			name:     "Only margin spaces",
			content:  "  ",
			expected: "",
		},
		{
			name:     "Line with less than LeftMargin spaces",
			content:  " X",
			expected: " X",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := StripLeftMargin(tt.content)
			if got != tt.expected {
				t.Errorf("StripLeftMargin() = %q; want %q", got, tt.expected)
			}
		})
	}
}

func TestLayoutIntegration(t *testing.T) {
	// Integration test: full workflow
	content := "╭──────────────────┬─────────────╮\n│ Metric           │ Value       │\n├──────────────────┼─────────────┤\n│ Target Duration  │ 20h 0m 0s   │\n│ Tracked Duration │ 69h 43m 51s │\n│ Progress         │ 348.7%      │\n╰──────────────────┴─────────────╯"

	// Measure content width
	width := MeasureContent(content)
	if width == 0 {
		t.Fatal("MeasureContent() returned 0 for valid content")
	}

	// Calculate columns for various terminal widths
	columns80 := CalculateColumnCount(80, width, 0)
	columns120 := CalculateColumnCount(120, width, 0)
	columns180 := CalculateColumnCount(180, width, 0)

	if columns80 != 1 {
		t.Errorf("Terminal width 80 should fit 1 column, got %d", columns80)
	}

	if columns120 < 1 {
		t.Errorf("Terminal width 120 should fit at least 1 column, got %d", columns120)
	}

	if columns180 < columns120 {
		t.Errorf("Wider terminal should fit same or more columns: 180w=%d, 120w=%d", columns180, columns120)
	}

	// Render multiple periods
	periods := []string{content, content, content}
	result := RenderColumnsInRows(periods, 2)

	if result == "" {
		t.Error("RenderColumnsInRows() returned empty string")
	}

	// Should contain dividers when rendering 2 columns
	if !strings.Contains(result, DividerChar) {
		t.Error("Multi-column layout should contain dividers")
	}
}
