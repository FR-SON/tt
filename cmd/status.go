package cmd

import (
	"fmt"
	"os"
	"time"

	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/tw"
	"github.com/spf13/cobra"
)

func newStatusCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "status",
		Short: "Show status of all active timers",
		Long:  `Lists all projects that are currently being tracked.`,
		Args:  cobra.ExactArgs(0),
		RunE: func(cmd *cobra.Command, args []string) error {
			activeEntries, err := store.GetActiveEntries()
			if err != nil {
				return err
			}

			if len(activeEntries) == 0 {
				fmt.Println("No timers are currently running.")
				return nil
			}

			table := tablewriter.NewWriter(os.Stdout)
			table.Header("Project", "Start Time", "Duration")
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

			// Get the current time once
			now := time.Now()

			// 4. Loop over the entries and add them to the table
			for _, entry := range activeEntries {
				// Calculate running duration
				duration := now.Sub(entry.StartTime).Truncate(time.Minute)

				startTimeStr := entry.StartTime.Format("15:04:05")

				row := []string{
					entry.ProjectName,
					startTimeStr,
					duration.String(),
				}
				if err := table.Append(row); err != nil {
					return err
				}
			}

			// 5. Render the table
			if err := table.Render(); err != nil {
				return err
			}
			return nil
		},
	}
	return cmd
}
