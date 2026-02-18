package cmd

import (
	"fmt"
	"strings"
	"time"

	"github.com/fr-son/tt/internal/model"
	"github.com/fr-son/tt/internal/styles"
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
				return logicErr(cmd, "project name cannot be empty")
			}

			var target time.Duration
			if flags.Target != "" {
				var err error
				target, err = time.ParseDuration(flags.Target)
				if err != nil {
					return logicErr(cmd, fmt.Sprintf("invalid target duration: %s\n(e.g., '40h', '7.5h', '1h30m')", err))
				}
			}

			project := &model.Project{
				Name:         flags.Name,
				WeeklyTarget: target,
			}

			if err := store.CreateProject(project); err != nil {
				return logicErr(cmd, err.Error())
			}

			fmt.Println(styles.Success(fmt.Sprintf("Successfully added project: %s", project.Name)))
			if project.WeeklyTarget > 0 {
				fmt.Println(styles.Highlight("Weekly Target", fmt.Sprintf("%.1f hours", project.WeeklyTarget.Hours())))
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
				return logicErr(cmd, err.Error())
			}

			if len(projects) == 0 {
				fmt.Println(styles.Info("No projects found."))
				return nil
			}

			table := styles.NewStyledTable()
			table.Headers("Project Name", "Weekly Target")

			for _, project := range projects {
				targetStr := "0.0h"
				if project.WeeklyTarget > 0 {
					targetStr = fmt.Sprintf("%.1fh", project.WeeklyTarget.Hours())
				}

				table.Row(project.Name, targetStr)
			}

			fmt.Println(styles.RenderTable(table))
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
				return logicErr(cmd, "project name cannot be empty")
			}

			count, err := store.CountEntriesForProject(deleteFlags.Name)
			if err != nil {
				return logicErr(cmd, err.Error())
			}

			warningMsg := fmt.Sprintf("This will delete project '%s'", deleteFlags.Name)
			if count > 0 {
				warningMsg += fmt.Sprintf(" and %d time entries", count)
			}
			warningMsg += "."
			fmt.Println(styles.Warning(warningMsg))
			fmt.Print("Are you sure? (y/n): ")

			var response string
			_, err = fmt.Scanln(&response)
			if err != nil {
				return logicErr(cmd, fmt.Sprintf("failed to read confirmation: %s", err))
			}

			response = strings.ToLower(strings.TrimSpace(response))
			if response != "y" && response != "yes" {
				fmt.Println(styles.Info("Deletion cancelled."))
				return nil
			}

			if err := store.DeleteProject(deleteFlags.Name); err != nil {
				return logicErr(cmd, err.Error())
			}

			fmt.Println(styles.Success(fmt.Sprintf("Successfully deleted project '%s'.", deleteFlags.Name)))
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
				return logicErr(cmd, "project name cannot be empty")
			}

			// Check if at least one update field is provided
			if editFlags.NewName == "" && editFlags.Target == "" {
				return logicErr(cmd, "at least one of --new-name or --target must be provided")
			}

			var newName *string
			var target *time.Duration

			if editFlags.NewName != "" {
				newName = &editFlags.NewName
			}

			if editFlags.Target != "" {
				parsedTarget, err := time.ParseDuration(editFlags.Target)
				if err != nil {
					return logicErr(cmd, fmt.Sprintf("invalid target duration: %s\n(e.g., '40h', '7.5h', '1h30m')", err))
				}
				target = &parsedTarget
			}

			if err := store.UpdateProject(editFlags.Name, newName, target); err != nil {
				if strings.Contains(err.Error(), "UNIQUE") {
					return logicErr(cmd, fmt.Sprintf("a project with name '%s' already exists", editFlags.NewName))
				}
				return logicErr(cmd, err.Error())
			}

			fmt.Println(styles.Success(fmt.Sprintf("Successfully updated project '%s'.", editFlags.Name)))
			return nil
		},
	}
	projectEditCmd.Flags().StringVarP(&editFlags.Name, "name", "n", "", "Name of the project to edit (required)")
	projectEditCmd.Flags().StringVar(&editFlags.NewName, "new-name", "", "New name for the project")
	projectEditCmd.Flags().StringVarP(&editFlags.Target, "target", "t", "", "New weekly target duration (e.g., '40h', '7.5h')")
	projectCmd.AddCommand(projectEditCmd)

	return projectCmd
}
