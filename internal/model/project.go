package model

import (
	"fmt"
	"time"
)

type GoalTimeframe string

const (
	GoalDaily   GoalTimeframe = "daily"
	GoalWeekly  GoalTimeframe = "weekly"
	GoalMonthly GoalTimeframe = "monthly"
	GoalYearly  GoalTimeframe = "yearly"
)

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

func ValidGoalTimeframes() []GoalTimeframe {
	return []GoalTimeframe{GoalDaily, GoalWeekly, GoalMonthly, GoalYearly}
}

type Project struct {
	ID            int64
	Name          string
	GoalDuration  time.Duration
	GoalTimeframe GoalTimeframe
}
