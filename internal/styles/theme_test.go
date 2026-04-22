package styles

import (
	"testing"

	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
	"github.com/fr-son/tt/internal/config"
)

func TestFormThemeNotNil(t *testing.T) {
	Init(config.Default())
	theme := FormTheme()
	if theme == nil {
		t.Fatal("FormTheme() returned nil after Init")
	}
}

func TestFormThemeUsesConfigColors(t *testing.T) {
	cfg := config.Default()
	cfg.Colors.Primary = &config.ColorPair{Light: "#ff0000", Dark: "#00ff00"}
	Init(cfg)
	defer Init(config.Default())

	theme := FormTheme()
	styles := theme.Theme(false)
	rendered := styles.Focused.Title.Render("test")
	if rendered == "" {
		t.Fatal("Focused.Title should render text")
	}

	catppuccinStyles := huh.ThemeCatppuccin(false)
	catppuccinRendered := catppuccinStyles.Focused.Title.Render("test")
	if rendered == catppuccinRendered {
		t.Error("FormTheme title should differ from ThemeCatppuccin when config primary is overridden")
	}
}

func TestFormThemeStyleFieldsSet(t *testing.T) {
	Init(config.Default())
	theme := FormTheme()
	styles := theme.Theme(false)

	fields := []struct {
		name  string
		style lipgloss.Style
	}{
		{"Focused.Title", styles.Focused.Title},
		{"Focused.Description", styles.Focused.Description},
		{"Focused.ErrorIndicator", styles.Focused.ErrorIndicator},
		{"Focused.ErrorMessage", styles.Focused.ErrorMessage},
		{"Focused.SelectSelector", styles.Focused.SelectSelector},
		{"Focused.Option", styles.Focused.Option},
		{"Focused.SelectedOption", styles.Focused.SelectedOption},
		{"Focused.SelectedPrefix", styles.Focused.SelectedPrefix},
		{"Focused.UnselectedOption", styles.Focused.UnselectedOption},
		{"Focused.UnselectedPrefix", styles.Focused.UnselectedPrefix},
		{"Focused.FocusedButton", styles.Focused.FocusedButton},
		{"Focused.BlurredButton", styles.Focused.BlurredButton},
		{"Focused.TextInput.Cursor", styles.Focused.TextInput.Cursor},
		{"Focused.TextInput.Placeholder", styles.Focused.TextInput.Placeholder},
		{"Focused.TextInput.Prompt", styles.Focused.TextInput.Prompt},
	}

	for _, f := range fields {
		t.Run(f.name, func(t *testing.T) {
			rendered := f.style.Render("x")
			if rendered == "" {
				t.Errorf("%s rendered empty", f.name)
			}
		})
	}
}
