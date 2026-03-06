package styles

import (
	"image/color"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/fr-son/tt/internal/config"
)

func TestColorPalette(t *testing.T) {
	tests := []struct {
		name  string
		color color.Color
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
			if tt.color == nil {
				t.Errorf("%s color is nil", tt.name)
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

	if ColorPrimary == nil {
		t.Fatal("Init did not apply custom primary color")
	}
	// Styles should also be rebuilt
	rendered := HighlightStyle.Render("test")
	if rendered == "" {
		t.Error("HighlightStyle should render after Init")
	}
}

func TestInitWithDefaultConfig(t *testing.T) {
	Init(config.Default())

	if ColorPrimary == nil {
		t.Error("Default Init should set ColorPrimary")
	}
}

func TestNoColorBehavior(t *testing.T) {
	styled := SuccessStyle.Render("hello")

	// Downsample through an ASCII colorprofile writer (simulates NO_COLOR)
	var buf strings.Builder
	w := colorprofile.Writer{Forward: &buf, Profile: colorprofile.ASCII}
	w.Write([]byte(styled)) //nolint:errcheck

	rendered := buf.String()
	// ASCII profile strips color codes but preserves text attributes (bold, etc.)
	// Check that no color escape sequences remain (e.g., \033[38;2;... or \033[3Xm)
	if strings.Contains(rendered, "\033[38;") || strings.Contains(rendered, "\033[48;") {
		t.Error("expected no color escape codes with ASCII color profile")
	}
	if !strings.Contains(rendered, "hello") {
		t.Error("expected rendered output to contain the text")
	}
}
