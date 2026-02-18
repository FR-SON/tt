package cmd

import (
	"fmt"
	"os"

	"github.com/fr-son/tt/internal/styles"
	"github.com/spf13/cobra"
)

func logicErr(cmd *cobra.Command, msg string) error {
	fmt.Fprintln(os.Stderr, styles.Error(msg))
	cmd.SilenceUsage = true
	return fmt.Errorf("%s", msg)
}
