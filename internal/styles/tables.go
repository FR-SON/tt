package styles

import (
	"fmt"
	"time"

	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/table"
	"github.com/fr-son/tt/internal/formatter"
)

func NewStyledTable() *table.Table {
	t := table.New().
		Border(lipgloss.RoundedBorder()).
		BorderStyle(lipgloss.NewStyle().Foreground(ColorBorder)).
		StyleFunc(StyleDataRow)

	return t
}

func NewHighlightTable() *table.Table {
	t := table.New().
		Border(lipgloss.RoundedBorder()).
		BorderStyle(lipgloss.NewStyle().Foreground(ColorBorderHighlight)).
		StyleFunc(StyleHighlightRow)

	return t
}

func RenderTable(t *table.Table) string {
	rendered := t.Render()
	return lipgloss.NewStyle().PaddingLeft(LeftMargin).Render(rendered)
}

func StyleHeaderRow(row, col int) lipgloss.Style {
	return lipgloss.NewStyle().
		Foreground(ColorPrimary).
		Bold(true).
		Padding(0, 1)
}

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

func StyleHighlightRow(row, col int) lipgloss.Style {
	if row == -1 {
		return StyleHeaderRow(row, col)
	}

	// All data rows use normal text style, not highlighted
	return lipgloss.NewStyle().
		Foreground(ColorText).
		Padding(0, 1)
}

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

func FormatPercentage(val float64) string {
	formatted := fmt.Sprintf("%.1f%%", val)

	if val >= 90 {
		return SuccessStyle.Render(formatted)
	} else if val >= 50 {
		return MutedStyle.Render(formatted)
	}

	return WarningStyle.Render(formatted)
}
