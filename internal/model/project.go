package model

import (
	"fmt"
	"time"
)

// GoalTimeframe represents the time period for a project goal.
type GoalTimeframe string

const (
	GoalDaily   GoalTimeframe = "daily"
	GoalWeekly  GoalTimeframe = "weekly"
	GoalMonthly GoalTimeframe = "monthly"
	GoalYearly  GoalTimeframe = "yearly"
)

// ParseGoalTimeframe validates and returns a GoalTimeframe from a string.
func ParseGoalTimeframe(s string) (GoalTimeframe, error) {
	switch s {
	case "daily":
		return GoalDaily, nil
	case "weekly":
		return GoalWeekly, nil
	case "monthly":
		return GoalMonthly, nil
	case "yearly":
		return GoalYearly, nil
	default:
		return "", fmt.Errorf("invalid goal timeframe %q: must be daily, weekly, monthly, or yearly", s)
	}
}

// Label returns the human-readable display label.
func (g GoalTimeframe) Label() string {
	switch g {
	case GoalDaily:
		return "Daily"
	case GoalWeekly:
		return "Weekly"
	case GoalMonthly:
		return "Monthly"
	case GoalYearly:
		return "Yearly"
	default:
		return string(g)
	}
}

// ValidGoalTimeframes returns all valid timeframe values.
func ValidGoalTimeframes() []GoalTimeframe {
	return []GoalTimeframe{GoalDaily, GoalWeekly, GoalMonthly, GoalYearly}
}

// Project represents a time-tracking project with an optional goal.
type Project struct {
	ID            int64
	Name          string
	GoalDuration  time.Duration
	GoalTimeframe GoalTimeframe
}
