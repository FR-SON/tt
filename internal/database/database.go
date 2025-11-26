package database

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	_ "modernc.org/sqlite"

	"github.com/fr-son/timetrack-cli/internal/model"
)

type Store struct {
	db *sql.DB
}

func NewStore(dataSourceName string) (*Store, error) {
	db, err := sql.Open("sqlite", dataSourceName)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}
	return &Store{db: db}, nil
}

func (s *Store) Init() error {
	schema := `
	CREATE TABLE IF NOT EXISTS projects (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL UNIQUE,
		weekly_target INTEGER NOT NULL DEFAULT 0
	);

	CREATE TABLE IF NOT EXISTS time_entries (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		project_id INTEGER NOT NULL,
		start_time DATETIME NOT NULL,
		end_time DATETIME,
		FOREIGN KEY(project_id) REFERENCES projects(id) ON DELETE CASCADE
	);
	`
	_, err := s.db.Exec(schema)
	if err != nil {
		return fmt.Errorf("failed to initialize database schema: %w", err)
	}
	return nil
}

func (s *Store) CreateProject(p *model.Project) error {
	query := `INSERT INTO projects (name, weekly_target) VALUES (?, ?)`

	_, err := s.db.Exec(query, p.Name, p.WeeklyTarget)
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
		if err := rows.Scan(&entry.EntryID, &entry.ProjectName, &entry.StartTime); err != nil {
			return nil, fmt.Errorf("failed to scan active entry: %w", err)
		}
		entries = append(entries, entry)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating active entries: %w", err)
	}

	return entries, nil
}
