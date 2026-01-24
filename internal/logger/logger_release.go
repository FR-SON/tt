//go:build release

package logger

import (
	"io"

	"github.com/charmbracelet/log"
)

// Log is a no-op logger for release builds
var Log = log.NewWithOptions(io.Discard, log.Options{
	Level: log.FatalLevel,
})
