package database

import "fmt"

type migration struct {
	version                 int
	requiresTableRecreation bool
	sql                     string
}

var migrations = []migration{
	{1, false, `CREATE TABLE IF NOT EXISTS projects (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL UNIQUE,
		weekly_target INTEGER NOT NULL DEFAULT 0
	)`},
	{2, false, `CREATE TABLE IF NOT EXISTS time_entries (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		project_id INTEGER NOT NULL,
		start_time DATETIME NOT NULL,
		end_time DATETIME,
		FOREIGN KEY(project_id) REFERENCES projects(id) ON DELETE CASCADE
	)`},
	{3, true, `
		CREATE TABLE projects_new (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL UNIQUE,
			goal_duration INTEGER NOT NULL DEFAULT 0,
			goal_timeframe TEXT NOT NULL DEFAULT 'weekly'
		);
		INSERT INTO projects_new (id, name, goal_duration, goal_timeframe)
			SELECT id, name, weekly_target, 'weekly' FROM projects;
		DROP TABLE projects;
		ALTER TABLE projects_new RENAME TO projects;
	`},
}

func (s *Store) migrate() error {
	if _, err := s.db.Exec(`CREATE TABLE IF NOT EXISTS schema_version (
		version INTEGER NOT NULL
	)`); err != nil {
		return fmt.Errorf("failed to create schema_version table: %w", err)
	}

	var current int
	if err := s.db.QueryRow("SELECT COALESCE(MAX(version), 0) FROM schema_version").Scan(&current); err != nil {
		return fmt.Errorf("failed to read schema version: %w", err)
	}

	for _, m := range migrations {
		if m.version <= current {
			continue
		}

		// Migration 3 requires foreign keys to be disabled for table recreation
		if m.requiresTableRecreation {
			if _, err := s.db.Exec("PRAGMA foreign_keys = OFF"); err != nil {
				return fmt.Errorf("failed to disable foreign keys for migration %d: %w", m.version, err)
			}
		}

		tx, err := s.db.Begin()
		if err != nil {
			return fmt.Errorf("failed to begin migration transaction: %w", err)
		}

		if _, err := tx.Exec(m.sql); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("migration %d failed: %w", m.version, err)
		}

		if _, err := tx.Exec("INSERT INTO schema_version (version) VALUES (?)", m.version); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("failed to record migration %d: %w", m.version, err)
		}

		if err := tx.Commit(); err != nil {
			return fmt.Errorf("failed to commit migration %d: %w", m.version, err)
		}

		// Re-enable foreign keys after migration 3
		if m.requiresTableRecreation {
			if _, err := s.db.Exec("PRAGMA foreign_keys = ON"); err != nil {
				return fmt.Errorf("failed to re-enable foreign keys after migration %d: %w", m.version, err)
			}
		}
	}

	return nil
}
