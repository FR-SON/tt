//go:build release

package logger

import (
	"io"

	"charm.land/log/v2"
)

var Log = log.NewWithOptions(io.Discard, log.Options{
	Level: log.FatalLevel,
})
