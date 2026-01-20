//go:build release

package logger

// Debug is a no-op when built with release tag
func Debug(v ...interface{}) {
	_ = v
}

// Debugf is a no-op when built with release tag
func Debugf(format string, v ...interface{}) {
	_ = format
	_ = v
}

// DebugEnabled returns false in release builds
func DebugEnabled() bool {
	return false
}
