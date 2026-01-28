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

func TestBoxStyles(t *testing.T) {
	tests := []struct {
		name  string
		style lipgloss.Style
	}{
		{"SuccessBoxStyle", SuccessBoxStyle},
		{"ErrorBoxStyle", ErrorBoxStyle},
		{"WarningBoxStyle", WarningBoxStyle},
		{"InfoBoxStyle", InfoBoxStyle},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rendered := tt.style.Render("test content")
			if rendered == "" {
				t.Errorf("%s failed to render content", tt.name)
			}
		})
	}
}

func TestTableStyleFunctions(t *testing.T) {
	tests := []struct {
		name string
		fn   func() lipgloss.Style
	}{
		{"DefaultTableStyle", DefaultTableStyle},
		{"CompactTableStyle", CompactTableStyle},
		{"HighlightTableStyle", HighlightTableStyle},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			style := tt.fn()
			rendered := style.Render("test")
			if rendered == "" {
				t.Errorf("%s failed to create valid style", tt.name)
			}
		})
	}
}

func TestBorderStyles(t *testing.T) {
	t.Run("RoundedBorder", func(t *testing.T) {
		if RoundedBorder.Top == "" {
			t.Error("RoundedBorder is not properly initialized")
		}
	})

	t.Run("NoBorder", func(t *testing.T) {
		// NoBorder should have empty border characters
		if NoBorder.Top != "" || NoBorder.Bottom != "" {
			t.Error("NoBorder should have empty border characters")
		}
	})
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
