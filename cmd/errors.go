package cmd

import (
	"errors"
	"fmt"
	"os"

	"github.com/fr-son/tt/internal/styles"
)

func logicErr(msg string) error {
	fmt.Fprintln(os.Stderr, styles.Error(msg))
	// if a logical error occurs, the syntax should be correct, so the usage message can be silenced
	rootCmd.SilenceUsage = true
	return errors.New(msg)
}
