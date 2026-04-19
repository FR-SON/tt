package database

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	_ "modernc.org/sqlite"

	"github.com/fr-son/tt/internal/model"
)

type Store struct {
	db *sql.DB
}

func NewStore(dataSourceName string) (*Store, error) {
	db, err := sql.Open("sqlite", dataSourceName)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	db.SetMaxOpenConns(1)

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	if _, err := db.Exec("PRAGMA foreign_keys = ON"); err != nil {
		return nil, fmt.Errorf("failed to enable foreign keys: %w", err)
	}

	var journalMode string
	if err := db.QueryRow("PRAGMA journal_mode = WAL").Scan(&journalMode); err != nil {
		return nil, fmt.Errorf("failed to set WAL journal mode: %w", err)
	}
	if journalMode != "wal" {
		return nil, fmt.Errorf("failed to set WAL journal mode: got %q", journalMode)
	}

	return &Store{db: db}, nil
}

func (s *Store) Close() error {
	if s.db != nil {
		return s.db.Close()
	}
	return nil
}

func (s *Store) Init() error {
	return s.migrate()
}

func (s *Store) CreateProject(p *model.Project) error {
	query := `INSERT INTO projects (name, goal_duration, goal_timeframe) VALUES (?, ?, ?)`

	_, err := s.db.Exec(query, p.Name, p.GoalDuration, string(p.GoalTimeframe))
	if err != nil {
		return fmt.Errorf("failed to create project '%s': %w", p.Name, err)
	}
	return nil
}

func (s *Store) getActiveEntryForProject(projectID int64) (*model.TimeEntry, error) {
	query := "SELECT id, project_id, start_time FROM time_entries WHERE project_id = ? AND end_time IS NULL"

	entry := &model.TimeEntry{}
	// We expect at most one row, so we use QueryRow.
	err := s.db.QueryRow(query, projectID).Scan(&entry.ID, &entry.ProjectID, &entry.StartTime)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to query active entry: %w", err)
	}

	return entry, nil
}

func (s *Store) getProjectByName(name string) (int64, error) {
	var id int64
	query := "SELECT id FROM projects WHERE name = ?"

	err := s.db.QueryRow(query, name).Scan(&id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, fmt.Errorf("project '%s' not found", name)
		}
		return 0, fmt.Errorf("failed to query project by name: %w", err)
	}
	return id, nil
}

func (s *Store) GetProjectByName(name string) (*model.Project, error) {
	query := "SELECT id, name, goal_duration, goal_timeframe FROM projects WHERE name = ?"
	var project model.Project
	var tf string
	err := s.db.QueryRow(query, name).Scan(&project.ID, &project.Name, &project.GoalDuration, &tf)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("project '%s' not found", name)
		}
		return nil, fmt.Errorf("failed to query project by name: %w", err)
	}
	project.GoalTimeframe, err = model.ParseGoalTimeframe(tf)
	if err != nil {
		return nil, fmt.Errorf("invalid goal_timeframe in database: %w", err)
	}
	return &project, nil
}

func (s *Store) StartEntry(projectName string) error {
	projectID, err := s.getProjectByName(projectName)
	if err != nil {
		return err
	}

	activeEntry, err := s.getActiveEntryForProject(projectID)
	if err != nil {
		return err
	}
	if activeEntry != nil {
		return fmt.Errorf("cannot start new tracking: a timer is already active for '%s'", projectName)
	}

	startTime := time.Now()
	query := "INSERT INTO time_entries (project_id, start_time) VALUES (?, ?)"

	_, err = s.db.Exec(query, projectID, startTime)
	if err != nil {
		return fmt.Errorf("failed to start tracking: %w", err)
	}

	return nil
}

func (s *Store) StopEntry(projectName string) (*model.TimeEntry, error) {
	projectID, err := s.getProjectByName(projectName)
	if err != nil {
		return nil, err
	}

	activeEntry, err := s.getActiveEntryForProject(projectID)
	if err != nil {
		return nil, err
	}
	if activeEntry == nil {
		return nil, fmt.Errorf("no active timer found for project '%s'", projectName)
	}

	stopTime := time.Now()
	query := "UPDATE time_entries SET end_time = ? WHERE id = ?"

	_, err = s.db.Exec(query, stopTime, activeEntry.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to stop tracking: %w", err)
	}

	activeEntry.EndTime = &stopTime
	return activeEntry, nil
}

