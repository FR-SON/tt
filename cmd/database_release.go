//go:build release

package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/fr-son/tt/internal/database"
	"github.com/fr-son/tt/internal/logger"
)

func initDatabase() {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to get user home directory: %s\n", err)
		os.Exit(1)
	}

	configDir := filepath.Join(homeDir, ".config", "timetrack")
	if err := os.MkdirAll(configDir, 0755); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to create config directory: %s\n", err)
		os.Exit(1)
	}

	dbPath := filepath.Join(configDir, "timetrack.db")
	logger.Log.Debugf("Using release database at: %s", dbPath)

	s, err := database.NewStore(dbPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to initialize database: %s\n", err)
		os.Exit(1)
	}
	if err := s.Init(); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to set up database schema: %s\n", err)
		os.Exit(1)
	}
	store = s
	logger.Log.Debug("Database initialized successfully.")
}
