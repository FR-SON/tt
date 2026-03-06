//go:build !release

package config

import (
	"os"
	"path/filepath"
)

// Path returns the config file path for development builds (next to binary).
func Path() string {
	exePath, err := os.Executable()
	if err != nil {
		return ".tt.toml"
	}
	return filepath.Join(filepath.Dir(exePath), ".tt.toml")
}