func (s *Store) GetActiveEntries() ([]model.ActiveEntry, error) {
	query := `
		SELECT
			e.id,
			p.name,
			e.start_time
		FROM
			time_entries e
		JOIN
			projects p ON e.project_id = p.id
		WHERE
			e.end_time IS NULL
		ORDER BY
			e.start_time;
	`

	rows, err := s.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query active entries: %w", err)
	}
	defer rows.Close()

	var entries []model.ActiveEntry

	for rows.Next() {
		var entry model.ActiveEntry
		if err := rows.Scan(&entry.ID, &entry.ProjectName, &entry.StartTime); err != nil {
			return nil, fmt.Errorf("failed to scan active entry: %w", err)
		}
		entries = append(entries, entry)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating active entries: %w", err)
	}

	return entries, nil
}

func (s *Store) GetAllProjects() ([]model.Project, error) {
	query := `
		SELECT id, name, goal_duration, goal_timeframe
		FROM projects
		ORDER BY name;
	`

	rows, err := s.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query projects: %w", err)
	}
	defer rows.Close()

	var projects []model.Project

	for rows.Next() {
		var project model.Project
		var tf string
		if err := rows.Scan(&project.ID, &project.Name, &project.GoalDuration, &tf); err != nil {
			return nil, fmt.Errorf("failed to scan project: %w", err)
		}
		parsedTF, parseErr := model.ParseGoalTimeframe(tf)
		if parseErr != nil {
			return nil, fmt.Errorf("invalid goal_timeframe in database: %w", parseErr)
		}
		project.GoalTimeframe = parsedTF
		projects = append(projects, project)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating projects: %w", err)
	}

	return projects, nil
}

func (s *Store) CountEntriesForProject(name string) (int, error) {
	projectID, err := s.getProjectByName(name)
	if err != nil {
		return 0, err
	}

	var count int
	query := "SELECT COUNT(*) FROM time_entries WHERE project_id = ?"
	err = s.db.QueryRow(query, projectID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count entries for project '%s': %w", name, err)
	}
	return count, nil
}

func (s *Store) DeleteProject(name string) error {
	_, err := s.getProjectByName(name)
	if err != nil {
		return err
	}

	query := "DELETE FROM projects WHERE name = ?"
	_, err = s.db.Exec(query, name)
	if err != nil {
		return fmt.Errorf("failed to delete project '%s': %w", name, err)
	}
	return nil
}

func (s *Store) UpdateProject(oldName string, newName *string, goalDuration *time.Duration, goalTimeframe *model.GoalTimeframe) error {
	_, err := s.getProjectByName(oldName)
	if err != nil {
		return err
	}

	updates := []string{}
	args := []any{}

	if newName != nil {
		updates = append(updates, "name = ?")
		args = append(args, *newName)
	}

	if goalDuration != nil {
		updates = append(updates, "goal_duration = ?")
		args = append(args, *goalDuration)
	}

	if goalTimeframe != nil {
		updates = append(updates, "goal_timeframe = ?")
		args = append(args, string(*goalTimeframe))
	}

	if len(updates) == 0 {
		return fmt.Errorf("no fields to update")
	}

	args = append(args, oldName)

	query := fmt.Sprintf("UPDATE projects SET %s WHERE name = ?", strings.Join(updates, ", "))
	_, err = s.db.Exec(query, args...)
	if err != nil {
		return fmt.Errorf("failed to update project '%s': %w", oldName, err)
	}

	return nil
}

type reportBreakdown int

const (
	reportBreakdownNone reportBreakdown = iota
	reportBreakdownByWeekday
	reportBreakdownByMonth
	reportBreakdownByDate
)

func (s *Store) GetProjectReport(projectName string, start, end time.Time) (*model.ProjectReport, error) {
	return s.getProjectReport(projectName, start, end, reportBreakdownNone)
}

func (s *Store) GetProjectReportWithDayBreakdown(projectName string, start, end time.Time) (*model.ProjectReport, error) {
	return s.getProjectReport(projectName, start, end, reportBreakdownByWeekday)
}

func (s *Store) GetProjectReportWithMonthBreakdown(projectName string, start, end time.Time) (*model.ProjectReport, error) {
	return s.getProjectReport(projectName, start, end, reportBreakdownByMonth)
}

func (s *Store) GetProjectReportWithDateBreakdown(projectName string, start, end time.Time) (*model.ProjectReport, error) {
	return s.getProjectReport(projectName, start, end, reportBreakdownByDate)
}

