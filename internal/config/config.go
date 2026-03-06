package config

import (
	"errors"
	"fmt"
	"image/color"
	"os"

	"charm.land/lipgloss/v2"
	"github.com/BurntSushi/toml"
)

// ColorPair holds light and dark color values (hex or ANSI number strings).
type ColorPair struct {
	Light string `toml:"light"`
	Dark  string `toml:"dark"`
}

// ToColor resolves the ColorPair to a single color.Color based on background.
func (cp ColorPair) ToColor(hasDarkBG bool) color.Color {
	return lipgloss.LightDark(hasDarkBG)(lipgloss.Color(cp.Light), lipgloss.Color(cp.Dark))
}

// ColorsConfig holds optional color overrides. Pointer fields detect omission vs zero.
type ColorsConfig struct {
	Primary         *ColorPair `toml:"primary"`
	Secondary       *ColorPair `toml:"secondary"`
	Success         *ColorPair `toml:"success"`
	Warning         *ColorPair `toml:"warning"`
	Error           *ColorPair `toml:"error"`
	Muted           *ColorPair `toml:"muted"`
	Text            *ColorPair `toml:"text"`
	Border          *ColorPair `toml:"border"`
	BorderHighlight *ColorPair `toml:"border_highlight"`
	Negative        *ColorPair `toml:"negative"`
	Surface         *ColorPair `toml:"surface"`
	Base            *ColorPair `toml:"base"`
}

// Config is the top-level configuration.
type Config struct {
	UseTerminalColors bool         `toml:"use_terminal_colors"`
	Colors            ColorsConfig `toml:"colors"`
}

// colorNames maps field names for warning messages.
var colorNames = []string{
	"primary", "secondary", "success", "warning", "error", "muted",
	"text", "border", "border_highlight", "negative", "surface", "base",
}

// Default returns the Catppuccin hex color defaults.
func Default() Config {
	return Config{
		Colors: ColorsConfig{
			Primary:         &ColorPair{Light: "#8839ef", Dark: "#c6a0f6"},
			Secondary:       &ColorPair{Light: "#1e66f5", Dark: "#8aadf4"},
			Success:         &ColorPair{Light: "#40a02b", Dark: "#a6da95"},
			Warning:         &ColorPair{Light: "#fe640b", Dark: "#f5a97f"},
			Error:           &ColorPair{Light: "#d20f39", Dark: "#ed8796"},
			Muted:           &ColorPair{Light: "#6c6f85", Dark: "#6e738d"},
			Text:            &ColorPair{Light: "#4c4f69", Dark: "#cad3f5"},
			Border:          &ColorPair{Light: "#ccd0da", Dark: "#5b6078"},
			BorderHighlight: &ColorPair{Light: "#8839ef", Dark: "#c6a0f6"},
			Negative:        &ColorPair{Light: "#eff1f5", Dark: "#181926"},
			Surface:         &ColorPair{Light: "#ccd0da", Dark: "#363a4f"},
			Base:            &ColorPair{Light: "#eff1f5", Dark: "#24273a"},
		},
	}
}

// DefaultTerminal returns ANSI number defaults for terminal-native colors.
func DefaultTerminal() Config {
	return Config{
		UseTerminalColors: true,
		Colors: ColorsConfig{
			Primary:         &ColorPair{Light: "5", Dark: "13"},
			Secondary:       &ColorPair{Light: "4", Dark: "12"},
			Success:         &ColorPair{Light: "2", Dark: "10"},
			Warning:         &ColorPair{Light: "3", Dark: "11"},
			Error:           &ColorPair{Light: "1", Dark: "9"},
			Muted:           &ColorPair{Light: "8", Dark: "8"},
			Text:            &ColorPair{Light: "0", Dark: "7"},
			Border:          &ColorPair{Light: "7", Dark: "8"},
			BorderHighlight: &ColorPair{Light: "5", Dark: "13"},
			Negative:        &ColorPair{Light: "7", Dark: "0"},
			Surface:         &ColorPair{Light: "7", Dark: "8"},
			Base:            &ColorPair{Light: "7", Dark: "0"},
		},
	}
}

// Load reads a TOML config from path, merges with defaults, and returns
// the config plus any warning strings. If the file doesn't exist,
// defaults are returned with no warnings and no error.
func Load(path string) (Config, []string, error) {
	_, err := os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		return Default(), nil, nil
	}
	if err != nil {
		return Default(), nil, fmt.Errorf("checking config file: %w", err)
	}

	var file Config
	if _, err := toml.DecodeFile(path, &file); err != nil {
		return Default(), nil, fmt.Errorf("parsing config file: %w", err)
	}

	base := Default()
	if file.UseTerminalColors {
		base = DefaultTerminal()
	}

	merged := base
	merged.UseTerminalColors = file.UseTerminalColors

	var warnings []string
	fileColors := colorsSlice(&file.Colors)
	baseColors := colorsSlice(&base.Colors)
	mergedColors := colorsSlice(&merged.Colors)

	// Only warn about missing colors when the user is partially customizing
	// individual colors (without use_terminal_colors).
	hasAnyColor := false
	for _, fc := range fileColors {
		if *fc != nil {
			hasAnyColor = true
			break
		}
	}

	for i, name := range colorNames {
		if *fileColors[i] != nil {
			pair := **fileColors[i]
			// If only one theme is set, copy to the other
			if pair.Light == "" && pair.Dark != "" {
				pair.Light = pair.Dark
			} else if pair.Dark == "" && pair.Light != "" {
				pair.Dark = pair.Light
			}
			*mergedColors[i] = &pair
		} else {
			basePair := **baseColors[i]
			*mergedColors[i] = &basePair
			if !file.UseTerminalColors && hasAnyColor {
				warnings = append(warnings, fmt.Sprintf("color %q not defined in config, using default", name))
			}
		}
	}

	return merged, warnings, nil
}

// colorsSlice returns pointers to each ColorPair pointer field for iteration.
func colorsSlice(c *ColorsConfig) []*(*ColorPair) {
	return []**ColorPair{
		&c.Primary, &c.Secondary, &c.Success, &c.Warning, &c.Error, &c.Muted,
		&c.Text, &c.Border, &c.BorderHighlight, &c.Negative, &c.Surface, &c.Base,
	}
}
