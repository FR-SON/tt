package config

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func writeTempConfig(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadMissingFile(t *testing.T) {
	cfg, warnings, err := Load("/nonexistent/path/config.toml")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(warnings) != 0 {
		t.Errorf("expected no warnings, got %v", warnings)
	}
	// Should return Catppuccin defaults
	if cfg.Colors.Primary.Light != "#8839ef" {
		t.Errorf("expected default primary light, got %q", cfg.Colors.Primary.Light)
	}
}

func TestLoadFullConfig(t *testing.T) {
	tomlContent := `
use_terminal_colors = false

[colors]
  [colors.primary]
  light = "#ff0000"
  dark = "#00ff00"

  [colors.secondary]
  light = "#110000"
  dark = "#001100"

  [colors.success]
  light = "#220000"
  dark = "#002200"

  [colors.warning]
  light = "#330000"
  dark = "#003300"

  [colors.error]
  light = "#440000"
  dark = "#004400"

  [colors.muted]
  light = "#550000"
  dark = "#005500"

  [colors.text]
  light = "#660000"
  dark = "#006600"

  [colors.border]
  light = "#770000"
  dark = "#007700"

  [colors.border_highlight]
  light = "#880000"
  dark = "#008800"

  [colors.negative]
  light = "#990000"
  dark = "#009900"

  [colors.surface]
  light = "#aa0000"
  dark = "#00aa00"

  [colors.base]
  light = "#bb0000"
  dark = "#00bb00"
`
	path := writeTempConfig(t, tomlContent)
	cfg, warnings, err := Load(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(warnings) != 0 {
		t.Errorf("expected no warnings for full config, got %v", warnings)
	}
	if cfg.Colors.Primary.Light != "#ff0000" || cfg.Colors.Primary.Dark != "#00ff00" {
		t.Errorf("primary color mismatch: %+v", cfg.Colors.Primary)
	}
	if cfg.Colors.Base.Light != "#bb0000" || cfg.Colors.Base.Dark != "#00bb00" {
		t.Errorf("base color mismatch: %+v", cfg.Colors.Base)
	}
}

func TestLoadPartialConfig(t *testing.T) {
	tomlContent := `
[colors]
  [colors.primary]
  light = "#ff0000"
  dark = "#00ff00"
`
	path := writeTempConfig(t, tomlContent)
	cfg, warnings, err := Load(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Should have 11 warnings (all colors except primary)
	if len(warnings) != 11 {
		t.Errorf("expected 11 warnings, got %d: %v", len(warnings), warnings)
	}
	// Defined color should be from file
	if cfg.Colors.Primary.Light != "#ff0000" {
		t.Errorf("expected file primary light, got %q", cfg.Colors.Primary.Light)
	}
	// Undefined color should fall back to Catppuccin default
	if cfg.Colors.Secondary.Light != "#1e66f5" {
		t.Errorf("expected default secondary light, got %q", cfg.Colors.Secondary.Light)
	}
}

func TestLoadSingleSidedColor(t *testing.T) {
	tomlContent := `
[colors]
  [colors.primary]
  dark = "#abcdef"

  [colors.secondary]
  light = "#fedcba"

  [colors.success]
  light = "#220000"
  dark = "#002200"

  [colors.warning]
  light = "#330000"
  dark = "#003300"

  [colors.error]
  light = "#440000"
  dark = "#004400"

  [colors.muted]
  light = "#550000"
  dark = "#005500"

  [colors.text]
  light = "#660000"
  dark = "#006600"

  [colors.border]
  light = "#770000"
  dark = "#007700"

  [colors.border_highlight]
  light = "#880000"
  dark = "#008800"

  [colors.negative]
  light = "#990000"
  dark = "#009900"

  [colors.surface]
  light = "#aa0000"
  dark = "#00aa00"

  [colors.base]
  light = "#bb0000"
  dark = "#00bb00"
`
	path := writeTempConfig(t, tomlContent)
	cfg, warnings, err := Load(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(warnings) != 0 {
		t.Errorf("expected no warnings, got %v", warnings)
	}
	// Only dark set → copied to light
	if cfg.Colors.Primary.Light != "#abcdef" {
		t.Errorf("expected dark copied to light, got %q", cfg.Colors.Primary.Light)
	}
	if cfg.Colors.Primary.Dark != "#abcdef" {
		t.Errorf("expected dark value, got %q", cfg.Colors.Primary.Dark)
	}
	// Only light set → copied to dark
	if cfg.Colors.Secondary.Dark != "#fedcba" {
		t.Errorf("expected light copied to dark, got %q", cfg.Colors.Secondary.Dark)
	}
}

func TestLoadTerminalColors(t *testing.T) {
	tomlContent := `use_terminal_colors = true`
	path := writeTempConfig(t, tomlContent)
	cfg, warnings, err := Load(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !cfg.UseTerminalColors {
		t.Error("expected use_terminal_colors to be true")
	}
	// No warnings: use_terminal_colors provides ANSI defaults for all colors
	if len(warnings) != 0 {
		t.Errorf("expected 0 warnings, got %d", len(warnings))
	}
	// Should use ANSI defaults
	if cfg.Colors.Primary.Light != "5" || cfg.Colors.Primary.Dark != "13" {
		t.Errorf("expected ANSI primary defaults, got %+v", cfg.Colors.Primary)
	}
}

func TestLoadTerminalColorsWithOverrides(t *testing.T) {
	tomlContent := `
use_terminal_colors = true

[colors]
  [colors.primary]
  light = "#ff0000"
  dark = "#00ff00"
`
	path := writeTempConfig(t, tomlContent)
	cfg, _, err := Load(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Override should win
	if cfg.Colors.Primary.Light != "#ff0000" {
		t.Errorf("expected override, got %q", cfg.Colors.Primary.Light)
	}
	// Non-overridden should use ANSI default
	if cfg.Colors.Secondary.Light != "4" {
		t.Errorf("expected ANSI secondary default, got %q", cfg.Colors.Secondary.Light)
	}
}

func TestLoadInvalidTOML(t *testing.T) {
	path := writeTempConfig(t, `[invalid toml !!!`)
	_, _, err := Load(path)
	if err == nil {
		t.Error("expected error for invalid TOML")
	}
}

func TestDefaultColors(t *testing.T) {
	cfg := Default()
	colors := colorsSlice(&cfg.Colors)
	for i, name := range colorNames {
		if *colors[i] == nil {
			t.Errorf("default color %q is nil", name)
		}
	}
}

func TestDefaultTerminalColors(t *testing.T) {
	cfg := DefaultTerminal()
	if !cfg.UseTerminalColors {
		t.Error("expected use_terminal_colors to be true")
	}
	if cfg.Colors.Primary.Light != "5" {
		t.Errorf("expected ANSI 5, got %q", cfg.Colors.Primary.Light)
	}
}

func TestColorsSyncInvariant(t *testing.T) {
	typ := reflect.TypeOf(ColorsConfig{})
	numFields := typ.NumField()

	if len(colorNames) != numFields {
		t.Errorf("colorNames has %d entries but ColorsConfig has %d fields", len(colorNames), numFields)
	}

	var cc ColorsConfig
	if len(colorsSlice(&cc)) != numFields {
		t.Errorf("colorsSlice returns %d entries but ColorsConfig has %d fields", len(colorsSlice(&cc)), numFields)
	}

	for i := 0; i < numFields; i++ {
		field := typ.Field(i)
		tag := field.Tag.Get("toml")
		if i < len(colorNames) && colorNames[i] != tag {
			t.Errorf("colorNames[%d] = %q but ColorsConfig field %d (%s) has toml tag %q",
				i, colorNames[i], i, field.Name, tag)
		}
		if !strings.HasPrefix(field.Type.String(), "*") {
			t.Errorf("ColorsConfig field %s should be a pointer type, got %s", field.Name, field.Type)
		}
	}
}

func TestColorPairToColor(t *testing.T) {
	cp := ColorPair{Light: "#ff0000", Dark: "#00ff00"}
	light := cp.ToColor(false)
	dark := cp.ToColor(true)
	if light == nil {
		t.Error("ToColor(false) returned nil")
	}
	if dark == nil {
		t.Error("ToColor(true) returned nil")
	}
	if light == dark {
		t.Error("light and dark should resolve to different colors")
	}
}