func (s *Store) getProjectReport(projectName string, start, end time.Time, breakdown reportBreakdown) (*model.ProjectReport, error) {
	originalStart := start

	var projectID int64
	var goalDuration time.Duration
	var goalTimeframeStr string

	// Get project details
	query := "SELECT id, goal_duration, goal_timeframe FROM projects WHERE name = ?"
	err := s.db.QueryRow(query, projectName).Scan(&projectID, &goalDuration, &goalTimeframeStr)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("project '%s' not found", projectName)
		}
		return nil, fmt.Errorf("failed to query project by name: %w", err)
	}
	goalTimeframe, err := model.ParseGoalTimeframe(goalTimeframeStr)
	if err != nil {
		return nil, fmt.Errorf("invalid goal_timeframe in database: %w", err)
	}

	// Query time entries within range
	entriesQuery := `
		SELECT start_time, end_time
		FROM time_entries
		WHERE project_id = ?
		AND start_time < ?
		AND (end_time > ? OR end_time IS NULL)
	`

	rows, err := s.db.Query(entriesQuery, projectID, end, start)
	if err != nil {
		return nil, fmt.Errorf("failed to query time entries: %w", err)
	}
	defer rows.Close()

	var totalDuration time.Duration
	var dayDurations map[time.Weekday]time.Duration
	var monthDurations map[time.Month]time.Duration
	var dateDurations map[time.Time]time.Duration

	switch breakdown {
	case reportBreakdownByWeekday:
		dayDurations = make(map[time.Weekday]time.Duration)
	case reportBreakdownByMonth:
		monthDurations = make(map[time.Month]time.Duration)
	case reportBreakdownByDate:
		dateDurations = make(map[time.Time]time.Duration)
	}

	now := time.Now()
	for rows.Next() {
		var startTime time.Time
		var endTime *time.Time
		if err := rows.Scan(&startTime, &endTime); err != nil {
			return nil, fmt.Errorf("failed to scan time entry: %w", err)
		}

		// Calculate effective start and end within the window
		effectiveStart := startTime
		if effectiveStart.Before(start) {
			effectiveStart = start
		}

		effectiveEnd := now
		if endTime != nil {
			effectiveEnd = *endTime
		}

		if effectiveEnd.After(end) {
			effectiveEnd = end
		}

		if effectiveEnd.After(effectiveStart) {
			duration := effectiveEnd.Sub(effectiveStart)
			totalDuration += duration

			if breakdown == reportBreakdownByWeekday || breakdown == reportBreakdownByMonth || breakdown == reportBreakdownByDate {
				currentStart := effectiveStart
				for currentStart.Before(effectiveEnd) {
					dayEnd := time.Date(currentStart.Year(), currentStart.Month(), currentStart.Day(), 23, 59, 59, 999999999, currentStart.Location())

					var segmentEnd time.Time
					if effectiveEnd.Before(dayEnd) || effectiveEnd.Equal(dayEnd) {
						segmentEnd = effectiveEnd
					} else {
						segmentEnd = dayEnd
					}

					segmentDuration := segmentEnd.Sub(currentStart)
					if segmentDuration > 0 {
						switch breakdown {
						case reportBreakdownByWeekday:
							dayDurations[currentStart.Weekday()] += segmentDuration
						case reportBreakdownByMonth:
							monthDurations[currentStart.Month()] += segmentDuration
						case reportBreakdownByDate:
							dateKey := time.Date(currentStart.Year(), currentStart.Month(), currentStart.Day(), 0, 0, 0, 0, originalStart.Location())
							dateDurations[dateKey] += segmentDuration
						}
					}

					currentStart = time.Date(currentStart.Year(), currentStart.Month(), currentStart.Day(), 0, 0, 0, 0, currentStart.Location()).AddDate(0, 0, 1)
				}
			}
		}
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating time entries: %w", err)
	}

	// Calculate prorated target duration
	proratedTarget := model.CalculateTarget(goalDuration, goalTimeframe, start, end)

	var dayBreakdowns []model.DayBreakdown
	if breakdown == reportBreakdownByWeekday {
		weekdayOrder := []time.Weekday{
			time.Monday,
			time.Tuesday,
			time.Wednesday,
			time.Thursday,
			time.Friday,
			time.Saturday,
			time.Sunday,
		}

		for _, weekday := range weekdayOrder {
			dayBreakdowns = append(dayBreakdowns, model.DayBreakdown{
				Weekday:  weekday,
				Duration: dayDurations[weekday],
			})
		}
	}

	var monthBreakdowns []model.MonthBreakdown
	if breakdown == reportBreakdownByMonth {
		monthOrder := []time.Month{
			time.January, time.February, time.March, time.April,
			time.May, time.June, time.July, time.August,
			time.September, time.October, time.November, time.December,
		}

		for _, month := range monthOrder {
			if dur, ok := monthDurations[month]; ok {
				monthBreakdowns = append(monthBreakdowns, model.MonthBreakdown{
					Month:    month,
					Duration: dur,
				})
			}
		}
	}

	var dateBreakdowns []model.DateBreakdown
	if breakdown == reportBreakdownByDate {
		// Iterate from period start to end, including zero-duration dates
		d := time.Date(originalStart.Year(), originalStart.Month(), originalStart.Day(), 0, 0, 0, 0, originalStart.Location())
		inclusiveEnd := end.Add(-1 * time.Second)
		endDate := time.Date(inclusiveEnd.Year(), inclusiveEnd.Month(), inclusiveEnd.Day(), 0, 0, 0, 0, inclusiveEnd.Location())
		for !d.After(endDate) {
			dateBreakdowns = append(dateBreakdowns, model.DateBreakdown{
				Date:     d,
				Duration: dateDurations[d],
			})
			d = d.AddDate(0, 0, 1)
		}
	}

	return &model.ProjectReport{
		ProjectName:     projectName,
		PeriodStart:     originalStart,
		PeriodEnd:       end.Add(-1 * time.Second), // Convert back to inclusive end
		TargetDuration:  proratedTarget,
		TrackedDuration: totalDuration,
		DayBreakdowns:   dayBreakdowns,
		DateBreakdowns:  dateBreakdowns,
		MonthBreakdowns: monthBreakdowns,
	}, nil
}

