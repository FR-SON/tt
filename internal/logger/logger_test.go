//go:build !release

package logger

import (
	"bytes"
	"testing"
)

func TestDebug(t *testing.T) {
	var buf bytes.Buffer
	output = &buf

	Debug("test message")

	got := buf.String()
	want := "test message\n"
	if got != want {
		t.Errorf("Debug() = %q, want %q", got, want)
	}
}

func TestDebugf(t *testing.T) {
	var buf bytes.Buffer
	output = &buf

	Debugf("formatted %s %d", "message", 42)

	got := buf.String()
	want := "formatted message 42\n"
	if got != want {
		t.Errorf("Debugf() = %q, want %q", got, want)
	}
}

func TestDebugEnabled(t *testing.T) {
	if !DebugEnabled() {
		t.Error("DebugEnabled() = false, want true (in non-release build)")
	}
}

func TestDebugMultipleArgs(t *testing.T) {
	var buf bytes.Buffer
	output = &buf

	Debug("multiple", "args", 123)

	got := buf.String()
	want := "multiple args 123\n"
	if got != want {
		t.Errorf("Debug() with multiple args = %q, want %q", got, want)
	}
}
