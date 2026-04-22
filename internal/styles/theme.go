package styles

import (
	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
	"github.com/fr-son/tt/internal/config"
)

// formTheme holds the current huh form theme, rebuilt on each Init call.
var formTheme huh.ThemeFunc

// FormTheme returns the current huh form theme built from the loaded config.
func FormTheme() huh.Theme {
	return formTheme
}

// buildFormTheme returns a ThemeFunc closure that applies config colors.
//
// Color mapping (config → theme role):
//
//	primary         → titles, note titles, directory, text input cursor
//	secondary       → selectors, navigation arrows, text input prompt, focused button bg
//	success         → selected option/prefix
//	error           → error indicator/message
//	text            → options, unselected items, blurred button fg
//	muted           → descriptions, placeholders, help text
//	base            → blurred button background, focused button fg
//	border_highlight → focused field border
func buildFormTheme(cfg config.Config) huh.ThemeFunc {
	return func(_ bool) *huh.Styles {
		// Use the package-level hasDarkBG (detected synchronously via
		// lipgloss.HasDarkBackground at init time)
		t := huh.ThemeBase(hasDarkBG)
		ld := lipgloss.LightDark(hasDarkBG)

		primary := ld(lipgloss.Color(cfg.Colors.Primary.Light), lipgloss.Color(cfg.Colors.Primary.Dark))
		secondary := ld(lipgloss.Color(cfg.Colors.Secondary.Light), lipgloss.Color(cfg.Colors.Secondary.Dark))
		success := ld(lipgloss.Color(cfg.Colors.Success.Light), lipgloss.Color(cfg.Colors.Success.Dark))
		errColor := ld(lipgloss.Color(cfg.Colors.Error.Light), lipgloss.Color(cfg.Colors.Error.Dark))
		text := ld(lipgloss.Color(cfg.Colors.Text.Light), lipgloss.Color(cfg.Colors.Text.Dark))
		muted := ld(lipgloss.Color(cfg.Colors.Muted.Light), lipgloss.Color(cfg.Colors.Muted.Dark))
		base := ld(lipgloss.Color(cfg.Colors.Base.Light), lipgloss.Color(cfg.Colors.Base.Dark))
		borderHL := ld(lipgloss.Color(cfg.Colors.BorderHighlight.Light), lipgloss.Color(cfg.Colors.BorderHighlight.Dark))

		// Focused field styles.
		t.Focused.Base = t.Focused.Base.BorderForeground(borderHL)
		t.Focused.Card = t.Focused.Base
		t.Focused.Title = t.Focused.Title.Foreground(primary)
		t.Focused.NoteTitle = t.Focused.NoteTitle.Foreground(primary)
		t.Focused.Directory = t.Focused.Directory.Foreground(primary)
		t.Focused.Description = t.Focused.Description.Foreground(muted)

		// Error styles.
		t.Focused.ErrorIndicator = t.Focused.ErrorIndicator.Foreground(errColor)
		t.Focused.ErrorMessage = t.Focused.ErrorMessage.Foreground(errColor)

		// Select/navigation styles.
		t.Focused.SelectSelector = t.Focused.SelectSelector.Foreground(secondary)
		t.Focused.NextIndicator = t.Focused.NextIndicator.Foreground(secondary)
		t.Focused.PrevIndicator = t.Focused.PrevIndicator.Foreground(secondary)
		t.Focused.MultiSelectSelector = t.Focused.MultiSelectSelector.Foreground(secondary)

		// Option styles.
		t.Focused.Option = t.Focused.Option.Foreground(text)
		t.Focused.SelectedOption = t.Focused.SelectedOption.Foreground(success)
		t.Focused.SelectedPrefix = t.Focused.SelectedPrefix.Foreground(success)
		t.Focused.UnselectedOption = t.Focused.UnselectedOption.Foreground(text)
		t.Focused.UnselectedPrefix = t.Focused.UnselectedPrefix.Foreground(text)

		// Button styles.
		t.Focused.FocusedButton = t.Focused.FocusedButton.Foreground(base).Background(secondary)
		t.Focused.BlurredButton = t.Focused.BlurredButton.Foreground(text).Background(base)

		// Text input styles.
		t.Focused.TextInput.Cursor = t.Focused.TextInput.Cursor.Foreground(primary)
		t.Focused.TextInput.Placeholder = t.Focused.TextInput.Placeholder.Foreground(muted)
		t.Focused.TextInput.Prompt = t.Focused.TextInput.Prompt.Foreground(secondary)

		// Blurred mirrors focused but hides border.
		t.Blurred = t.Focused
		t.Blurred.Base = t.Blurred.Base.BorderStyle(lipgloss.HiddenBorder())
		t.Blurred.Card = t.Blurred.Base
		t.Blurred.NextIndicator = lipgloss.NewStyle()
		t.Blurred.PrevIndicator = lipgloss.NewStyle()

		// Help styles.
		t.Help.Ellipsis = t.Help.Ellipsis.Foreground(muted)
		t.Help.ShortKey = t.Help.ShortKey.Foreground(muted)
		t.Help.ShortDesc = t.Help.ShortDesc.Foreground(muted)
		t.Help.ShortSeparator = t.Help.ShortSeparator.Foreground(muted)
		t.Help.FullKey = t.Help.FullKey.Foreground(muted)
		t.Help.FullDesc = t.Help.FullDesc.Foreground(muted)
		t.Help.FullSeparator = t.Help.FullSeparator.Foreground(muted)

		// Group styles.
		t.Group.Title = t.Focused.Title
		t.Group.Description = t.Focused.Description

		return t
	}
}
