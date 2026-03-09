package cmd

import (
	"fmt"
	"time"

	"github.com/charmbracelet/huh"
	"github.com/fr-son/tt/internal/model"
	"github.com/fr-son/tt/internal/styles"
)

const addNewProjectSentinel = int64(-1)

func runProjectInteractiveMode() error {
	for {
		continueLoop, err := runProjectInteractiveSession()
		if err != nil {
			return err
		}
		if !continueLoop {
			fmt.Println(styles.Info("Goodbye!"))
			return nil
		}
	}
}

func runProjectInteractiveSession() (bool, error) {
	projects, err := store.GetAllProjects()
	if err != nil {
		return false, err
	}

	options := []huh.Option[int64]{
		huh.NewOption("+ Add new project", addNewProjectSentinel),
	}
	for _, p := range projects {
		label := formatProjectForSelection(p)
		options = append(options, huh.NewOption(label, p.ID))
	}

	var selectedID int64
	selectForm := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[int64]().
				Title("Select a project to manage").
				Options(options...).
				Value(&selectedID).
				Height(defaultSelectHeight),
		),
	).WithTheme(huh.ThemeCatppuccin())

	if err := selectForm.Run(); err != nil {
		return false, err
	}

	if selectedID == addNewProjectSentinel {
		if err := handleAddProject(); err != nil {
			return false, err
		}
	} else {
		var selected model.Project
		for _, p := range projects {
			if p.ID == selectedID {
				selected = p
				break
			}
		}

		var action string
		actionForm := huh.NewForm(
			huh.NewGroup(
				huh.NewSelect[string]().
					Title(fmt.Sprintf("What would you like to do with '%s'?", selected.Name)).
					Options(
						huh.NewOption("Edit", "edit"),
						huh.NewOption("Delete", "delete"),
						huh.NewOption("Cancel", "cancel"),
					).
					Value(&action),
			),
		).WithTheme(huh.ThemeCatppuccin())

		if err := actionForm.Run(); err != nil {
			return false, err
		}

		switch action {
		case "edit":
			if err := handleEditProject(selected); err != nil {
				return false, err
			}
		case "delete":
			if err := handleDeleteProject(selected); err != nil {
				return false, err
			}
		case "cancel":
			fmt.Println(styles.Info("Operation cancelled."))
		}
	}

	var continueManaging bool
	continueForm := huh.NewForm(
		huh.NewGroup(
			huh.NewConfirm().
				Title("Manage another project?").
				Value(&continueManaging),
		),
	).WithTheme(huh.ThemeCatppuccin())

	if err := continueForm.Run(); err != nil {
		return false, err
	}

	return continueManaging, nil
}

func handleAddProject() error {
	var name string
	var goalStr string
	var timeframe string

	addForm := huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Title("Project Name").
				Value(&name).
				Validate(func(s string) error {
					if s == "" {
						return fmt.Errorf("project name is required")
					}
					return nil
				}),
			huh.NewInput().
				Title("Goal Duration").
				Description("e.g., '40h', '8h', '160h' (leave empty for no goal)").
				Value(&goalStr).
				Validate(func(s string) error {
					if s == "" {
						return nil
					}
					_, err := time.ParseDuration(s)
					if err != nil {
						return fmt.Errorf("invalid duration format")
					}
					return nil
				}),
			huh.NewSelect[string]().
				Title("Goal Timeframe").
				Options(
					huh.NewOption("Daily", "daily"),
					huh.NewOption("Weekly", "weekly"),
					huh.NewOption("Monthly", "monthly"),
					huh.NewOption("Yearly", "yearly"),
				).
				Value(&timeframe),
		),
	).WithTheme(huh.ThemeCatppuccin())

	if err := addForm.Run(); err != nil {
		return err
	}

	var goalDuration time.Duration
	if goalStr != "" {
		var err error
		goalDuration, err = time.ParseDuration(goalStr)
		if err != nil {
			return fmt.Errorf("invalid duration: %w", err)
		}
	}

	goalTimeframe, err := model.ParseGoalTimeframe(timeframe)
	if err != nil {
		return err
	}

	project := &model.Project{
		Name:          name,
		GoalDuration:  goalDuration,
		GoalTimeframe: goalTimeframe,
	}

	if err := store.CreateProject(project); err != nil {
		return err
	}

	fmt.Println(styles.Success(fmt.Sprintf("Successfully added project: %s", name)))
	if goalDuration > 0 {
		fmt.Println(styles.Highlight(
			fmt.Sprintf("%s Goal", goalTimeframe.Label()),
			fmt.Sprintf("%.1f hours", goalDuration.Hours()),
		))
	}
	return nil
}

