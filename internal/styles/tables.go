package styles

import (
	"fmt"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/lipgloss/table"
	"github.com/fr-son/tt/internal/formatter"
)

// NewStyledTable creates a new table with default styling
func NewStyledTable() *table.Table {
	t := table.New().
		Border(lipgloss.RoundedBorder()).
		BorderStyle(lipgloss.NewStyle().Foreground(ColorBorder)).
		StyleFunc(StyleDataRow)

	return t
}

// NewHighlightTable creates a table with emphasized styling
func NewHighlightTable() *table.Table {
	t := table.New().
		Border(lipgloss.RoundedBorder()).
		BorderStyle(lipgloss.NewStyle().Foreground(ColorBorderHighlight)).
		StyleFunc(StyleHighlightRow)

	return t
}

// RenderTable renders a table with consistent left padding
func RenderTable(t *table.Table) string {
	rendered := t.Render()
	return lipgloss.NewStyle().PaddingLeft(LeftMargin).Render(rendered)
}

// StyleHeaderRow returns style for table header cells
func StyleHeaderRow(row, col int) lipgloss.Style {
	return lipgloss.NewStyle().
		Foreground(ColorPrimary).
		Bold(true).
		Padding(0, 1)
}

// StyleDataRow returns style for regular data cells with alternating row colors
func StyleDataRow(row, col int) lipgloss.Style {
	if row == -1 {
		// Header row
		return StyleHeaderRow(row, col)
	}

	// Alternating row colors for better readability
	if row%2 == 0 {
		return lipgloss.NewStyle().
			Foreground(ColorText).
			Padding(0, 1)
	}

	return lipgloss.NewStyle().
		Foreground(ColorText).
		Padding(0, 1).
		Background(ColorSurface)
}

// StyleHighlightRow returns style for highlighted rows
func StyleHighlightRow(row, col int) lipgloss.Style {
	if row == -1 {
		return StyleHeaderRow(row, col)
	}

	// All data rows use normal text style, not highlighted
	return lipgloss.NewStyle().
		Foreground(ColorText).
		Padding(0, 1)
}

// FormatDuration formats a duration with color coding based on length
func FormatDuration(d time.Duration) string {
	formatted := formatter.FormatDurationSimple(d)

	hours := int(d.Round(time.Second).Hours())

	if hours >= 8 {
		return SuccessStyle.Render(formatted)
	} else if hours >= 4 {
		return InfoStyle.Render(formatted)
	} else if hours >= 1 {
		return ValueStyle.Render(formatted)
	}

	return MutedStyle.Render(formatted)
}

// FormatDurationSimple formats a duration without color
func FormatDurationSimple(d time.Duration) string {
	return formatter.FormatDurationSimple(d)
}

// FormatPercentage formats a percentage with color coding based on value
func FormatPercentage(val float64) string {
	formatted := fmt.Sprintf("%.1f%%", val)

	if val >= 90 {
		return SuccessStyle.Render(formatted)
	} else if val >= 50 {
		return MutedStyle.Render(formatted)
	}

	return WarningStyle.Render(formatted)
}

