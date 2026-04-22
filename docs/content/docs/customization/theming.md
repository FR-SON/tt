---
title: Theming
weight: 1
---

# Theming

`tt` uses a TOML config file to control colors. The defaults are a [Catppuccin](https://github.com/catppuccin/catppuccin) palette that adapts automatically to your terminal's light or dark background. Every color slot is overridable.

## Config File Location

| Build | Config file |
|---|---|
| Release (downloaded binary or `just install`) | `~/.config/tt/config.toml` (Linux/macOS) / `%APPDATA%\tt\config.toml` (Windows) |
| Development (`just dev`) | `.tt.toml` next to the binary |

If the config file doesn't exist, `tt` uses the Catppuccin defaults silently.

## Config Structure

```toml
use_terminal_colors = false   # optional, see below

[colors]
primary         = { light = "#8839ef", dark = "#c6a0f6" }
secondary       = { light = "#1e66f5", dark = "#8aadf4" }
success         = { light = "#40a02b", dark = "#a6da95" }
warning         = { light = "#fe640b", dark = "#f5a97f" }
error           = { light = "#d20f39", dark = "#ed8796" }
muted           = { light = "#6c6f85", dark = "#6e738d" }
text            = { light = "#4c4f69", dark = "#cad3f5" }
border          = { light = "#ccd0da", dark = "#5b6078" }
border_highlight = { light = "#8839ef", dark = "#c6a0f6" }
negative        = { light = "#eff1f5", dark = "#181926" }
surface         = { light = "#ccd0da", dark = "#363a4f" }
base            = { light = "#eff1f5", dark = "#24273a" }
```

## Color Slots

| Slot | Used for |
|---|---|
| `primary` | Headers, highlights, active elements |
| `secondary` | Sub-headers, info text |
| `success` | Goal met indicators, success messages |
| `warning` | Warnings |
| `error` | Errors |
| `muted` | Labels, subtle text, timestamps |
| `text` | Main body text |
| `border` | Table borders, dividers |
| `border_highlight` | Focused/active borders |
| `negative` | Text rendered on colored backgrounds (contrast color) |
| `surface` | Row alternation in tables |
| `base` | Background fill for certain elements |

## Light and Dark Values

Each slot takes a `light` and `dark` value. `tt` detects your terminal's background at startup and picks the appropriate side automatically.

Values can be:
- **Hex colors**: `"#8839ef"`
- **ANSI color numbers**: `"5"` (uses whatever your terminal defines for that number)

If you specify only one side, the other is automatically copied from it:

```toml
[colors]
# This sets both light and dark to the same hex color
primary = { light = "#8839ef" }
```

If you override some slots but not others, `tt` warns about the missing ones and uses defaults for them.

## Terminal Colors Mode

Setting `use_terminal_colors = true` switches the base palette from the Catppuccin hex values to ANSI color numbers. This makes `tt` use whatever colors your terminal theme defines for colors 0–15.

```toml
use_terminal_colors = true

# You can still override individual slots on top of this
[colors]
primary = { light = "5", dark = "13" }
```

**Default ANSI mapping** (when `use_terminal_colors = true`):

| Slot | Light | Dark |
|---|---|---|
| `primary` | `5` (magenta) | `13` (bright magenta) |
| `secondary` | `4` (blue) | `12` (bright blue) |
| `success` | `2` (green) | `10` (bright green) |
| `warning` | `3` (yellow) | `11` (bright yellow) |
| `error` | `1` (red) | `9` (bright red) |
| `muted` | `8` (bright black) | `8` (bright black) |
| `text` | `0` (black) | `7` (white) |
| `border` | `7` (white) | `8` (bright black) |
| `border_highlight` | `5` (magenta) | `13` (bright magenta) |
| `negative` | `7` (white) | `0` (black) |
| `surface` | `7` (white) | `8` (bright black) |
| `base` | `7` (white) | `0` (black) |


## Theme Templates

Ready-made config files for popular color schemes (Gruvbox, Nord, Dracula, Tokyo Night, and others) are available at **https://github.com/FR-SON/tt-themes**. Download a file and place it at your config path to apply a theme.
