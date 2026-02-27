package cmd

import (
	"fmt"
	"time"

	"github.com/fr-son/tt/internal/formatter"
	"github.com/fr-son/tt/internal/styles"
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
				return logicErr(err.Error())
			}

			if len(activeEntries) == 0 {
				fmt.Println(styles.Info("No timers are currently running."))
				return nil
			}

			table := styles.NewHighlightTable()
			table.Headers("Project", "Start Time", "Duration")

			now := time.Now()

			for _, entry := range activeEntries {
				duration := now.Sub(entry.StartTime)
				startTimeStr := entry.StartTime.Format("15:04:05")

				table.Row(
					styles.Bold(entry.ProjectName),
					startTimeStr,
					styles.Timer(formatter.FormatDurationSimple(duration)),
				)
			}

			fmt.Println(styles.RenderTable(table))
			return nil
		},
	}
	return cmd
}
