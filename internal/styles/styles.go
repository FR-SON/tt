package styles

import "github.com/charmbracelet/lipgloss"

// LeftMargin defines the consistent left margin for all output
const LeftMargin = 2

// Color palette with adaptive colors for light/dark terminal backgrounds
var (
	ColorPrimary   = lipgloss.AdaptiveColor{Light: "#8839ef", Dark: "#c6a0f6"}
	ColorSecondary = lipgloss.AdaptiveColor{Light: "#1e66f5", Dark: "#8aadf4"}
	ColorSuccess   = lipgloss.AdaptiveColor{Light: "#40a02b", Dark: "#a6da95"}
	ColorWarning   = lipgloss.AdaptiveColor{Light: "#fe640b", Dark: "#f5a97f"}
	ColorError     = lipgloss.AdaptiveColor{Light: "#d20f39", Dark: "#ed8796"}
	ColorMuted     = lipgloss.AdaptiveColor{Light: "#6c6f85", Dark: "#6e738d"}
	ColorText      = lipgloss.AdaptiveColor{Light: "#4c4f69", Dark: "#cad3f5"}

	ColorBorder          = lipgloss.AdaptiveColor{Light: "#ccd0da", Dark: "#5b6078"}
	ColorBorderHighlight = lipgloss.AdaptiveColor{Light: "#8839ef", Dark: "#c6a0f6"}
	ColorNegative        = lipgloss.AdaptiveColor{Light: "#eff1f5", Dark: "#181926"}
	ColorSurface         = lipgloss.AdaptiveColor{Light: "#ccd0da", Dark: "#363a4f"}
	ColorBase            = lipgloss.AdaptiveColor{Light: "#eff1f5", Dark: "#24273a"}
)

// Reusable text styles
var (
	TitleStyle = lipgloss.NewStyle().
			Background(ColorPrimary).
			Foreground(ColorNegative).
			Bold(true).
			Padding(0, 1).
			MarginTop(1)

	HeaderStyle = lipgloss.NewStyle().
			Background(ColorPrimary).
			Foreground(ColorNegative).
			Bold(true).
			Padding(0, 1)

	SubHeaderStyle = lipgloss.NewStyle().
			Background(ColorSecondary).
			Foreground(ColorNegative).
			Bold(true).
			Padding(0, 1)

	SubtleStyle = lipgloss.NewStyle().
			Foreground(ColorMuted)

	LabelStyle = lipgloss.NewStyle().
			Foreground(ColorMuted)

	ValueStyle = lipgloss.NewStyle().
			Foreground(ColorText).
			Bold(true)

	SuccessStyle = lipgloss.NewStyle().
			Foreground(ColorSuccess).
			Bold(true)

	ErrorStyle = lipgloss.NewStyle().
			Foreground(ColorError).
			Bold(true)

	WarningStyle = lipgloss.NewStyle().
			Foreground(ColorWarning).
			Bold(true)

	InfoStyle = lipgloss.NewStyle().
			Foreground(ColorSecondary)

	MutedStyle = lipgloss.NewStyle().
			Foreground(ColorMuted)

	HighlightStyle = lipgloss.NewStyle().
			Foreground(ColorPrimary).
			Bold(true)
)

var (
	SuccessBoxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(ColorSuccess).
			Padding(0, 1).
			Margin(1, 0)

	ErrorBoxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(ColorError).
			Padding(0, 1).
			Margin(1, 0)

	WarningBoxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(ColorWarning).
			Padding(0, 1).
			Margin(1, 0)

	InfoBoxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(ColorPrimary).
			Padding(0, 1).
			Margin(1, 0)
)

var (
	RoundedBorder = lipgloss.RoundedBorder()

	NoBorder = lipgloss.Border{}
)

// DefaultTableStyle returns base table style with rounded borders
func DefaultTableStyle() lipgloss.Style {
	return lipgloss.NewStyle().
		Border(RoundedBorder).
		BorderForeground(ColorBorder).
		Padding(0, 1)
}

// CompactTableStyle returns minimal table style with no borders
func CompactTableStyle() lipgloss.Style {
	return lipgloss.NewStyle().
		Padding(0, 1)
}

// HighlightTableStyle returns emphasized table with highlighted borders
func HighlightTableStyle() lipgloss.Style {
	return lipgloss.NewStyle().
		Border(RoundedBorder).
		BorderForeground(ColorBorderHighlight).
		Padding(0, 1)
}
