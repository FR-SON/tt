package cmd

import (
	"fmt"
	"strings"
	"time"

	"github.com/fr-son/tt/internal/formatter"
	"github.com/fr-son/tt/internal/model"
	"github.com/fr-son/tt/internal/styles"
	"github.com/spf13/cobra"
)

// getWeekBounds returns the Monday and Sunday (inclusive) of the week containing the given date
func getWeekBounds(t time.Time) (start, end time.Time) {
	offset := int(t.Weekday()) - 1
	if offset < 0 {
		offset = 6
	}
	start = time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location()).AddDate(0, 0, -offset)
	// End is Sunday at 23:59:59
	end = start.AddDate(0, 0, 6).Add(23*time.Hour + 59*time.Minute + 59*time.Second)
	return start, end
}

// getMonthBounds returns the first and last day of the month containing the given date
func getMonthBounds(t time.Time) (start, end time.Time) {
	start = time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, t.Location())
	// Last day of month is first day of next month minus 1 second
	end = start.AddDate(0, 1, 0).Add(-1 * time.Second)
	return start, end
}

// getDayBounds returns the start (00:00:00) and end (23:59:59) of the given date
func getDayBounds(t time.Time) (start, end time.Time) {
	start = time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
	end = time.Date(t.Year(), t.Month(), t.Day(), 23, 59, 59, 0, t.Location())
	return
}

// getYearBounds returns Jan 1 and Dec 31 of the year containing the given date
func getYearBounds(t time.Time) (start, end time.Time) {
	start = time.Date(t.Year(), 1, 1, 0, 0, 0, 0, t.Location())
	end = time.Date(t.Year(), 12, 31, 23, 59, 59, 0, t.Location())
	return
}

// splitIntoPeriods splits a date range into periods based on the breakdown timeframe
func splitIntoPeriods(start, end time.Time, breakdown model.GoalTimeframe) []struct{ start, end time.Time } {
	var periods []struct{ start, end time.Time }

	current := start
	for current.Before(end) || current.Equal(end) {
		var periodStart, periodEnd time.Time

		switch breakdown {
		case model.GoalDaily:
			periodStart, periodEnd = getDayBounds(current)
		case model.GoalWeekly:
			periodStart, periodEnd = getWeekBounds(current)
		case model.GoalMonthly:
			periodStart, periodEnd = getMonthBounds(current)
		case model.GoalYearly:
			periodStart, periodEnd = getYearBounds(current)
		}

		if periodStart.Before(start) {
			periodStart = start
		}
		if periodEnd.After(end) {
			periodEnd = end
		}

		periods = append(periods, struct{ start, end time.Time }{periodStart, periodEnd})

		switch breakdown {
		case model.GoalDaily:
			current = time.Date(current.Year(), current.Month(), current.Day(), 0, 0, 0, 0, current.Location()).AddDate(0, 0, 1)
		case model.GoalWeekly:
			currentWeekStart, _ := getWeekBounds(current)
			current = currentWeekStart.AddDate(0, 0, 7)
		case model.GoalMonthly:
			current = time.Date(current.Year(), current.Month(), 1, 0, 0, 0, 0, current.Location()).AddDate(0, 1, 0)
		case model.GoalYearly:
			current = time.Date(current.Year()+1, 1, 1, 0, 0, 0, 0, current.Location())
		}
	}

	return periods
}

