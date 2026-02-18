package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/fr-son/tt/internal/formatter"
	"github.com/fr-son/tt/internal/styles"
	"github.com/spf13/cobra"
)

// Command display constants
const (
	defaultEntryLimit   = 10
	defaultSelectHeight = 10
)

func newEntryCmd() *cobra.Command {
	var interactive bool
	var projectName string

	entryCmd := &cobra.Command{
		Use:   "entry",
		Short: "Manage time entries",
		Long:  `List, edit, and delete time tracking entries.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if interactive {
				return runInteractiveMode(projectName)
			}
			return cmd.Help()
		},
	}

	entryCmd.Flags().BoolVarP(&interactive, "interactive", "i", false, "Launch interactive mode for entry management")
	entryCmd.Flags().StringVarP(&projectName, "project", "p", "", "Filter entries by project name (interactive mode only)")

	entryCmd.AddCommand(newEntryListCmd())
	entryCmd.AddCommand(newEntryDeleteCmd())
	entryCmd.AddCommand(newEntryEditCmd())

	return entryCmd
}

func newEntryListCmd() *cobra.Command {
	var limit int
	var projectName string

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List recent time entries",
		Long:  `Display the most recent time entries with ID, project, date, and duration.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			entries, err := store.GetLastEntries(limit, projectName)
			if err != nil {
				return logicErr(cmd, err.Error())
			}

			if len(entries) == 0 {
				fmt.Println(styles.Info("No entries found."))
				return nil
			}

			table := styles.NewStyledTable()
			table.Headers("ID", "Project", "Day", "Date", "Start", "End", "Duration")

			for _, entry := range entries {
				weekday := entry.StartTime.Weekday().String()[:3]
				date := entry.StartTime.Format(formatter.DateOnlyFormat)
				startTime := entry.StartTime.Format(formatter.TimeOnlyFormat)

				var endTime string
				var duration string

				if entry.EndTime != nil {
					endTime = entry.EndTime.Format(formatter.TimeOnlyFormat)
					duration = formatter.FormatDuration(entry.StartTime, entry.EndTime)
				} else {
					endTime = styles.WarningStyle.Render("active")
					duration = styles.MutedStyle.Render("-")
				}

				table.Row(
					fmt.Sprintf("%d", entry.ID),
					entry.ProjectName,
					weekday,
					date,
					startTime,
					endTime,
					duration,
				)
			}

			fmt.Println(styles.RenderTable(table))
			return nil
		},
	}

	cmd.Flags().IntVarP(&limit, "limit", "l", defaultEntryLimit, "Number of entries to display")
	cmd.Flags().StringVarP(&projectName, "project", "p", "", "Filter entries by project name")

	return cmd
}

func newEntryDeleteCmd() *cobra.Command {
	var entryID int64

	cmd := &cobra.Command{
		Use:   "delete",
		Short: "Delete a time entry",
		Long:  `Delete a time entry by its ID. Requires confirmation.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if entryID == 0 {
				return logicErr(cmd, "--id flag is required")
			}

			entry, err := store.GetEntryByID(entryID)
			if err != nil {
				return logicErr(cmd, err.Error())
			}

			warningMsg := fmt.Sprintf("Delete entry %d? (start: %s", entryID, entry.StartTime.Format(formatter.DateTimeFormat))
			if entry.EndTime != nil {
				warningMsg += fmt.Sprintf(", end: %s", entry.EndTime.Format(formatter.DateTimeFormat))
			} else {
				warningMsg += ", active"
			}
			warningMsg += ") [y/N]: "
			fmt.Print(styles.Warning(warningMsg))

			reader := bufio.NewReader(os.Stdin)
			response, err := reader.ReadString('\n')
			if err != nil {
				return logicErr(cmd, fmt.Sprintf("failed to read confirmation: %s", err))
			}

			response = strings.TrimSpace(strings.ToLower(response))
			if response != "y" && response != "yes" {
				fmt.Println(styles.Info("Deletion cancelled."))
				return nil
			}

			if err := store.DeleteEntry(entryID); err != nil {
				return logicErr(cmd, err.Error())
			}

			fmt.Println(styles.Success(fmt.Sprintf("Entry %d deleted successfully.", entryID)))
			return nil
		},
	}

	cmd.Flags().Int64Var(&entryID, "id", 0, "ID of the entry to delete")
	cmd.MarkFlagRequired("id")

	return cmd
}

func newEntryEditCmd() *cobra.Command {
	var entryID int64
	var startTimeStr string
	var endTimeStr string

	cmd := &cobra.Command{
		Use:   "edit",
		Short: "Edit a time entry",
		Long:  `Edit the start or end time of a time entry. At least one of --start or --end must be provided.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if entryID == 0 {
				return logicErr(cmd, "--id flag is required")
			}

			if startTimeStr == "" && endTimeStr == "" {
				return logicErr(cmd, "at least one of --start or --end must be provided")
			}

			var startTime *time.Time
			var endTime *time.Time

			if startTimeStr != "" {
				parsed, err := parseTimeString(startTimeStr)
				if err != nil {
					return logicErr(cmd, fmt.Sprintf("invalid start time: %s", err))
				}
				startTime = &parsed
			}

			if endTimeStr != "" {
				parsed, err := parseTimeString(endTimeStr)
				if err != nil {
					return logicErr(cmd, fmt.Sprintf("invalid end time: %s", err))
				}
				endTime = &parsed
			}

			if err := store.UpdateEntryTimes(entryID, startTime, endTime); err != nil {
				return logicErr(cmd, err.Error())
			}

			fmt.Println(styles.Success(fmt.Sprintf("Entry %d updated successfully.", entryID)))
			return nil
		},
	}

	cmd.Flags().Int64Var(&entryID, "id", 0, "ID of the entry to edit")
	cmd.Flags().StringVar(&startTimeStr, "start", "", "New start time (format: '2006-01-02 15:04' or '2006-01-02T15:04:05')")
	cmd.Flags().StringVar(&endTimeStr, "end", "", "New end time (format: '2006-01-02 15:04' or '2006-01-02T15:04:05')")
	cmd.MarkFlagRequired("id")

	return cmd
}

func parseTimeString(timeStr string) (time.Time, error) {
	layouts := []string{
		"2006-01-02 15:04",
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05",
	}

	for _, layout := range layouts {
		t, err := time.ParseInLocation(layout, timeStr, time.Local)
		if err == nil {
			return t, nil
		}
	}

	return time.Time{}, fmt.Errorf("unable to parse time '%s'. Use format '2006-01-02 15:04' or '2006-01-02T15:04:05'", timeStr)
}
