package styles

import (
	"testing"

	"github.com/charmbracelet/lipgloss"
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
