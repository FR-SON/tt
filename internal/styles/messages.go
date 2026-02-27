package styles

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// marginStyle adds consistent left margin to all text output
var marginStyle = lipgloss.NewStyle().MarginLeft(LeftMargin)

// Unicode symbols for visual feedback
const (
	IconSuccess = "✓"
	IconError   = "✗"
	IconWarning = "⚠"
	IconInfo    = "ℹ"
	IconArrow   = "→"
	IconBullet  = "•"
	IconTimer   = "⏱"
	IconCheck   = "✔"
)

// Success formats a success message with icon
func Success(msg string) string {
	icon := SuccessStyle.Render(IconSuccess)
	text := SuccessStyle.Render(msg)
	return marginStyle.Render(fmt.Sprintf("%s %s", icon, text))
}

// Error formats an error message with icon
func Error(msg string) string {
	icon := ErrorStyle.Render(IconError)
	text := ErrorStyle.Render(msg)
	return marginStyle.Render(fmt.Sprintf("%s %s", icon, text))
}

// Warning formats a warning message with icon
func Warning(msg string) string {
	icon := WarningStyle.Render(IconWarning)
	text := WarningStyle.Render(msg)
	return marginStyle.Render(fmt.Sprintf("%s %s", icon, text))
}

// Info formats an info message with icon
func Info(msg string) string {
	icon := InfoStyle.Render(IconInfo)
	text := InfoStyle.Render(msg)
	return marginStyle.Render(fmt.Sprintf("%s %s", icon, text))
}

// Highlight formats a key-value pair with styling
func Highlight(key, value string) string {
	k := LabelStyle.Render(key + ":")
	v := HighlightStyle.Render(value)
	return marginStyle.Render(fmt.Sprintf("%s %s", k, v))
}

// Separator returns a horizontal separator line
func Separator(width int) string {
	if width <= 0 {
		width = 50
	}
	return marginStyle.Render(MutedStyle.Render(strings.Repeat("─", width)))
}

// Title formats a prominent title
func Title(text string) string {
	return marginStyle.Render(TitleStyle.Render(text))
}

// Header formats a section header
func Header(text string) string {
	return marginStyle.Render(HeaderStyle.Render(text))
}

// SubHeader formats a subsection header (less prominent than Header)
func SubHeader(text string) string {
	return marginStyle.Render(SubHeaderStyle.Render(text))
}

// Subtle formats subtle metadata text (normal weight, muted color)
func Subtle(text string) string {
	return marginStyle.Render(SubtleStyle.Render(text))
}

// Muted formats muted/secondary text
func Muted(text string) string {
	return marginStyle.Render(MutedStyle.Render(text))
}

// Bold formats bold text with primary color
func Bold(text string) string {
	return marginStyle.Render(HighlightStyle.Render(text))
}

// Timer formats a timer indicator
func Timer(text string) string {
	icon := HighlightStyle.Render(IconTimer)
	return marginStyle.Render(fmt.Sprintf("%s %s", icon, text))
}
