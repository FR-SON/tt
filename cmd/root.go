package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/fr-son/timetrack-cli/internal/database"
	"github.com/fr-son/timetrack-cli/internal/logger"
	"github.com/spf13/cobra"
)

var store *database.Store

var rootCmd = &cobra.Command{
	Use:   "timetrack",
	Short: "A CLI tool for tracking time spent on projects",
	Long:  `timetrack is a command-line application that helps you track time spent on various projects.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "Error: %s\n", err)
		os.Exit(1)
	}
}

func init() {
	logger.Debug("Initializing root command...")
	cobra.OnInitialize(initDatabase)
	rootCmd.AddCommand(newProjectCmd())
	rootCmd.AddCommand(newStartCmd())
	rootCmd.AddCommand(newStopCmd())
	rootCmd.AddCommand(newStatusCmd())
	rootCmd.AddCommand(newReportCmd())
	rootCmd.AddCommand(newEntryCmd())
}

func initDatabase() {
	exePath, err := os.Executable()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to get executable path: %s\n", err)
		os.Exit(1)
	}
	exeDir := filepath.Dir(exePath)
	dbPath := filepath.Join(exeDir, ".timetrack.db")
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
