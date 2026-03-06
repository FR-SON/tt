package styles

import (
	"github.com/charmbracelet/lipgloss"
	"github.com/fr-son/tt/internal/config"
)

// LeftMargin defines the consistent left margin for all output
const LeftMargin = 2

// Color palette with adaptive colors for light/dark terminal backgrounds.
var (
	ColorPrimary   lipgloss.AdaptiveColor
	ColorSecondary lipgloss.AdaptiveColor
	ColorSuccess   lipgloss.AdaptiveColor
	ColorWarning   lipgloss.AdaptiveColor
	ColorError     lipgloss.AdaptiveColor
	ColorMuted     lipgloss.AdaptiveColor
	ColorText      lipgloss.AdaptiveColor

	ColorBorder          lipgloss.AdaptiveColor
	ColorBorderHighlight lipgloss.AdaptiveColor
	ColorNegative        lipgloss.AdaptiveColor
	ColorSurface         lipgloss.AdaptiveColor
	ColorBase            lipgloss.AdaptiveColor
)

// Reusable text styles
var (
	TitleStyle     lipgloss.Style
	HeaderStyle    lipgloss.Style
	SubHeaderStyle lipgloss.Style
	SubtleStyle    lipgloss.Style
	LabelStyle     lipgloss.Style
	ValueStyle     lipgloss.Style
	SuccessStyle   lipgloss.Style
	ErrorStyle     lipgloss.Style
	WarningStyle   lipgloss.Style
	InfoStyle      lipgloss.Style
	MutedStyle     lipgloss.Style
	HighlightStyle lipgloss.Style
)

func init() {
	Init(config.Default())
}

// Init applies the given config to all color and style variables.
func Init(cfg config.Config) {
	ColorPrimary = cfg.Colors.Primary.ToAdaptive()
	ColorSecondary = cfg.Colors.Secondary.ToAdaptive()
	ColorSuccess = cfg.Colors.Success.ToAdaptive()
	ColorWarning = cfg.Colors.Warning.ToAdaptive()
	ColorError = cfg.Colors.Error.ToAdaptive()
	ColorMuted = cfg.Colors.Muted.ToAdaptive()
	ColorText = cfg.Colors.Text.ToAdaptive()
	ColorBorder = cfg.Colors.Border.ToAdaptive()
	ColorBorderHighlight = cfg.Colors.BorderHighlight.ToAdaptive()
	ColorNegative = cfg.Colors.Negative.ToAdaptive()
	ColorSurface = cfg.Colors.Surface.ToAdaptive()
	ColorBase = cfg.Colors.Base.ToAdaptive()

	initStyles()
}

func initStyles() {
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
}
