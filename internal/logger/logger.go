//go:build !release

package logger

import (
	"os"

	"github.com/charmbracelet/log"
)

// Log is the global logger instance for debug output
var Log = log.NewWithOptions(os.Stderr, log.Options{
	ReportTimestamp: true,
	Level:           log.DebugLevel,
})
