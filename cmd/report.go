package cmd

import (
	"fmt"
	"strings"
	"time"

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

// splitIntoPeriods splits a date range into weekly or monthly periods
func splitIntoPeriods(start, end time.Time, monthly bool) []struct{ start, end time.Time } {
	var periods []struct{ start, end time.Time }

	current := start
	for current.Before(end) || current.Equal(end) {
		var periodStart, periodEnd time.Time

		if monthly {
			periodStart, periodEnd = getMonthBounds(current)
		} else {
			periodStart, periodEnd = getWeekBounds(current)
		}

		if periodStart.Before(start) {
			periodStart = start
		}
		if periodEnd.After(end) {
			periodEnd = end
		}

		periods = append(periods, struct{ start, end time.Time }{periodStart, periodEnd})

		if monthly {
			// Move to first day of next month
			current = time.Date(current.Year(), current.Month(), 1, 0, 0, 0, 0, current.Location()).AddDate(0, 1, 0)
		} else {
			// Move to next Monday (beginning of next week)
			currentWeekStart, _ := getWeekBounds(current)
			current = currentWeekStart.AddDate(0, 0, 7)
		}
	}

	return periods
}

func renderPeriod(report *model.ProjectReport, period struct{ start, end time.Time }, weekly, monthly bool) string {
	var parts []string

	if monthly {
		parts = append(parts, styles.SubHeader(fmt.Sprintf("Month: %s", period.start.Format("January 2006"))))
	} else {
		parts = append(parts, styles.SubHeader(fmt.Sprintf("Week: %s to %s",
			period.start.Format("2006-01-02"),
			period.end.Format("2006-01-02"))))
	}

	table := styles.NewStyledTable()
	table.Headers("Metric", "Value")

	targetStr := styles.FormatDurationSimple(report.TargetDuration)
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

	if weekly && len(report.DayBreakdowns) > 0 {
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

	return strings.Join(parts, "\n")
}

func newReportCmd() *cobra.Command {
	var projectName string
	var startDate string
	var endDate string
	var monthly bool
	var weekly bool
	var columnCount int

	cmd := &cobra.Command{
		Use:   "report",
		Short: "Generate a report for a project",
		Long:  `Generate a report showing tracked time vs target for a specific project within a time range, grouped by week or month.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if projectName == "" {
				return logicErr(cmd, "project name is required")
			}
			if weekly && monthly {
				return logicErr(cmd, "cannot use both --weekly and --monthly flags")
			}
			if !weekly && !monthly {
				weekly = true
			}

			var start, end time.Time
			var err error

			now := time.Now()

			if startDate != "" {
				start, err = time.Parse("2006-01-02", startDate)
				if err != nil {
					return logicErr(cmd, fmt.Sprintf("invalid start date format (expected YYYY-MM-DD): %s", err))
				}
				start = time.Date(start.Year(), start.Month(), start.Day(), 0, 0, 0, 0, start.Location())
			} else {
				if monthly {
					start, _ = getMonthBounds(now)
				} else {
					start, _ = getWeekBounds(now)
				}
			}

			if endDate != "" {
				end, err = time.Parse("2006-01-02", endDate)
				if err != nil {
					return logicErr(cmd, fmt.Sprintf("invalid end date format (expected YYYY-MM-DD): %s", err))
				}
				end = time.Date(end.Year(), end.Month(), end.Day(), 23, 59, 59, 0, end.Location())
			} else {
				if monthly {
					_, end = getMonthBounds(now)
				} else {
					_, end = getWeekBounds(now)
				}
			}

			periods := splitIntoPeriods(start, end, monthly)

			fmt.Println(styles.Title(fmt.Sprintf("Report for project '%s'", projectName)))
			if monthly {
				fmt.Println(styles.Subtle("Grouping: Monthly"))
			} else {
				fmt.Println(styles.Subtle("Grouping: Weekly"))
			}
			fmt.Println()

			var renderedPeriods []string
			for _, period := range periods {
				queryEnd := period.end.Add(1 * time.Second)

				var report *model.ProjectReport
				var err error

				if weekly {
					report, err = store.GetProjectReportWithDayBreakdown(projectName, period.start, queryEnd)
				} else {
					report, err = store.GetProjectReport(projectName, period.start, queryEnd)
				}
				if err != nil {
					return logicErr(cmd, err.Error())
				}

				rendered := renderPeriod(report, period, weekly, monthly)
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
				var totalTracked time.Duration
				var totalTarget time.Duration

				fmt.Println()
				fmt.Println(styles.Separator(50))
				fmt.Println(styles.Title("SUMMARY"))

				for _, period := range periods {
					queryEnd := period.end.Add(1 * time.Second)
					report, err := store.GetProjectReport(projectName, period.start, queryEnd)
					if err != nil {
						return logicErr(cmd, err.Error())
					}
					totalTracked += report.TrackedDuration
					totalTarget += report.TargetDuration
				}

				summaryTable := styles.NewHighlightTable()
				summaryTable.Headers("Metric", "Value")

				targetStr := styles.FormatDurationSimple(totalTarget)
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
	cmd.Flags().BoolVarP(&weekly, "weekly", "w", false, "Group report by weeks (default)")
	cmd.Flags().BoolVarP(&monthly, "monthly", "m", false, "Group report by months")
	cmd.Flags().IntVarP(&columnCount, "columns", "c", 0, "Number of columns (0=auto)")

	return cmd
}
