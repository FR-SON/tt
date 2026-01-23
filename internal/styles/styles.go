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
)

// Reusable text styles
var (
	// TitleStyle - large, bold, primary color for main titles
	TitleStyle = lipgloss.NewStyle().
			Foreground(ColorPrimary).
			Bold(true).
			MarginTop(1).
			MarginBottom(1)

	// HeaderStyle - medium, bold for section headers
	HeaderStyle = lipgloss.NewStyle().
			Foreground(ColorPrimary).
			Bold(true)

	// SubHeaderStyle - medium, bold for subsection headers (less prominent than HeaderStyle)
	SubHeaderStyle = lipgloss.NewStyle().
			Foreground(ColorSecondary).
			Bold(true)

	// SubtleStyle - normal weight text for metadata/settings
	SubtleStyle = lipgloss.NewStyle().
			Foreground(ColorMuted)

	// LabelStyle - muted color for labels
	LabelStyle = lipgloss.NewStyle().
			Foreground(ColorMuted)

	// ValueStyle - bright text for values
	ValueStyle = lipgloss.NewStyle().
			Foreground(ColorText).
			Bold(true)

	// SuccessStyle - green, bold for success messages
	SuccessStyle = lipgloss.NewStyle().
			Foreground(ColorSuccess).
			Bold(true)

	// ErrorStyle - red, bold for error messages
	ErrorStyle = lipgloss.NewStyle().
			Foreground(ColorError).
			Bold(true)

	// WarningStyle - yellow, bold for warnings
	WarningStyle = lipgloss.NewStyle().
			Foreground(ColorWarning).
			Bold(true)

	// InfoStyle - secondary color for info messages
	InfoStyle = lipgloss.NewStyle().
			Foreground(ColorSecondary)

	// MutedStyle - gray for secondary information
	MutedStyle = lipgloss.NewStyle().
			Foreground(ColorMuted)

	// HighlightStyle - primary color, bold for highlighted text
	HighlightStyle = lipgloss.NewStyle().
			Foreground(ColorPrimary).
			Bold(true)
)

// Box styles for structured messages
var (
	// SuccessBoxStyle - green bordered box for success messages
	SuccessBoxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(ColorSuccess).
			Padding(0, 1).
			Margin(1, 0)

	// ErrorBoxStyle - red bordered box for error messages
	ErrorBoxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(ColorError).
			Padding(0, 1).
			Margin(1, 0)

	// WarningBoxStyle - yellow bordered box for warnings
	WarningBoxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(ColorWarning).
			Padding(0, 1).
			Margin(1, 0)

	// InfoBoxStyle - primary bordered box for info
	InfoBoxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(ColorPrimary).
			Padding(0, 1).
			Margin(1, 0)
)

// Table border styles
var (
	// RoundedBorder - modern rounded border for tables
	RoundedBorder = lipgloss.RoundedBorder()

	// NoBorder - no border for compact tables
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
