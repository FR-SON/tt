//go:build release

package cmd

import (
	"fmt"
	"os"

	"github.com/adrg/xdg"
	"github.com/fr-son/tt/internal/database"
	"github.com/fr-son/tt/internal/logger"
)

func initDatabase() {
	dbPath, err := xdg.DataFile("tt/tt.db")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to determine database path: %s\n", err)
		os.Exit(1)
	}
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
