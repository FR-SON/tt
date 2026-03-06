package styles

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/fr-son/tt/internal/config"
	"github.com/muesli/termenv"
)

func TestColorPalette(t *testing.T) {
	tests := []struct {
		name  string
		color lipgloss.AdaptiveColor
	}{
		{"ColorPrimary", ColorPrimary},
		{"ColorSecondary", ColorSecondary},
		{"ColorSuccess", ColorSuccess},
		{"ColorWarning", ColorWarning},
		{"ColorError", ColorError},
		{"ColorMuted", ColorMuted},
		{"ColorText", ColorText},
		{"BorderColor", ColorBorder},
		{"BorderHighlight", ColorBorderHighlight},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.color.Light == "" {
				t.Errorf("%s light color is empty", tt.name)
			}
			if tt.color.Dark == "" {
				t.Errorf("%s dark color is empty", tt.name)
			}
		})
	}
}

func TestTextStyles(t *testing.T) {
	tests := []struct {
		name  string
		style lipgloss.Style
	}{
		{"TitleStyle", TitleStyle},
		{"HeaderStyle", HeaderStyle},
		{"LabelStyle", LabelStyle},
		{"ValueStyle", ValueStyle},
		{"SuccessStyle", SuccessStyle},
		{"ErrorStyle", ErrorStyle},
		{"WarningStyle", WarningStyle},
		{"InfoStyle", InfoStyle},
		{"MutedStyle", MutedStyle},
		{"HighlightStyle", HighlightStyle},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rendered := tt.style.Render("test")
			if rendered == "" {
				t.Errorf("%s failed to render text", tt.name)
			}
		})
	}
}

func TestStyleRenderingOutput(t *testing.T) {
	testText := "Hello World"

	t.Run("TitleStyle renders text", func(t *testing.T) {
		rendered := TitleStyle.Render(testText)
		if rendered == "" {
			t.Error("TitleStyle should render text")
		}
	})

	t.Run("SuccessStyle renders text", func(t *testing.T) {
		rendered := SuccessStyle.Render(testText)
		if rendered == "" {
			t.Error("SuccessStyle should render text")
		}
	})

	t.Run("ErrorStyle renders text", func(t *testing.T) {
		rendered := ErrorStyle.Render(testText)
		if rendered == "" {
			t.Error("ErrorStyle should render text")
		}
	})
}

func TestInitWithCustomConfig(t *testing.T) {
	cfg := config.Default()
	cfg.Colors.Primary = &config.ColorPair{Light: "#ff0000", Dark: "#00ff00"}

	Init(cfg)
	defer Init(config.Default()) // restore

	if ColorPrimary.Light != "#ff0000" || ColorPrimary.Dark != "#00ff00" {
		t.Errorf("Init did not apply custom primary color: %+v", ColorPrimary)
	}
	// Styles should also be rebuilt
	rendered := HighlightStyle.Render("test")
	if rendered == "" {
		t.Error("HighlightStyle should render after Init")
	}
}

func TestInitWithDefaultConfig(t *testing.T) {
	Init(config.Default())

	if ColorPrimary.Light != "#8839ef" || ColorPrimary.Dark != "#c6a0f6" {
		t.Errorf("Default Init should use Catppuccin primary: %+v", ColorPrimary)
	}
}

func TestNoColorBehavior(t *testing.T) {
	// Force Ascii color profile (simulates NO_COLOR=1)
	lipgloss.SetColorProfile(termenv.Ascii)
	defer lipgloss.SetColorProfile(termenv.TrueColor)

	Init(config.Default())

	rendered := SuccessStyle.Render("hello")
	// With Ascii profile, output should contain no ANSI escape codes
	if strings.Contains(rendered, "\033[") {
		t.Error("expected no ANSI escape codes with Ascii color profile")
	}
	if !strings.Contains(rendered, "hello") {
		t.Error("expected rendered output to contain the text")
	}
}
