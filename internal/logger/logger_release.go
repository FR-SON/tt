//go:build release

package logger

import (
	"io"

	"charm.land/log/v2"
)

// Log is a no-op logger for release builds
var Log = log.NewWithOptions(io.Discard, log.Options{
	Level: log.FatalLevel,
})