func renderPeriod(report *model.ProjectReport, period struct{ start, end time.Time }, breakdown model.GoalTimeframe) string {
	var parts []string

	switch breakdown {
	case model.GoalDaily:
		parts = append(parts, styles.SubHeader(fmt.Sprintf("Day: %s", period.start.Format("Monday, 2006-01-02"))))
	case model.GoalWeekly:
		parts = append(parts, styles.SubHeader(fmt.Sprintf("Week: %s to %s",
			period.start.Format("2006-01-02"),
			period.end.Format("2006-01-02"))))
	case model.GoalMonthly:
		parts = append(parts, styles.SubHeader(fmt.Sprintf("Month: %s", period.start.Format("January 2006"))))
	case model.GoalYearly:
		parts = append(parts, styles.SubHeader(fmt.Sprintf("Year: %d", period.start.Year())))
	}

	table := styles.NewStyledTable()
	table.Headers("Metric", "Value")

	targetStr := formatter.FormatDurationSimple(report.TargetDuration)
	if report.TargetDuration == 0 {
		targetStr = styles.MutedStyle.Render("N/A")
	}

	table.Row("Target Duration", targetStr)
	table.Row("Tracked Duration", styles.FormatDuration(report.TrackedDuration))

	if report.TargetDuration > 0 {
		percentage := (float64(report.TrackedDuration) / float64(report.TargetDuration)) * 100
		table.Row("Progress", styles.FormatPercentage(percentage))
	}

	parts = append(parts, styles.RenderTable(table))

	// Day breakdown for weekly
	if breakdown == model.GoalWeekly && len(report.DayBreakdowns) > 0 {
		parts = append(parts, "")
		parts = append(parts, styles.SubHeader("Day Breakdown"))

		dayTable := styles.NewStyledTable()
		dayTable.Headers("Day", "Duration")

		for _, dayBreakdown := range report.DayBreakdowns {
			dayName := dayBreakdown.Weekday.String()
			durationStr := styles.FormatDuration(dayBreakdown.Duration)
			dayTable.Row(dayName, durationStr)
		}

		parts = append(parts, styles.RenderTable(dayTable))
	}

	// Date breakdown for monthly
	if breakdown == model.GoalMonthly && len(report.DateBreakdowns) > 0 {
		parts = append(parts, "")
		parts = append(parts, styles.SubHeader("Day Breakdown"))

		dateTable := styles.NewStyledTable()
		dateTable.Headers("Date", "Duration")

		for _, db := range report.DateBreakdowns {
			dateLabel := db.Date.Format("Mon, 2006-01-02")
			durationStr := styles.FormatDuration(db.Duration)
			dateTable.Row(dateLabel, durationStr)
		}

		parts = append(parts, styles.RenderTable(dateTable))
	}

	// Month breakdown for yearly
	if breakdown == model.GoalYearly && len(report.MonthBreakdowns) > 0 {
		parts = append(parts, "")
		parts = append(parts, styles.SubHeader("Month Breakdown"))

		monthTable := styles.NewStyledTable()
		monthTable.Headers("Month", "Duration")

		for _, mb := range report.MonthBreakdowns {
			monthTable.Row(mb.Month.String(), styles.FormatDuration(mb.Duration))
		}

		parts = append(parts, styles.RenderTable(monthTable))
	}

	return strings.Join(parts, "\n")
}

