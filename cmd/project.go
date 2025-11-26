package cmd

import (
	"fmt"
	"time"

	"github.com/fr-son/timetrack-cli/internal/model"
	"github.com/spf13/cobra"
)

type projectAddFlags struct {
	Name   string
	Target string
}

func newProjectCmd() *cobra.Command {
	projectCmd := &cobra.Command{
		Use:   "project",
		Short: "Manage projects",
		Long:  `Provides subcommands to add, list, or edit projects.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}

	flags := &projectAddFlags{}
	projectAddCmd := &cobra.Command{
		Use:   "add",
		Short: "Add a new project",
		Long:  `Add a new project to the time tracker with an optional weekly target duration.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if flags.Name == "" {
				return fmt.Errorf("project name cannot be empty")
			}

			var target time.Duration
			if flags.Target != "" {
				var err error
				target, err = time.ParseDuration(flags.Target)
				if err != nil {
					return fmt.Errorf("invalid target duration: %w\n(e.g., '40h', '7.5h', '1h30m')", err)
				}
			}

			project := &model.Project{
				Name:         flags.Name,
				WeeklyTarget: target,
			}

			if err := store.CreateProject(project); err != nil {
				return err
			}

			fmt.Printf("Successfully added project: %s\n", project.Name)
			if project.WeeklyTarget > 0 {
				fmt.Printf("Weekly Target: %.1f hours\n", project.WeeklyTarget.Hours())
			}
			return nil
		},
	}

	projectAddCmd.Flags().StringVarP(&flags.Name, "name", "n", "", "Name of the project (required)")
	projectAddCmd.Flags().StringVarP(&flags.Target, "target", "t", "", "Weekly target duration (e.g., '40h', '7.5h')")
	projectCmd.AddCommand(projectAddCmd)

	return projectCmd
}
