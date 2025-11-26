package cmd

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"
)

func newStopCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "stop [PROJECT_NAME]",
		Short: "Stop tracking time for a project",
		Long:  `Stops the currently active time entry for the given project.`,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			projectName := args[0]

			stoppedEntry, err := store.StopEntry(projectName)
			if err != nil {
				return err
			}

			// we must de-reference it with '*' to get the value.
			duration := stoppedEntry.EndTime.Sub(stoppedEntry.StartTime)

			cleanDuration := duration.Truncate(time.Minute)

			fmt.Printf("Stopped tracking for project: %s\n", projectName)
			if cleanDuration > 0 {
				fmt.Printf("Duration: %s\n", cleanDuration)
			}

			return nil
		},
	}
	return cmd
}
