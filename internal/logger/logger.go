//go:build !release

package logger

import (
	"fmt"
	"io"
	"os"
)

var output io.Writer = os.Stderr

// Debug prints a debug message to stderr when not built with release tag
func Debug(v ...interface{}) {
	fmt.Fprintln(output, v...)
}

// Debugf prints a formatted debug message to stderr when not built with release tag
func Debugf(format string, v ...interface{}) {
	fmt.Fprintf(output, format+"\n", v...)
}

// DebugEnabled returns true if debug logging is enabled
func DebugEnabled() bool {
	return true
}
