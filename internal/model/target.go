package model

import (
	"math"
	"time"
)

// CalculateTarget computes the prorated target duration for a report period.
// Uses actual calendar days for monthly/yearly precision.
func CalculateTarget(goalDuration time.Duration, timeframe GoalTimeframe, periodStart, periodEnd time.Time) time.Duration {
	if goalDuration == 0 {
		return 0
	}

	periodDays := periodEnd.Sub(periodStart).Hours() / 24.0

	var dailyRate float64
	switch timeframe {
	case GoalDaily:
		dailyRate = float64(goalDuration)
	case GoalWeekly:
		dailyRate = float64(goalDuration) / 7.0
	case GoalMonthly:
		y, m, _ := periodStart.Date()
		daysInMonth := float64(DaysInMonthOf(y, m))
		dailyRate = float64(goalDuration) / daysInMonth
	case GoalYearly:
		y := periodStart.Year()
		daysInYear := float64(DaysInYearOf(y))
		dailyRate = float64(goalDuration) / daysInYear
	}

	return time.Duration(math.Round(dailyRate * periodDays))
}

// DaysInMonthOf returns the number of days in the given month.
func DaysInMonthOf(year int, month time.Month) int {
	first := time.Date(year, month, 1, 0, 0, 0, 0, time.UTC)
	next := time.Date(year, month+1, 1, 0, 0, 0, 0, time.UTC)
	return int(next.Sub(first).Hours() / 24)
}

// DaysInYearOf returns 365 or 366 for the given year.
func DaysInYearOf(year int) int {
	start := time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(year+1, 1, 1, 0, 0, 0, 0, time.UTC)
	return int(end.Sub(start).Hours() / 24)
}
