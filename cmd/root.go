package cmd

import (
	"fmt"
	"os"

	"github.com/fr-son/tt/internal/config"
	"github.com/fr-son/tt/internal/database"
	"github.com/fr-son/tt/internal/logger"
	"github.com/fr-son/tt/internal/styles"
	"github.com/spf13/cobra"
)

var (
	// Version information set by ldflags during build
	Version    = "dev"
	Commit     = "none"
	CommitDate = "unknown"
	TreeState  = "unknown"
)

var store *database.Store

var rootCmd = &cobra.Command{
	Use:           "tt",
	SilenceErrors: true,
	Short:         "A CLI tool for tracking time spent on projects",
	Long:          `tt is a command-line application that helps you track time spent on various projects.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
	if store != nil {
		store.Close()
	}
}

func init() {
	logger.Log.Debug("Initializing root command...")
	cobra.OnInitialize(initConfig, initDatabase)
	rootCmd.AddCommand(newProjectCmd())
	rootCmd.AddCommand(newStartCmd())
	rootCmd.AddCommand(newStopCmd())
	rootCmd.AddCommand(newStatusCmd())
	rootCmd.AddCommand(newReportCmd())
	rootCmd.AddCommand(newEntryCmd())
	rootCmd.AddCommand(newVersionCmd())
}

func initConfig() {
	cfg, warnings, err := config.Load(config.Path())
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: failed to load config: %s\n", err)
		return
	}
	for _, w := range warnings {
		fmt.Fprintf(os.Stderr, "Config warning: %s\n", w)
	}
	styles.Init(cfg)
}

func newVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print version information",
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Printf("tt version %s\n", Version)
			fmt.Printf("  commit: %s\n", Commit)
			fmt.Printf("  built: %s\n", CommitDate)
			fmt.Printf("  tree state: %s\n", TreeState)
			return nil
		},
	}
}
