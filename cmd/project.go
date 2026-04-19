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
	var interactive bool

	cmd := &cobra.Command{
		Use:   "project",
		Short: "Manage projects",
		Long:  `Provides subcommands to add, list, or edit projects.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if interactive {
				return runProjectInteractiveMode()
			}
			return cmd.Help()
		},
	}

	cmd.Flags().BoolVarP(&interactive, "interactive", "i", false, "Launch interactive mode for project management")

	cmd.AddCommand(newProjectAddCmd())
	cmd.AddCommand(newProjectListCmd())
	cmd.AddCommand(newProjectDeleteCmd())
	cmd.AddCommand(newProjectEditCmd())

	return cmd
}

func newProjectAddCmd() *cobra.Command {
	var name string
	var target string
	var timeframe string

	cmd := &cobra.Command{
		Use:   "add",
		Short: "Add a new project",
		Long:  `Add a new project to the time tracker with an optional goal duration and timeframe.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			var targetDur time.Duration
			if target != "" {
				var err error
				targetDur, err = time.ParseDuration(target)
				if err != nil {
					return logicErr(fmt.Sprintf("invalid target duration: %s\n(e.g., '40h', '7.5h', '1h30m')", err))
				}
			}

			goalTimeframe, err := model.ParseGoalTimeframe(timeframe)
			if err != nil {
				return logicErr(err.Error())
			}

			project := &model.Project{
				Name:          name,
				GoalDuration:  targetDur,
				GoalTimeframe: goalTimeframe,
			}

			if err := store.CreateProject(project); err != nil {
				return logicErr(err.Error())
			}

			fmt.Println(styles.Success(fmt.Sprintf("Successfully added project: %s", project.Name)))
			if project.GoalDuration > 0 {
				fmt.Println(styles.Highlight(
					fmt.Sprintf("%s Goal", project.GoalTimeframe.Label()),
					fmt.Sprintf("%.1f hours", project.GoalDuration.Hours()),
				))
			}
			return nil
		},
	}

	cmd.Flags().StringVarP(&name, "name", "n", "", "Name of the project (required)")
	cmd.Flags().StringVarP(&target, "target", "t", "", "Goal duration (e.g., '40h', '7.5h')")
	cmd.Flags().StringVarP(&timeframe, "timeframe", "f", "weekly", "Goal timeframe: daily, weekly, monthly, yearly")
	_ = cmd.MarkFlagRequired("name")

	return cmd
}

func newProjectListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List all projects",
		Long:  `Lists all projects with their goals.`,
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
			table.Headers("Project Name", "Goal", "Timeframe")

			for _, project := range projects {
				goalStr := "0.0h"
				if project.GoalDuration > 0 {
					goalStr = fmt.Sprintf("%.1fh", project.GoalDuration.Hours())
				}

				table.Row(project.Name, goalStr, project.GoalTimeframe.Label())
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
	var timeframe string

	cmd := &cobra.Command{
		Use:   "edit",
		Short: "Edit a project",
		Long:  `Updates the name, goal duration, and/or goal timeframe of an existing project.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if newName == "" && target == "" && timeframe == "" {
				return logicErr("at least one of --new-name, --target, or --timeframe must be provided")
			}

			var newNamePtr *string
			var targetPtr *time.Duration
			var timeframePtr *model.GoalTimeframe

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

			if timeframe != "" {
				parsed, err := model.ParseGoalTimeframe(timeframe)
				if err != nil {
					return logicErr(err.Error())
				}
				timeframePtr = &parsed
			}

			if err := store.UpdateProject(name, newNamePtr, targetPtr, timeframePtr); err != nil {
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
	cmd.Flags().StringVarP(&target, "target", "t", "", "New goal duration (e.g., '40h', '7.5h')")
	cmd.Flags().StringVarP(&timeframe, "timeframe", "f", "", "New goal timeframe: daily, weekly, monthly, yearly")
	_ = cmd.MarkFlagRequired("name")

	return cmd
}
