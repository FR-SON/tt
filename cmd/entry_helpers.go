package cmd

import (
	"fmt"

	"github.com/fr-son/tt/internal/formatter"
	"github.com/fr-son/tt/internal/model"
)

func formatEntryForSelection(entry model.EntryWithProject) string {
	startDate := entry.StartTime.Format(formatter.DateOnlyFormat)
	startTime := entry.StartTime.Format(formatter.TimeOnlyFormat)
	endTime := formatter.FormatTimeShort(entry.EndTime)
	duration := formatter.FormatDuration(entry.StartTime, entry.EndTime)

	return fmt.Sprintf("%d | %s | %s %s - %s | %s",
		entry.ID, entry.ProjectName, startDate, startTime, endTime, duration)
}
