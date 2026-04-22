package styles

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
)

var marginStyle = lipgloss.NewStyle().MarginLeft(LeftMargin)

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

func Success(msg string) string {
	icon := SuccessStyle.Render(IconSuccess)
	text := SuccessStyle.Render(msg)
	return marginStyle.Render(fmt.Sprintf("%s %s", icon, text))
}

func Error(msg string) string {
	icon := ErrorStyle.Render(IconError)
	text := ErrorStyle.Render(msg)
	return marginStyle.Render(fmt.Sprintf("%s %s", icon, text))
}

func Warning(msg string) string {
	icon := WarningStyle.Render(IconWarning)
	text := WarningStyle.Render(msg)
	return marginStyle.Render(fmt.Sprintf("%s %s", icon, text))
}

func Info(msg string) string {
	icon := InfoStyle.Render(IconInfo)
	text := InfoStyle.Render(msg)
	return marginStyle.Render(fmt.Sprintf("%s %s", icon, text))
}

func Highlight(key, value string) string {
	k := LabelStyle.Render(key + ":")
	v := HighlightStyle.Render(value)
	return marginStyle.Render(fmt.Sprintf("%s %s", k, v))
}

func Separator(width int) string {
	if width <= 0 {
		width = 50
	}
	return marginStyle.Render(MutedStyle.Render(strings.Repeat("─", width)))
}

func Title(text string) string {
	return marginStyle.Render(TitleStyle.Render(text))
}

func Header(text string) string {
	return marginStyle.Render(HeaderStyle.Render(text))
}

func SubHeader(text string) string {
	return marginStyle.Render(SubHeaderStyle.Render(text))
}

func Subtle(text string) string {
	return marginStyle.Render(SubtleStyle.Render(text))
}

func Muted(text string) string {
	return marginStyle.Render(MutedStyle.Render(text))
}

func Bold(text string) string {
	return marginStyle.Render(HighlightStyle.Render(text))
}

func Timer(text string) string {
	icon := HighlightStyle.Render(IconTimer)
	return marginStyle.Render(fmt.Sprintf("%s %s", icon, text))
}
