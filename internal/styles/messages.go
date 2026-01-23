package styles

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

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
	return fmt.Sprintf("%s %s", icon, text)
}

// Error formats an error message with icon
func Error(msg string) string {
	icon := ErrorStyle.Render(IconError)
	text := ErrorStyle.Render(msg)
	return fmt.Sprintf("%s %s", icon, text)
}

// Warning formats a warning message with icon
func Warning(msg string) string {
	icon := WarningStyle.Render(IconWarning)
	text := WarningStyle.Render(msg)
	return fmt.Sprintf("%s %s", icon, text)
}

// Info formats an info message with icon
func Info(msg string) string {
	icon := InfoStyle.Render(IconInfo)
	text := InfoStyle.Render(msg)
	return fmt.Sprintf("%s %s", icon, text)
}

// Highlight formats a key-value pair with styling
func Highlight(key, value string) string {
	k := LabelStyle.Render(key + ":")
	v := HighlightStyle.Render(value)
	return fmt.Sprintf("%s %s", k, v)
}

// KeyValue formats a key-value pair with arrow
func KeyValue(key, value string) string {
	k := LabelStyle.Render(key)
	arrow := MutedStyle.Render(IconArrow)
	v := ValueStyle.Render(value)
	return fmt.Sprintf("%s %s %s", k, arrow, v)
}

// Box creates a bordered box with title and content
func Box(title, content string) string {
	titleStyled := HeaderStyle.Render(title)

	boxStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ColorPrimary).
		Padding(0, 1).
		Margin(1, 0)

	fullContent := fmt.Sprintf("%s\n%s", titleStyled, content)
	return boxStyle.Render(fullContent)
}

// SuccessBox creates a success-styled box
func SuccessBox(title, content string) string {
	icon := SuccessStyle.Render(IconSuccess)
	titleStyled := SuccessStyle.Render(title)

	fullContent := fmt.Sprintf("%s %s\n%s", icon, titleStyled, content)
	return SuccessBoxStyle.Render(fullContent)
}

// ErrorBox creates an error-styled box
func ErrorBox(title, content string) string {
	icon := ErrorStyle.Render(IconError)
	titleStyled := ErrorStyle.Render(title)

	fullContent := fmt.Sprintf("%s %s\n%s", icon, titleStyled, content)
	return ErrorBoxStyle.Render(fullContent)
}

// WarningBox creates a warning-styled box
func WarningBox(title, content string) string {
	icon := WarningStyle.Render(IconWarning)
	titleStyled := WarningStyle.Render(title)

	fullContent := fmt.Sprintf("%s %s\n%s", icon, titleStyled, content)
	return WarningBoxStyle.Render(fullContent)
}

// InfoBox creates an info-styled box
func InfoBox(title, content string) string {
	icon := InfoStyle.Render(IconInfo)
	titleStyled := InfoStyle.Render(title)

	fullContent := fmt.Sprintf("%s %s\n%s", icon, titleStyled, content)
	return InfoBoxStyle.Render(fullContent)
}

// Bullet formats a bullet point
func Bullet(text string) string {
	bullet := MutedStyle.Render(IconBullet)
	return fmt.Sprintf("%s %s", bullet, text)
}

// List formats a list of items with bullets
func List(items []string) string {
	var lines []string
	for _, item := range items {
		lines = append(lines, Bullet(item))
	}
	return strings.Join(lines, "\n")
}

// Separator returns a horizontal separator line
func Separator(width int) string {
	if width <= 0 {
		width = 50
	}
	return MutedStyle.Render(strings.Repeat("─", width))
}

// Title formats a prominent title
func Title(text string) string {
	return TitleStyle.Render(text)
}

// Header formats a section header
func Header(text string) string {
	return HeaderStyle.Render(text)
}

// Muted formats muted/secondary text
func Muted(text string) string {
	return MutedStyle.Render(text)
}

// Bold formats bold text with primary color
func Bold(text string) string {
	return HighlightStyle.Render(text)
}

// Timer formats a timer indicator
func Timer(text string) string {
	icon := HighlightStyle.Render(IconTimer)
	return fmt.Sprintf("%s %s", icon, text)
}
