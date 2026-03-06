//go:build release

package config

import "github.com/adrg/xdg"

// Path returns the config file path for release builds (~/.config/tt/config.toml).
func Path() string {
	path, err := xdg.ConfigFile("tt/config.toml")
	if err != nil {
		return ""
	}
	return path
}
