package cmd

import (
	"fmt"
	"strings"
	"time"

	"github.com/fr-son/tt/internal/model"
	"github.com/fr-son/tt/internal/styles"
	"github.com/spf13/cobra"
)

func newProjectCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "project",
		Short: "Manage projects",
		Long:  `Provides subcommands to add, list, or edit projects.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}

	cmd.AddCommand(newProjectAddCmd())
	cmd.AddCommand(newProjectListCmd())
	cmd.AddCommand(newProjectDeleteCmd())
	cmd.AddCommand(newProjectEditCmd())

	return cmd
}

func newProjectAddCmd() *cobra.Command {
	var name string
	var target string

	cmd := &cobra.Command{
		Use:   "add",
		Short: "Add a new project",
		Long:  `Add a new project to the time tracker with an optional weekly target duration.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			var targetDur time.Duration
			if target != "" {
				var err error
				targetDur, err = time.ParseDuration(target)
				if err != nil {
					return logicErr(fmt.Sprintf("invalid target duration: %s\n(e.g., '40h', '7.5h', '1h30m')", err))
				}
			}

			project := &model.Project{
				Name:         name,
				WeeklyTarget: targetDur,
			}

			if err := store.CreateProject(project); err != nil {
				return logicErr(err.Error())
			}

			fmt.Println(styles.Success(fmt.Sprintf("Successfully added project: %s", project.Name)))
			if project.WeeklyTarget > 0 {
				fmt.Println(styles.Highlight("Weekly Target", fmt.Sprintf("%.1f hours", project.WeeklyTarget.Hours())))
			}
			return nil
		},
	}

	cmd.Flags().StringVarP(&name, "name", "n", "", "Name of the project (required)")
	cmd.Flags().StringVarP(&target, "target", "t", "", "Weekly target duration (e.g., '40h', '7.5h')")
	_ = cmd.MarkFlagRequired("name")

	return cmd
}

func newProjectListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List all projects",
		Long:  `Lists all projects with their weekly targets.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			projects, err := store.GetAllProjects()
			if err != nil {
				return logicErr(err.Error())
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
}

func newProjectDeleteCmd() *cobra.Command {
	var name string

	cmd := &cobra.Command{
		Use:   "delete",
		Short: "Delete a project",
		Long:  `Deletes a project and all its associated time entries.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			count, err := store.CountEntriesForProject(name)
			if err != nil {
				return logicErr(err.Error())
			}

			warningMsg := fmt.Sprintf("This will delete project '%s'", name)
			if count > 0 {
				warningMsg += fmt.Sprintf(" and %d time entries", count)
			}
			warningMsg += "."
			fmt.Println(styles.Warning(warningMsg))

			confirmed, err := confirmAction("Are you sure? (y/n): ")
			if err != nil {
				return logicErr(err.Error())
			}
			if !confirmed {
				fmt.Println(styles.Info("Deletion cancelled."))
				return nil
			}

			if err := store.DeleteProject(name); err != nil {
				return logicErr(err.Error())
			}

			fmt.Println(styles.Success(fmt.Sprintf("Successfully deleted project '%s'.", name)))
			return nil
		},
	}

	cmd.Flags().StringVarP(&name, "name", "n", "", "Name of the project to delete (required)")
	_ = cmd.MarkFlagRequired("name")

	return cmd
}

func newProjectEditCmd() *cobra.Command {
	var name string
	var newName string
	var target string

	cmd := &cobra.Command{
		Use:   "edit",
		Short: "Edit a project",
		Long:  `Updates the name and/or weekly target of an existing project.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if newName == "" && target == "" {
				return logicErr("at least one of --new-name or --target must be provided")
			}

			var newNamePtr *string
			var targetPtr *time.Duration

			if newName != "" {
				newNamePtr = &newName
			}

			if target != "" {
				parsedTarget, err := time.ParseDuration(target)
				if err != nil {
					return logicErr(fmt.Sprintf("invalid target duration: %s\n(e.g., '40h', '7.5h', '1h30m')", err))
				}
				targetPtr = &parsedTarget
			}

			if err := store.UpdateProject(name, newNamePtr, targetPtr); err != nil {
				if strings.Contains(err.Error(), "UNIQUE") {
					return logicErr(fmt.Sprintf("a project with name '%s' already exists", newName))
				}
				return logicErr(err.Error())
			}

			fmt.Println(styles.Success(fmt.Sprintf("Successfully updated project '%s'.", name)))
			return nil
		},
	}

	cmd.Flags().StringVarP(&name, "name", "n", "", "Name of the project to edit (required)")
	cmd.Flags().StringVar(&newName, "new-name", "", "New name for the project")
	cmd.Flags().StringVarP(&target, "target", "t", "", "New weekly target duration (e.g., '40h', '7.5h')")
	_ = cmd.MarkFlagRequired("name")

	return cmd
}