func (s *Store) GetLastEntries(limit int, projectName string) ([]model.EntryWithProject, error) {
	query := `
		SELECT e.id, p.name, e.start_time, e.end_time
		FROM time_entries e
		JOIN projects p ON e.project_id = p.id`

	args := []any{}
	if projectName != "" {
		query += ` WHERE p.name = ?`
		args = append(args, projectName)
	}
	query += ` ORDER BY e.start_time DESC LIMIT ?`
	args = append(args, limit)

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query entries: %w", err)
	}
	defer rows.Close()

	var entries []model.EntryWithProject

	for rows.Next() {
		var entry model.EntryWithProject
		if err := rows.Scan(&entry.ID, &entry.ProjectName, &entry.StartTime, &entry.EndTime); err != nil {
			return nil, fmt.Errorf("failed to scan entry: %w", err)
		}
		entries = append(entries, entry)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating entries: %w", err)
	}

	return entries, nil
}

func (s *Store) GetEntryByID(id int64) (*model.TimeEntry, error) {
	query := "SELECT id, project_id, start_time, end_time FROM time_entries WHERE id = ?"

	entry := &model.TimeEntry{}
	err := s.db.QueryRow(query, id).Scan(&entry.ID, &entry.ProjectID, &entry.StartTime, &entry.EndTime)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("entry with id %d not found", id)
		}
		return nil, fmt.Errorf("failed to query entry: %w", err)
	}

	return entry, nil
}

func (s *Store) DeleteEntry(id int64) error {
	result, err := s.db.Exec("DELETE FROM time_entries WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("failed to delete entry: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check deletion result: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("entry with id %d not found", id)
	}

	return nil
}

func (s *Store) UpdateEntryTimes(id int64, startTime *time.Time, endTime *time.Time) error {
	if startTime == nil && endTime == nil {
		return fmt.Errorf("at least one of start_time or end_time must be provided")
	}

	entry, err := s.GetEntryByID(id)
	if err != nil {
		return err
	}

	newStart := entry.StartTime
	if startTime != nil {
		newStart = *startTime
	}

	var newEnd *time.Time
	if endTime != nil {
		newEnd = endTime
	} else {
		newEnd = entry.EndTime
	}

	if newEnd != nil && newStart.After(*newEnd) {
		return fmt.Errorf("start_time must be before end_time")
	}

	updates := []string{}
	args := []any{}

	if startTime != nil {
		updates = append(updates, "start_time = ?")
		args = append(args, *startTime)
	}

	if endTime != nil {
		updates = append(updates, "end_time = ?")
		args = append(args, *endTime)
	}

	args = append(args, id)

	query := fmt.Sprintf("UPDATE time_entries SET %s WHERE id = ?", strings.Join(updates, ", "))
	_, err = s.db.Exec(query, args...)
	if err != nil {
		return fmt.Errorf("failed to update entry: %w", err)
	}

	return nil
}
