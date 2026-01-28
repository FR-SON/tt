package styles

import (
	"os"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"golang.org/x/term"
)

const (
	MinColumnWidth       = 50
	DefaultTerminalWidth = 80
	// DividerSpacing is the space on each side of the divider
	DividerSpacing = 2
	DividerChar    = "│"
)

func GetTerminalWidth() int {
	width, _, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil || width <= 0 {
		return DefaultTerminalWidth
	}
	return width
}

func CalculateColumnCount(termWidth, contentWidth, columnFlag int) int {
	if columnFlag > 0 {
		return columnFlag
	}

	if contentWidth < MinColumnWidth {
		contentWidth = MinColumnWidth
	}

	// Account for left margin on both sides
	availableWidth := termWidth - (LeftMargin * 2)
	dividerWidth := 1 + (DividerSpacing * 2)

	columns := 1
	totalWidth := contentWidth

	// Try adding columns until running out of space
	for {
		nextColumnWidth := totalWidth + dividerWidth + contentWidth
		if nextColumnWidth <= availableWidth {
			columns++
			totalWidth = nextColumnWidth
		} else {
			break
		}
	}

	return columns
}

// MeasureContent returns the display width of content (without ANSI codes)
func MeasureContent(content string) int {
	if content == "" {
		return 0
	}

	lines := strings.Split(content, "\n")
	maxWidth := 0

	for _, line := range lines {
		width := lipgloss.Width(line)
		if width > maxWidth {
			maxWidth = width
		}
	}

	return maxWidth
}

// CountLines returns the number of lines in the content
func CountLines(content string) int {
	if content == "" {
		return 0
	}
	return strings.Count(content, "\n") + 1
}

// StripLeftMargin removes the left margin from rendered content
// This is used when combining columns to avoid double-margin
func StripLeftMargin(content string) string {
	if content == "" {
		return ""
	}

	lines := strings.Split(content, "\n")
	result := make([]string, len(lines))

	marginStr := strings.Repeat(" ", LeftMargin)
	for i, line := range lines {
		if strings.HasPrefix(line, marginStr) {
			result[i] = line[LeftMargin:]
		} else {
			result[i] = line
		}
	}

	return strings.Join(result, "\n")
}

func CreateVerticalDivider(height int) string {
	if height <= 2 {
		return ""
	}

	dividerHeight := height - 2

	if dividerHeight <= 0 {
		return ""
	}

	dividerStyle := lipgloss.NewStyle().
		Foreground(ColorMuted)

	var lines []string
	lines = append(lines, "")

	// Divider lines
	for i := 0; i < dividerHeight; i++ {
		lines = append(lines, dividerStyle.Render(DividerChar))
	}

	lines = append(lines, "")

	return strings.Join(lines, "\n")
}

func PadToHeight(content string, targetHeight int) string {
	currentHeight := CountLines(content)

	if currentHeight >= targetHeight {
		return content
	}

	padding := targetHeight - currentHeight
	paddingLines := strings.Repeat("\n", padding)

	return content + paddingLines
}

// RenderColumns renders multiple columns side-by-side with dividers
// If only one column, returns it without dividers
func RenderColumns(columns []string) string {
	if len(columns) == 0 {
		return ""
	}

	// Single column: no dividers, just return as-is (already has margin)
	if len(columns) == 1 {
		return columns[0]
	}

	// For multiple columns: strip left margin from each column to avoid asymmetry
	// We'll add it back only to the leftmost column
	strippedColumns := make([]string, len(columns))
	for i, col := range columns {
		strippedColumns[i] = StripLeftMargin(col)
	}

	// Find maximum height across all columns
	maxHeight := 0
	for _, col := range strippedColumns {
		height := CountLines(col)
		if height > maxHeight {
			maxHeight = height
		}
	}

	// Pad all columns to same height
	paddedColumns := make([]string, len(strippedColumns))
	for i, col := range strippedColumns {
		paddedColumns[i] = PadToHeight(col, maxHeight)
	}

	// Create dividers with proper height
	divider := CreateVerticalDivider(maxHeight)
	dividerWithSpacing := lipgloss.NewStyle().
		PaddingLeft(DividerSpacing).
		PaddingRight(DividerSpacing).
		Render(divider)

	// Join columns with dividers
	parts := []string{}
	for i, col := range paddedColumns {
		parts = append(parts, col)

		// Add divider after each column except the last
		if i < len(paddedColumns)-1 {
			parts = append(parts, dividerWithSpacing)
		}
	}

	result := lipgloss.JoinHorizontal(lipgloss.Top, parts...)

	// Add left margin only to the entire row (not individual columns anymore)
	return lipgloss.NewStyle().
		PaddingLeft(LeftMargin).
		Render(result)
}

func RenderColumnsInRows(periods []string, columnCount int) string {
	if len(periods) == 0 {
		return ""
	}

	if columnCount <= 0 {
		columnCount = 1
	}

	var rows []string

	for i := 0; i < len(periods); i += columnCount {
		end := i + columnCount
		if end > len(periods) {
			end = len(periods)
		}

		rowColumns := periods[i:end]
		renderedRow := RenderColumns(rowColumns)
		rows = append(rows, renderedRow)
	}

	return strings.Join(rows, "\n\n")
}
