package cmd

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/fr-son/timetrack-cli/internal/model"
	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/tw"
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

	projectListCmd := &cobra.Command{
		Use:   "list",
		Short: "List all projects",
		Long:  `Lists all projects with their weekly targets.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			projects, err := store.GetAllProjects()
			if err != nil {
				return err
			}

			if len(projects) == 0 {
				fmt.Println("No projects found.")
				return nil
			}

			table := tablewriter.NewWriter(os.Stdout)
			table.Header("Project Name", "Weekly Target")
			table.Options(
				tablewriter.WithRendition(tw.Rendition{
					Borders: tw.Border{
						Top:    tw.Off,
						Bottom: tw.Off,
						Left:   tw.Off,
						Right:  tw.Off,
					},
				}),
			)

			for _, project := range projects {
				targetStr := "0.0h"
				if project.WeeklyTarget > 0 {
					targetStr = fmt.Sprintf("%.1fh", project.WeeklyTarget.Hours())
				}

				row := []string{
					project.Name,
					targetStr,
				}
				if err := table.Append(row); err != nil {
					return err
				}
			}

			if err := table.Render(); err != nil {
				return err
			}
			return nil
		},
	}
	projectCmd.AddCommand(projectListCmd)

	deleteFlags := struct {
		Name string
	}{}
	projectDeleteCmd := &cobra.Command{
		Use:   "delete",
		Short: "Delete a project",
		Long:  `Deletes a project and all its associated time entries.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if deleteFlags.Name == "" {
				return fmt.Errorf("project name cannot be empty")
			}

			count, err := store.CountEntriesForProject(deleteFlags.Name)
			if err != nil {
				return err
			}

			fmt.Printf("WARNING: This will delete project '%s'", deleteFlags.Name)
			if count > 0 {
				fmt.Printf(" and %d time entries", count)
			}
			fmt.Println(".")
			fmt.Print("Are you sure? (y/n): ")

			var response string
			_, err = fmt.Scanln(&response)
			if err != nil {
				return fmt.Errorf("failed to read confirmation: %w", err)
			}

			response = strings.ToLower(strings.TrimSpace(response))
			if response != "y" && response != "yes" {
				fmt.Println("Deletion cancelled.")
				return nil
			}

			if err := store.DeleteProject(deleteFlags.Name); err != nil {
				return err
			}

			fmt.Printf("Successfully deleted project '%s'.\n", deleteFlags.Name)
			return nil
		},
	}
	projectDeleteCmd.Flags().StringVarP(&deleteFlags.Name, "name", "n", "", "Name of the project to delete (required)")
	projectCmd.AddCommand(projectDeleteCmd)

	editFlags := struct {
		Name    string
		NewName string
		Target  string
	}{}
	projectEditCmd := &cobra.Command{
		Use:   "edit",
		Short: "Edit a project",
		Long:  `Updates the name and/or weekly target of an existing project.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if editFlags.Name == "" {
				return fmt.Errorf("project name cannot be empty")
			}

			// Check if at least one update field is provided
			if editFlags.NewName == "" && editFlags.Target == "" {
				return fmt.Errorf("at least one of --new-name or --target must be provided")
			}

			var newName *string
			var target *time.Duration

			if editFlags.NewName != "" {
				newName = &editFlags.NewName
			}

			if editFlags.Target != "" {
				parsedTarget, err := time.ParseDuration(editFlags.Target)
				if err != nil {
					return fmt.Errorf("invalid target duration: %w\n(e.g., '40h', '7.5h', '1h30m')", err)
				}
				target = &parsedTarget
			}

			if err := store.UpdateProject(editFlags.Name, newName, target); err != nil {
				if strings.Contains(err.Error(), "UNIQUE") {
					return fmt.Errorf("a project with name '%s' already exists", editFlags.NewName)
				}
				return err
			}

			fmt.Printf("Successfully updated project '%s'.\n", editFlags.Name)
			return nil
		},
	}
	projectEditCmd.Flags().StringVarP(&editFlags.Name, "name", "n", "", "Name of the project to edit (required)")
	projectEditCmd.Flags().StringVar(&editFlags.NewName, "new-name", "", "New name for the project")
	projectEditCmd.Flags().StringVarP(&editFlags.Target, "target", "t", "", "New weekly target duration (e.g., '40h', '7.5h')")
	projectCmd.AddCommand(projectEditCmd)

	return projectCmd
}
