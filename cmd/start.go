package cmd

import (
	"fmt"

	"github.com/fr-son/tt/internal/styles"
	"github.com/spf13/cobra"
)

func newStartCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "start [PROJECT_NAME]",
		Short: "Start tracking time for a project",
		Long:  `Creates a new time entry for the given project and sets the start time as now.`,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			projectName := args[0]

			err := store.StartEntry(projectName)
			if err != nil {
				return logicErr(cmd, err.Error())
			}

			fmt.Println(styles.Success(fmt.Sprintf("Tracking started for project: %s", projectName)))
			return nil
		},
	}
	return cmd
}
