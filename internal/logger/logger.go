//go:build !release

package logger

import (
	"os"

	"charm.land/log/v2"
)

var Log = log.NewWithOptions(os.Stderr, log.Options{
	ReportTimestamp: true,
	Level:           log.DebugLevel,
})
