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

// KeyValue formats a key-value pair with arrow
func KeyValue(key, value string) string {
	k := LabelStyle.Render(key)
	arrow := MutedStyle.Render(IconArrow)
	v := ValueStyle.Render(value)
	return marginStyle.Render(fmt.Sprintf("%s %s %s", k, arrow, v))
}

// Box creates a bordered box with title and content
func Box(title, content string) string {
	titleStyled := HeaderStyle.Render(title)

	boxStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ColorPrimary).
		Padding(0, 1).
		Margin(1, 0, 1, LeftMargin)

	fullContent := fmt.Sprintf("%s\n%s", titleStyled, content)
	return boxStyle.Render(fullContent)
}

// SuccessBox creates a success-styled box
func SuccessBox(title, content string) string {
	icon := SuccessStyle.Render(IconSuccess)
	titleStyled := SuccessStyle.Render(title)

	boxStyle := SuccessBoxStyle.MarginLeft(LeftMargin)
	fullContent := fmt.Sprintf("%s %s\n%s", icon, titleStyled, content)
	return boxStyle.Render(fullContent)
}

// ErrorBox creates an error-styled box
func ErrorBox(title, content string) string {
	icon := ErrorStyle.Render(IconError)
	titleStyled := ErrorStyle.Render(title)

	boxStyle := ErrorBoxStyle.MarginLeft(LeftMargin)
	fullContent := fmt.Sprintf("%s %s\n%s", icon, titleStyled, content)
	return boxStyle.Render(fullContent)
}

// WarningBox creates a warning-styled box
func WarningBox(title, content string) string {
	icon := WarningStyle.Render(IconWarning)
	titleStyled := WarningStyle.Render(title)

	boxStyle := WarningBoxStyle.MarginLeft(LeftMargin)
	fullContent := fmt.Sprintf("%s %s\n%s", icon, titleStyled, content)
	return boxStyle.Render(fullContent)
}

// InfoBox creates an info-styled box
func InfoBox(title, content string) string {
	icon := InfoStyle.Render(IconInfo)
	titleStyled := InfoStyle.Render(title)

	boxStyle := InfoBoxStyle.MarginLeft(LeftMargin)
	fullContent := fmt.Sprintf("%s %s\n%s", icon, titleStyled, content)
	return boxStyle.Render(fullContent)
}

// Bullet formats a bullet point
func Bullet(text string) string {
	bullet := MutedStyle.Render(IconBullet)
	return marginStyle.Render(fmt.Sprintf("%s %s", bullet, text))
}

// List formats a list of items with bullets
func List(items []string) string {
	if len(items) == 0 {
		return ""
	}
	var lines []string
	for _, item := range items {
		bullet := MutedStyle.Render(IconBullet)
		lines = append(lines, fmt.Sprintf("%s %s", bullet, item))
	}
	return marginStyle.Render(strings.Join(lines, "\n"))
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
