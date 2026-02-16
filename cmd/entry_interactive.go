package cmd

import (
	"fmt"
	"time"

	"github.com/charmbracelet/huh"
	"github.com/fr-son/tt/internal/formatter"
	"github.com/fr-son/tt/internal/model"
	"github.com/fr-son/tt/internal/styles"
)

func runInteractiveMode(projectFilter string) error {
	for {
		continueLoop, err := runInteractiveSession(projectFilter)
		if err != nil {
			return err
		}
		if !continueLoop {
			fmt.Println(styles.Info("Goodbye!"))
			return nil
		}
	}
}

func runInteractiveSession(projectFilter string) (bool, error) {
	entries, err := store.GetLastEntries(defaultEntryLimit, projectFilter)
	if err != nil {
		return false, err
	}

	if len(entries) == 0 {
		msg := "No entries found"
		if projectFilter != "" {
			msg += fmt.Sprintf(" for project '%s'", projectFilter)
		}
		fmt.Println(styles.Info(msg + "."))
		return false, nil
	}

	entryOptions := make([]huh.Option[int64], len(entries))
	for i, entry := range entries {
		label := formatEntryForSelection(entry)
		entryOptions[i] = huh.NewOption(label, entry.ID)
	}

	var selectedEntryID int64
	selectEntryForm := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[int64]().
				Title("Select an entry to manage").
				Options(entryOptions...).
				Value(&selectedEntryID).
				Height(defaultSelectHeight),
		),
	).WithTheme(huh.ThemeCatppuccin())

	err = selectEntryForm.Run()
	if err != nil {
		return false, err
	}

	var action string
	actionForm := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("What would you like to do?").
				Options(
					huh.NewOption("Edit", "edit"),
					huh.NewOption("Delete", "delete"),
					huh.NewOption("Cancel", "cancel"),
				).
				Value(&action),
		),
	).WithTheme(huh.ThemeCatppuccin())

	err = actionForm.Run()
	if err != nil {
		return false, err
	}

	switch action {
	case "edit":
		err = handleEditEntry(selectedEntryID)
		if err != nil {
			return false, err
		}
	case "delete":
		err = handleDeleteEntry(selectedEntryID)
		if err != nil {
			return false, err
		}
	case "cancel":
		fmt.Println(styles.Info("Operation cancelled."))
	}

	var continueManaging bool
	continueForm := huh.NewForm(
		huh.NewGroup(
			huh.NewConfirm().
				Title("Manage another entry?").
				Value(&continueManaging),
		),
	).WithTheme(huh.ThemeCatppuccin())

	err = continueForm.Run()
	if err != nil {
		return false, err
	}

	return continueManaging, nil
}

func formatEntryForSelection(entry model.EntryWithProject) string {
	startDate := entry.StartTime.Format(formatter.DateOnlyFormat)
	startTime := entry.StartTime.Format(formatter.TimeOnlyFormat)
	endTime := formatter.FormatTimeShort(entry.EndTime)
	duration := formatter.FormatDuration(entry.StartTime, entry.EndTime)

	return fmt.Sprintf("%d | %s | %s %s - %s | %s",
		entry.ID, entry.ProjectName, startDate, startTime, endTime, duration)
}

func handleEditEntry(entryID int64) error {
	entry, err := store.GetEntryByID(entryID)
	if err != nil {
		return err
	}

	originalStartTimeStr := entry.StartTime.Format(formatter.DateTimeFormat)
	startTimeStr := originalStartTimeStr
	var originalEndTimeStr string
	var endTimeStr string
	if entry.EndTime != nil {
		originalEndTimeStr = entry.EndTime.Format(formatter.DateTimeFormat)
		endTimeStr = originalEndTimeStr
	}

	editForm := huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Title("Start Time").
				Description("Format: YYYY-MM-DD HH:mm").
				Value(&startTimeStr).
				Validate(func(s string) error {
					_, err := parseTimeString(s)
					if err != nil {
						return fmt.Errorf("invalid time format")
					}
					return nil
				}),
			huh.NewInput().
				Title("End Time").
				Description("Format: YYYY-MM-DD HH:mm (leave unchanged or empty for active)").
				Value(&endTimeStr).
				Validate(func(s string) error {
					if s == "" {
						return nil
					}
					_, err := parseTimeString(s)
					if err != nil {
						return fmt.Errorf("invalid time format")
					}
					return nil
				}),
		),
	).WithTheme(huh.ThemeCatppuccin())

	err = editForm.Run()
	if err != nil {
		return err
	}

	// Determine what to update
	var newStartTime *time.Time
	var newEndTime *time.Time

	// Check if start time was changed
	if startTimeStr != originalStartTimeStr {
		parsed, err := parseTimeString(startTimeStr)
		if err != nil {
			return fmt.Errorf("invalid start time: %w", err)
		}
		newStartTime = &parsed
	}

	// Check if end time was changed
	if endTimeStr != originalEndTimeStr {
		if endTimeStr != "" {
			parsed, err := parseTimeString(endTimeStr)
			if err != nil {
				return fmt.Errorf("invalid end time: %w", err)
			}
			newEndTime = &parsed
		}
		// Note: clearing end time (making active) is not supported by UpdateEntryTimes
	}

	// Validate times if both are being set
	finalStartTime := entry.StartTime
	if newStartTime != nil {
		finalStartTime = *newStartTime
	}
	var finalEndTime *time.Time
	if newEndTime != nil {
		finalEndTime = newEndTime
	} else {
		finalEndTime = entry.EndTime
	}

	if finalEndTime != nil && (finalEndTime.Before(finalStartTime) || finalEndTime.Equal(finalStartTime)) {
		return fmt.Errorf("end time must be after start time")
	}

	// Only call update if something changed
	if newStartTime != nil || newEndTime != nil {
		err = store.UpdateEntryTimes(entryID, newStartTime, newEndTime)
		if err != nil {
			return err
		}
	}

	updatedEntry, err := store.GetEntryByID(entryID)
	if err != nil {
		return err
	}

	durationMsg := formatter.FormatDuration(updatedEntry.StartTime, updatedEntry.EndTime)

	successMsg := fmt.Sprintf("Entry %d updated successfully: %s - %s | %s",
		entryID,
		updatedEntry.StartTime.Format(formatter.DateTimeFormat),
		formatter.FormatTime(updatedEntry.EndTime),
		durationMsg,
	)
	fmt.Println(styles.Success(successMsg))

	return nil
}

func handleDeleteEntry(entryID int64) error {
	entry, err := store.GetEntryByID(entryID)
	if err != nil {
		return err
	}

	detailsMsg := fmt.Sprintf("Entry %d: %s - %s",
		entryID,
		entry.StartTime.Format(formatter.DateTimeFormat),
		formatter.FormatTime(entry.EndTime))

	fmt.Println(styles.Warning(detailsMsg))

	var confirmDelete bool
	confirmForm := huh.NewForm(
		huh.NewGroup(
			huh.NewConfirm().
				Title("Are you sure you want to delete this entry?").
				Affirmative("Yes").
				Negative("No").
				Value(&confirmDelete),
		),
	).WithTheme(huh.ThemeCatppuccin())

	err = confirmForm.Run()
	if err != nil {
		return err
	}

	if !confirmDelete {
		fmt.Println(styles.Info("Deletion cancelled."))
		return nil
	}

	err = store.DeleteEntry(entryID)
	if err != nil {
		return err
	}

	fmt.Println(styles.Success(fmt.Sprintf("Entry %d deleted successfully.", entryID)))
	return nil
}
