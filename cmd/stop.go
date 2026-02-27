package cmd

import (
	"fmt"

	"github.com/fr-son/tt/internal/formatter"
	"github.com/fr-son/tt/internal/styles"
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
				return logicErr(err.Error())
			}

			duration := stoppedEntry.EndTime.Sub(stoppedEntry.StartTime)

			fmt.Println(styles.Success(fmt.Sprintf("Stopped tracking for project: %s", projectName)))
			fmt.Println(styles.Highlight("Duration", formatter.FormatDurationSimple(duration)))

			return nil
		},
	}
	return cmd
}