func newReportCmd() *cobra.Command {
	var projectName string
	var startDate string
	var endDate string
	var breakdownFlag string
	var columnCount int

	cmd := &cobra.Command{
		Use:   "report",
		Short: "Generate a report for a project",
		Long:  `Generate a report showing tracked time vs target for a specific project within a time range, grouped by day, week, month, or year.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if projectName == "" {
				return logicErr("project name is required")
			}

			// Determine breakdown
			var breakdown model.GoalTimeframe
			if breakdownFlag != "" {
				var err error
				breakdown, err = model.ParseGoalTimeframe(breakdownFlag)
				if err != nil {
					return logicErr(err.Error())
				}
			} else {
				// Infer from project's goal timeframe
				project, err := store.GetProjectByName(projectName)
				if err != nil {
					return logicErr(err.Error())
				}
				if project.GoalDuration > 0 {
					breakdown = project.GoalTimeframe
				} else {
					breakdown = model.GoalWeekly
				}
			}

			var start, end time.Time
			var err error

			now := time.Now()

			if startDate != "" {
				start, err = time.Parse("2006-01-02", startDate)
				if err != nil {
					return logicErr(fmt.Sprintf("invalid start date format (expected YYYY-MM-DD): %s", err))
				}
				start = time.Date(start.Year(), start.Month(), start.Day(), 0, 0, 0, 0, start.Location())
			} else {
				switch breakdown {
				case model.GoalDaily:
					start, _ = getDayBounds(now)
				case model.GoalWeekly:
					start, _ = getWeekBounds(now)
				case model.GoalMonthly:
					start, _ = getMonthBounds(now)
				case model.GoalYearly:
					start, _ = getYearBounds(now)
				}
			}

			if endDate != "" {
				end, err = time.Parse("2006-01-02", endDate)
				if err != nil {
					return logicErr(fmt.Sprintf("invalid end date format (expected YYYY-MM-DD): %s", err))
				}
				end = time.Date(end.Year(), end.Month(), end.Day(), 23, 59, 59, 0, end.Location())
			} else {
				switch breakdown {
				case model.GoalDaily:
					_, end = getDayBounds(now)
				case model.GoalWeekly:
					_, end = getWeekBounds(now)
				case model.GoalMonthly:
					_, end = getMonthBounds(now)
				case model.GoalYearly:
					_, end = getYearBounds(now)
				}
			}

			periods := splitIntoPeriods(start, end, breakdown)

			fmt.Println(styles.Title(fmt.Sprintf("Report for project '%s'", projectName)))
			fmt.Println(styles.Subtle(fmt.Sprintf("Grouping: %s", breakdown.Label())))
			fmt.Println()

			var totalTracked time.Duration
			var totalTarget time.Duration

			var renderedPeriods []string
			for _, period := range periods {
				queryEnd := period.end.Add(1 * time.Second)

				var report *model.ProjectReport

				switch breakdown {
				case model.GoalDaily:
					report, err = store.GetProjectReport(projectName, period.start, queryEnd)
				case model.GoalWeekly:
					report, err = store.GetProjectReportWithDayBreakdown(projectName, period.start, queryEnd)
				case model.GoalMonthly:
					report, err = store.GetProjectReportWithDateBreakdown(projectName, period.start, queryEnd)
				case model.GoalYearly:
					report, err = store.GetProjectReportWithMonthBreakdown(projectName, period.start, queryEnd)
				}
				if err != nil {
					return logicErr(err.Error())
				}

				totalTracked += report.TrackedDuration
				totalTarget += report.TargetDuration

				rendered := renderPeriod(report, period, breakdown)
				renderedPeriods = append(renderedPeriods, rendered)
			}

			// Determine column layout
			termWidth := styles.GetTerminalWidth()
			contentWidth := styles.MinColumnWidth
			if len(renderedPeriods) > 0 {
				contentWidth = styles.MeasureContent(renderedPeriods[0])
			}

			columns := styles.CalculateColumnCount(termWidth, contentWidth, columnCount)

			columnsOutput := styles.RenderColumnsInRows(renderedPeriods, columns)
			fmt.Println(columnsOutput)

			if len(periods) > 1 {
				fmt.Println()
				fmt.Println(styles.Separator(50))
				fmt.Println(styles.Title("SUMMARY"))

				summaryTable := styles.NewHighlightTable()
				summaryTable.Headers("Metric", "Value")

				targetStr := formatter.FormatDurationSimple(totalTarget)
				if totalTarget == 0 {
					targetStr = styles.MutedStyle.Render("N/A")
				}

				summaryTable.Row("Total Target", targetStr)
				summaryTable.Row("Total Tracked", styles.FormatDuration(totalTracked))

				if totalTarget > 0 {
					percentage := (float64(totalTracked) / float64(totalTarget)) * 100
					summaryTable.Row("Overall Progress", styles.FormatPercentage(percentage))
				}

				fmt.Println(styles.RenderTable(summaryTable))
			}

			return nil
		},
	}

	cmd.Flags().StringVarP(&projectName, "project", "p", "", "Project name (required)")
	cmd.Flags().StringVar(&startDate, "start", "", "Start date (YYYY-MM-DD)")
	cmd.Flags().StringVar(&endDate, "end", "", "End date (YYYY-MM-DD)")
	cmd.Flags().StringVarP(&breakdownFlag, "breakdown", "b", "", "Report breakdown: daily, weekly, monthly, yearly (default: matches project goal)")
	cmd.Flags().IntVarP(&columnCount, "columns", "c", 0, "Number of columns (0=auto)")

	return cmd
}
