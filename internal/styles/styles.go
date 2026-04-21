package styles

import (
	"image/color"
	"os"

	"charm.land/lipgloss/v2"
	"github.com/fr-son/tt/internal/config"
)

// LeftMargin defines the consistent left margin for all output
const LeftMargin = 2

// hasDarkBG is detected once at package init time.
var hasDarkBG bool

// HasDarkBG reports whether the terminal has a dark background.
// Detected once at package init time.
func HasDarkBG() bool {
	return hasDarkBG
}

// Color palette resolved for the current terminal background.
var (
	ColorPrimary   color.Color
	ColorSecondary color.Color
	ColorSuccess   color.Color
	ColorWarning   color.Color
	ColorError     color.Color
	ColorMuted     color.Color
	ColorText      color.Color

	ColorBorder          color.Color
	ColorBorderHighlight color.Color
	ColorNegative        color.Color
	ColorSurface         color.Color
	ColorBase            color.Color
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
	hasDarkBG = lipgloss.HasDarkBackground(os.Stdin, os.Stdout)
	Init(config.Default())
}

// Init applies the given config to all color and style variables.
func Init(cfg config.Config) {
	ColorPrimary = cfg.Colors.Primary.ToColor(hasDarkBG)
	ColorSecondary = cfg.Colors.Secondary.ToColor(hasDarkBG)
	ColorSuccess = cfg.Colors.Success.ToColor(hasDarkBG)
	ColorWarning = cfg.Colors.Warning.ToColor(hasDarkBG)
	ColorError = cfg.Colors.Error.ToColor(hasDarkBG)
	ColorMuted = cfg.Colors.Muted.ToColor(hasDarkBG)
	ColorText = cfg.Colors.Text.ToColor(hasDarkBG)
	ColorBorder = cfg.Colors.Border.ToColor(hasDarkBG)
	ColorBorderHighlight = cfg.Colors.BorderHighlight.ToColor(hasDarkBG)
	ColorNegative = cfg.Colors.Negative.ToColor(hasDarkBG)
	ColorSurface = cfg.Colors.Surface.ToColor(hasDarkBG)
	ColorBase = cfg.Colors.Base.ToColor(hasDarkBG)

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
