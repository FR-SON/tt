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

func TestKeyValue(t *testing.T) {
	result := KeyValue("Status", "Active")
	if result == "" {
		t.Error("KeyValue returned empty string")
	}
	if !strings.Contains(result, "Status") {
		t.Error("KeyValue should contain the key")
	}
	if !strings.Contains(result, "Active") {
		t.Error("KeyValue should contain the value")
	}
	if !strings.Contains(result, IconArrow) {
		t.Error("KeyValue should contain arrow icon")
	}
}

func TestBox(t *testing.T) {
	result := Box("Title", "Content goes here")
	if result == "" {
		t.Error("Box returned empty string")
	}
	if !strings.Contains(result, "Title") {
		t.Error("Box should contain the title")
	}
	if !strings.Contains(result, "Content goes here") {
		t.Error("Box should contain the content")
	}
}

func TestSuccessBox(t *testing.T) {
	result := SuccessBox("Success", "Operation completed successfully")
	if result == "" {
		t.Error("SuccessBox returned empty string")
	}
	if !strings.Contains(result, "Success") {
		t.Error("SuccessBox should contain the title")
	}
	if !strings.Contains(result, "Operation completed successfully") {
		t.Error("SuccessBox should contain the content")
	}
	if !strings.Contains(result, IconSuccess) {
		t.Error("SuccessBox should contain success icon")
	}
}

func TestErrorBox(t *testing.T) {
	result := ErrorBox("Error", "Operation failed")
	if result == "" {
		t.Error("ErrorBox returned empty string")
	}
	if !strings.Contains(result, "Error") {
		t.Error("ErrorBox should contain the title")
	}
	if !strings.Contains(result, "Operation failed") {
		t.Error("ErrorBox should contain the content")
	}
	if !strings.Contains(result, IconError) {
		t.Error("ErrorBox should contain error icon")
	}
}

func TestWarningBox(t *testing.T) {
	result := WarningBox("Warning", "Proceed with caution")
	if result == "" {
		t.Error("WarningBox returned empty string")
	}
	if !strings.Contains(result, "Warning") {
		t.Error("WarningBox should contain the title")
	}
	if !strings.Contains(result, "Proceed with caution") {
		t.Error("WarningBox should contain the content")
	}
	if !strings.Contains(result, IconWarning) {
		t.Error("WarningBox should contain warning icon")
	}
}

func TestInfoBox(t *testing.T) {
	result := InfoBox("Info", "Additional information")
	if result == "" {
		t.Error("InfoBox returned empty string")
	}
	if !strings.Contains(result, "Info") {
		t.Error("InfoBox should contain the title")
	}
	if !strings.Contains(result, "Additional information") {
		t.Error("InfoBox should contain the content")
	}
	if !strings.Contains(result, IconInfo) {
		t.Error("InfoBox should contain info icon")
	}
}

func TestBullet(t *testing.T) {
	result := Bullet("First item")
	if result == "" {
		t.Error("Bullet returned empty string")
	}
	if !strings.Contains(result, "First item") {
		t.Error("Bullet should contain the text")
	}
	if !strings.Contains(result, IconBullet) {
		t.Error("Bullet should contain bullet icon")
	}
}

func TestList(t *testing.T) {
	items := []string{"Item 1", "Item 2", "Item 3"}
	result := List(items)
	if result == "" {
		t.Error("List returned empty string")
	}
	for _, item := range items {
		if !strings.Contains(result, item) {
			t.Errorf("List should contain %q", item)
		}
	}
	if strings.Count(result, IconBullet) != len(items) {
		t.Errorf("List should contain %d bullets, got %d", len(items), strings.Count(result, IconBullet))
	}
}

func TestListEmpty(t *testing.T) {
	result := List([]string{})
	if result != "" {
		t.Error("List with empty items should return empty string")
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
			// All functions should preserve the original text content
			if !strings.Contains(result, testMsg) {
				t.Errorf("%s should contain original message %q", msg.name, testMsg)
			}
		})
	}
}
