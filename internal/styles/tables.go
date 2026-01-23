package styles

import (
	"fmt"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/lipgloss/table"
)

// NewStyledTable creates a new table with default styling
func NewStyledTable() *table.Table {
	t := table.New().
		Border(lipgloss.RoundedBorder()).
		BorderStyle(lipgloss.NewStyle().Foreground(BorderColor)).
		StyleFunc(StyleDataRow)

	return t
}

// NewCompactTable creates a table with minimal styling
func NewCompactTable() *table.Table {
	t := table.New().
		Border(lipgloss.NormalBorder()).
		BorderStyle(lipgloss.NewStyle().Foreground(BorderColor)).
		StyleFunc(StyleDataRow)

	return t
}

// NewHighlightTable creates a table with emphasized styling
func NewHighlightTable() *table.Table {
	t := table.New().
		Border(lipgloss.RoundedBorder()).
		BorderStyle(lipgloss.NewStyle().Foreground(BorderHighlight)).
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
		Background(lipgloss.AdaptiveColor{Light: "#F9FAFB", Dark: "#1F2937"})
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

// StyleAlternatingRows returns style with alternating background colors
func StyleAlternatingRows(row, col int) lipgloss.Style {
	if row == -1 {
		return StyleHeaderRow(row, col)
	}

	if row%2 == 0 {
		return lipgloss.NewStyle().
			Foreground(ColorText).
			Padding(0, 1).
			Background(lipgloss.AdaptiveColor{Light: "#F3F4F6", Dark: "#374151"})
	}

	return lipgloss.NewStyle().
		Foreground(ColorText).
		Padding(0, 1)
}

// FormatDuration formats a duration with color coding based on length
func FormatDuration(d time.Duration) string {
	// Round to nearest second
	d = d.Round(time.Second)

	hours := int(d.Hours())
	minutes := int(d.Minutes()) % 60
	seconds := int(d.Seconds()) % 60

	var formatted string
	if hours > 0 {
		formatted = fmt.Sprintf("%dh %dm %ds", hours, minutes, seconds)
	} else if minutes > 0 {
		formatted = fmt.Sprintf("%dm %ds", minutes, seconds)
	} else {
		formatted = fmt.Sprintf("%ds", seconds)
	}

	// Color code based on duration length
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
	d = d.Round(time.Second)

	hours := int(d.Hours())
	minutes := int(d.Minutes()) % 60
	seconds := int(d.Seconds()) % 60

	if hours > 0 {
		return fmt.Sprintf("%dh %dm %ds", hours, minutes, seconds)
	} else if minutes > 0 {
		return fmt.Sprintf("%dm %ds", minutes, seconds)
	}

	return fmt.Sprintf("%ds", seconds)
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

// FormatHours formats hours with appropriate styling
func FormatHours(hours float64) string {
	formatted := fmt.Sprintf("%.2fh", hours)

	if hours >= 8 {
		return SuccessStyle.Render(formatted)
	} else if hours >= 4 {
		return InfoStyle.Render(formatted)
	}

	return ValueStyle.Render(formatted)
}

// FormatTarget formats a target value with consistent styling
func FormatTarget(hours float64) string {
	return MutedStyle.Render(fmt.Sprintf("%.2fh", hours))
}

// FormatProgress formats progress with visual indicator
func FormatProgress(current, target float64) string {
	if target == 0 {
		return MutedStyle.Render("N/A")
	}

	percentage := (current / target) * 100
	return FormatPercentage(percentage)
}
