//go:build release

package logger

import (
	"testing"
)

func TestLoggerExistsRelease(t *testing.T) {
	if Log == nil {
		t.Fatal("Log should not be nil in release builds")
	}
}

func TestLoggerNoOpRelease(t *testing.T) {
	Log.Debug("this should not print")
	Log.Debugf("this %s also not print", "should")
	Log.Info("info should not print")
}
