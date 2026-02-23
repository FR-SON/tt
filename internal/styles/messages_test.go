package styles

import (
	"strings"
	"testing"
)

func TestSuccess(t *testing.T) {
	result := Success("Operation completed")
	if result == "" {
		t.Error("Success returned empty string")
	}
	if !strings.Contains(result, "Operation completed") {
		t.Error("Success should contain the message text")
	}
	if !strings.Contains(result, IconSuccess) {
		t.Error("Success should contain success icon")
	}
}

func TestError(t *testing.T) {
	result := Error("Operation failed")
	if result == "" {
		t.Error("Error returned empty string")
	}
	if !strings.Contains(result, "Operation failed") {
		t.Error("Error should contain the message text")
	}
	if !strings.Contains(result, IconError) {
		t.Error("Error should contain error icon")
	}
}

func TestWarning(t *testing.T) {
	result := Warning("Caution required")
	if result == "" {
		t.Error("Warning returned empty string")
	}
	if !strings.Contains(result, "Caution required") {
		t.Error("Warning should contain the message text")
	}
	if !strings.Contains(result, IconWarning) {
		t.Error("Warning should contain warning icon")
	}
}

func TestInfo(t *testing.T) {
	result := Info("Information message")
	if result == "" {
		t.Error("Info returned empty string")
	}
	if !strings.Contains(result, "Information message") {
		t.Error("Info should contain the message text")
	}
	if !strings.Contains(result, IconInfo) {
		t.Error("Info should contain info icon")
	}
}

func TestHighlight(t *testing.T) {
	result := Highlight("Project", "agent_test")
	if result == "" {
		t.Error("Highlight returned empty string")
	}
	if !strings.Contains(result, "Project") {
		t.Error("Highlight should contain the key")
	}
	if !strings.Contains(result, "agent_test") {
		t.Error("Highlight should contain the value")
	}
}

func TestSeparator(t *testing.T) {
	tests := []struct {
		name  string
		width int
	}{
		{"Default width", 0},
		{"Custom width", 30},
		{"Large width", 100},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Separator(tt.width)
			if result == "" {
				t.Error("Separator returned empty string")
			}
		})
	}
}

func TestTitle(t *testing.T) {
	result := Title("Main Title")
	if result == "" {
		t.Error("Title returned empty string")
	}
	if !strings.Contains(result, "Main Title") {
		t.Error("Title should contain the text")
	}
}

func TestHeader(t *testing.T) {
	result := Header("Section Header")
	if result == "" {
		t.Error("Header returned empty string")
	}
	if !strings.Contains(result, "Section Header") {
		t.Error("Header should contain the text")
	}
}

func TestMuted(t *testing.T) {
	result := Muted("Secondary text")
	if result == "" {
		t.Error("Muted returned empty string")
	}
	if !strings.Contains(result, "Secondary text") {
		t.Error("Muted should contain the text")
	}
}

func TestBold(t *testing.T) {
	result := Bold("Important text")
	if result == "" {
		t.Error("Bold returned empty string")
	}
	if !strings.Contains(result, "Important text") {
		t.Error("Bold should contain the text")
	}
}

func TestTimer(t *testing.T) {
	result := Timer("2h 30m")
	if result == "" {
		t.Error("Timer returned empty string")
	}
	if !strings.Contains(result, "2h 30m") {
		t.Error("Timer should contain the text")
	}
	if !strings.Contains(result, IconTimer) {
		t.Error("Timer should contain timer icon")
	}
}

func TestIcons(t *testing.T) {
	icons := []struct {
		name string
		icon string
	}{
		{"IconSuccess", IconSuccess},
		{"IconError", IconError},
		{"IconWarning", IconWarning},
		{"IconInfo", IconInfo},
		{"IconArrow", IconArrow},
		{"IconBullet", IconBullet},
		{"IconTimer", IconTimer},
		{"IconCheck", IconCheck},
	}

	for _, ic := range icons {
		t.Run(ic.name, func(t *testing.T) {
			if ic.icon == "" {
				t.Errorf("%s is empty", ic.name)
			}
		})
	}
}

func TestMessageFormatting(t *testing.T) {
	messages := []struct {
		name string
		fn   func(string) string
	}{
		{"Success", Success},
		{"Error", Error},
		{"Warning", Warning},
		{"Info", Info},
		{"Title", Title},
		{"Header", Header},
		{"Muted", Muted},
		{"Bold", Bold},
		{"Timer", Timer},
	}

	testMsg := "Test message"
	for _, msg := range messages {
		t.Run(msg.name, func(t *testing.T) {
			result := msg.fn(testMsg)
			if result == "" {
				t.Errorf("%s returned empty string", msg.name)
			}
			if !strings.Contains(result, testMsg) {
				t.Errorf("%s should contain original message %q", msg.name, testMsg)
			}
		})
	}
}
