package model

import "testing"

func TestParseGoalTimeframe(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    GoalTimeframe
		wantErr bool
	}{
		{"daily", "daily", GoalDaily, false},
		{"weekly", "weekly", GoalWeekly, false},
		{"monthly", "monthly", GoalMonthly, false},
		{"yearly", "yearly", GoalYearly, false},
		{"invalid", "biweekly", "", true},
		{"empty", "", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseGoalTimeframe(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseGoalTimeframe(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("ParseGoalTimeframe(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestGoalTimeframeLabel(t *testing.T) {
	tests := []struct {
		timeframe GoalTimeframe
		want      string
	}{
		{GoalDaily, "Daily"},
		{GoalWeekly, "Weekly"},
		{GoalMonthly, "Monthly"},
		{GoalYearly, "Yearly"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			if got := tt.timeframe.Label(); got != tt.want {
				t.Errorf("GoalTimeframe.Label() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestValidGoalTimeframes(t *testing.T) {
	got := ValidGoalTimeframes()
	if len(got) != 4 {
		t.Errorf("ValidGoalTimeframes() returned %d items, want 4", len(got))
	}
	expected := []GoalTimeframe{GoalDaily, GoalWeekly, GoalMonthly, GoalYearly}
	for i, g := range got {
		if g != expected[i] {
			t.Errorf("ValidGoalTimeframes()[%d] = %v, want %v", i, g, expected[i])
		}
	}
}
