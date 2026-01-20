package cmd

import (
	"fmt"
	"os"
	"time"

	"github.com/fr-son/timetrack-cli/internal/model"
	"github.com/olekukonko/tablewriter"
	"github.com/spf13/cobra"
)

func formatDuration(d time.Duration) string {
	d = d.Round(time.Minute)
	h := d / time.Hour
	d -= h * time.Hour
	m := d / time.Minute
	return fmt.Sprintf("%dh%dm", h, m)
}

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
			_, currentWeekEnd := getWeekBounds(current)
			// Add 1 day to get to the next Monday
			current = currentWeekEnd.Add(24 * time.Hour).Truncate(24 * time.Hour)
		}
	}

	return periods
}

func newReportCmd() *cobra.Command {
	var projectName string
	var startDate string
	var endDate string
	var monthly bool
	var weekly bool

	cmd := &cobra.Command{
		Use:   "report",
		Short: "Generate a report for a project",
		Long:  `Generate a report showing tracked time vs target for a specific project within a time range, grouped by week or month.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if projectName == "" {
				return fmt.Errorf("project name is required")
			}
			if weekly && monthly {
				return fmt.Errorf("cannot use both --weekly and --monthly flags")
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
					return fmt.Errorf("invalid start date format (expected YYYY-MM-DD): %w", err)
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
					return fmt.Errorf("invalid end date format (expected YYYY-MM-DD): %w", err)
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

			fmt.Printf("Report for project '%s'\n", projectName)
			if monthly {
				fmt.Printf("Grouping: Monthly\n\n")
			} else {
				fmt.Printf("Grouping: Weekly\n\n")
			}

			for i, period := range periods {
				queryEnd := period.end.Add(1 * time.Second)

				var report *model.ProjectReport
				var err error

				if weekly {
					report, err = store.GetProjectReportWithDayBreakdown(projectName, period.start, queryEnd)
				} else {
					report, err = store.GetProjectReport(projectName, period.start, queryEnd)
				}
				if err != nil {
					return err
				}

				if monthly {
					fmt.Printf("Month: %s\n", period.start.Format("January 2006"))
				} else {
					fmt.Printf("Week: %s to %s\n",
						period.start.Format("2006-01-02"),
						period.end.Format("2006-01-02"))
				}

				table := tablewriter.NewWriter(os.Stdout)
				table.Header("Metric", "Value")

				targetStr := formatDuration(report.TargetDuration)
				if report.TargetDuration == 0 {
					targetStr = "N/A"
				}

				if err := table.Append([]string{"Target Duration", targetStr}); err != nil {
					return err
				}
				if err := table.Append([]string{"Tracked Duration", formatDuration(report.TrackedDuration)}); err != nil {
					return err
				}

				if report.TargetDuration > 0 {
					percentage := (float64(report.TrackedDuration) / float64(report.TargetDuration)) * 100
					if err := table.Append([]string{"Progress", fmt.Sprintf("%.1f%%", percentage)}); err != nil {
						return err
					}
				}

				table.Render()

				if weekly && len(report.DayBreakdowns) > 0 {
					fmt.Println()
					fmt.Println("Day Breakdown:")

					dayTable := tablewriter.NewWriter(os.Stdout)
					dayTable.Header("Day", "Duration")

					for _, dayBreakdown := range report.DayBreakdowns {
						dayName := dayBreakdown.Weekday.String()
						durationStr := formatDuration(dayBreakdown.Duration)
						if err := dayTable.Append([]string{dayName, durationStr}); err != nil {
							return err
						}
					}

					dayTable.Render()
				}

				if i < len(periods)-1 {
					fmt.Println()
				}
			}

			if len(periods) > 1 {
				var totalTracked time.Duration
				var totalTarget time.Duration

				fmt.Println("\n" + string(make([]byte, 40)) + "\n")
				fmt.Println("SUMMARY")
				fmt.Println()

				for _, period := range periods {
					queryEnd := period.end.Add(1 * time.Second)
					report, err := store.GetProjectReport(projectName, period.start, queryEnd)
					if err != nil {
						return err
					}
					totalTracked += report.TrackedDuration
					totalTarget += report.TargetDuration
				}

				summaryTable := tablewriter.NewWriter(os.Stdout)
				summaryTable.Header("Metric", "Value")

				targetStr := formatDuration(totalTarget)
				if totalTarget == 0 {
					targetStr = "N/A"
				}

				if err := summaryTable.Append([]string{"Total Target", targetStr}); err != nil {
					return err
				}
				if err := summaryTable.Append([]string{"Total Tracked", formatDuration(totalTracked)}); err != nil {
					return err
				}

				if totalTarget > 0 {
					percentage := (float64(totalTracked) / float64(totalTarget)) * 100
					if err := summaryTable.Append([]string{"Overall Progress", fmt.Sprintf("%.1f%%", percentage)}); err != nil {
						return err
					}
				}

				summaryTable.Render()
			}

			return nil
		},
	}

	cmd.Flags().StringVarP(&projectName, "project", "p", "", "Project name (required)")
	cmd.Flags().StringVar(&startDate, "start", "", "Start date (YYYY-MM-DD)")
	cmd.Flags().StringVar(&endDate, "end", "", "End date (YYYY-MM-DD)")
	cmd.Flags().BoolVarP(&weekly, "weekly", "w", false, "Group report by weeks (default)")
	cmd.Flags().BoolVarP(&monthly, "monthly", "m", false, "Group report by months")

	return cmd
}
