//go:build !release

package logger

import (
	"os"

	"charm.land/log/v2"
)

// Log is the global logger instance for debug output
var Log = log.NewWithOptions(os.Stderr, log.Options{
	ReportTimestamp: true,
	Level:           log.DebugLevel,
})