func handleEditProject(project model.Project) error {
	name := project.Name
	goalStr := formatDurationForEdit(project.GoalDuration)
	timeframe := string(project.GoalTimeframe)

	editForm := huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Title("Project Name").
				Value(&name).
				Validate(func(s string) error {
					if s == "" {
						return fmt.Errorf("project name is required")
					}
					return nil
				}),
			huh.NewInput().
				Title("Goal Duration").
				Description("e.g., '40h', '8h', '160h' (leave empty for no goal)").
				Value(&goalStr).
				Validate(func(s string) error {
					if s == "" {
						return nil
					}
					_, err := time.ParseDuration(s)
					if err != nil {
						return fmt.Errorf("invalid duration format")
					}
					return nil
				}),
			huh.NewSelect[string]().
				Title("Goal Timeframe").
				Options(
					huh.NewOption("Daily", "daily"),
					huh.NewOption("Weekly", "weekly"),
					huh.NewOption("Monthly", "monthly"),
					huh.NewOption("Yearly", "yearly"),
				).
				Value(&timeframe),
		),
	).WithTheme(huh.ThemeCatppuccin())

	if err := editForm.Run(); err != nil {
		return err
	}

	// Determine what changed
	var newNamePtr *string
	var goalDurationPtr *time.Duration
	var goalTimeframePtr *model.GoalTimeframe

	if name != project.Name {
		newNamePtr = &name
	}

	if goalStr != formatDurationForEdit(project.GoalDuration) {
		var dur time.Duration
		if goalStr != "" {
			var err error
			dur, err = time.ParseDuration(goalStr)
			if err != nil {
				return fmt.Errorf("invalid duration: %w", err)
			}
		}
		goalDurationPtr = &dur
	}

	if timeframe != string(project.GoalTimeframe) {
		parsed, err := model.ParseGoalTimeframe(timeframe)
		if err != nil {
			return err
		}
		goalTimeframePtr = &parsed
	}

	if newNamePtr == nil && goalDurationPtr == nil && goalTimeframePtr == nil {
		fmt.Println(styles.Info("No changes made."))
		return nil
	}

	if err := store.UpdateProject(project.Name, newNamePtr, goalDurationPtr, goalTimeframePtr); err != nil {
		return err
	}

	fmt.Println(styles.Success(fmt.Sprintf("Successfully updated project '%s'.", project.Name)))
	return nil
}

func handleDeleteProject(project model.Project) error {
	count, err := store.CountEntriesForProject(project.Name)
	if err != nil {
		return err
	}

	warningMsg := fmt.Sprintf("This will delete project '%s'", project.Name)
	if count > 0 {
		warningMsg += fmt.Sprintf(" and %d time entries", count)
	}
	warningMsg += "."
	fmt.Println(styles.Warning(warningMsg))

	var confirmDelete bool
	confirmForm := huh.NewForm(
		huh.NewGroup(
			huh.NewConfirm().
				Title("Are you sure you want to delete this project?").
				Affirmative("Yes").
				Negative("No").
				Value(&confirmDelete),
		),
	).WithTheme(huh.ThemeCatppuccin())

	if err := confirmForm.Run(); err != nil {
		return err
	}

	if !confirmDelete {
		fmt.Println(styles.Info("Deletion cancelled."))
		return nil
	}

	if err := store.DeleteProject(project.Name); err != nil {
		return err
	}

	fmt.Println(styles.Success(fmt.Sprintf("Successfully deleted project '%s'.", project.Name)))
	return nil
}

func formatProjectForSelection(p model.Project) string {
	goalStr := "no goal"
	if p.GoalDuration > 0 {
		goalStr = fmt.Sprintf("%.1fh %s", p.GoalDuration.Hours(), p.GoalTimeframe.Label())
	}
	return fmt.Sprintf("%s | %s", p.Name, goalStr)
}

func formatDurationForEdit(d time.Duration) string {
	if d == 0 {
		return ""
	}
	h := int(d.Hours())
	m := int(d.Minutes()) % 60
	if m == 0 {
		return fmt.Sprintf("%dh", h)
	}
	return fmt.Sprintf("%dh%dm", h, m)
}
