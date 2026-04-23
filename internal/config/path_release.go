//go:build release

package config

import "github.com/adrg/xdg"

func Path() string {
	path, err := xdg.ConfigFile("tt/config.toml")
	if err != nil {
		return ""
	}
	return path
}
