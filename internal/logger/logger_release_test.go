//go:build release

package logger

import (
	"testing"
)

func TestDebugEnabledRelease(t *testing.T) {
	if DebugEnabled() {
		t.Error("DebugEnabled() = true, want false (in release build)")
	}
}

func TestDebugNoOpRelease(t *testing.T) {
	// These should not panic or cause issues in release builds
	Debug("this should not print")
	Debugf("this %s also not print", "should")
}
