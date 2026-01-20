//go:build !release

package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/fr-son/timetrack-cli/internal/database"
	"github.com/fr-son/timetrack-cli/internal/logger"
)

func initDatabase() {
	exePath, err := os.Executable()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to get executable path: %s\n", err)
		os.Exit(1)
	}
	exeDir := filepath.Dir(exePath)
	dbPath := filepath.Join(exeDir, ".timetrack.db")
	logger.Debug("Using development database at: %s", dbPath)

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
	logger.Debug("Database initialized successfully.")
}
