package styles

import "github.com/charmbracelet/lipgloss"

// LeftMargin defines the consistent left margin for all output
const LeftMargin = 2

// Color palette with adaptive colors for light/dark terminal backgrounds
var (
	ColorPrimary   = lipgloss.AdaptiveColor{Light: "#7D56F4", Dark: "#A78BFA"}
	ColorSecondary = lipgloss.AdaptiveColor{Light: "#5B21B6", Dark: "#8B5CF6"}
	ColorSuccess   = lipgloss.AdaptiveColor{Light: "#10B981", Dark: "#34D399"}
	ColorWarning   = lipgloss.AdaptiveColor{Light: "#F59E0B", Dark: "#FBBF24"}
	ColorError     = lipgloss.AdaptiveColor{Light: "#EF4444", Dark: "#F87171"}
	ColorMuted     = lipgloss.AdaptiveColor{Light: "#6B7280", Dark: "#9CA3AF"}
	ColorText      = lipgloss.AdaptiveColor{Light: "#1F2937", Dark: "#F9FAFB"}

	BorderColor     = lipgloss.AdaptiveColor{Light: "#D1D5DB", Dark: "#4B5563"}
	BorderHighlight = lipgloss.AdaptiveColor{Light: "#7D56F4", Dark: "#A78BFA"}
	NegativeColor   = lipgloss.AdaptiveColor{Light: "#FFFFFF", Dark: "#000000"}
)

// Reusable text styles
var (
	TitleStyle = lipgloss.NewStyle().
			Background(ColorPrimary).
			Foreground(NegativeColor).
			Bold(true).
			Padding(0, 1).
			MarginTop(1)

	HeaderStyle = lipgloss.NewStyle().
			Background(ColorPrimary).
			Foreground(NegativeColor).
			Bold(true).
			Padding(0, 1)

	SubHeaderStyle = lipgloss.NewStyle().
			Background(ColorSecondary).
			Foreground(NegativeColor).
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
		BorderForeground(BorderColor).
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
		BorderForeground(BorderHighlight).
		Padding(0, 1)
}
