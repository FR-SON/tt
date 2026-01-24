//go:build !release

package logger

import (
	"testing"
)

func TestLoggerExists(t *testing.T) {
	if Log == nil {
		t.Fatal("Log should not be nil in dev builds")
	}
}

func TestLoggerDoesNotPanic(t *testing.T) {
	Log.Debug("test message")
	Log.Debugf("formatted %s %d", "message", 42)
	Log.Info("info message")
}
