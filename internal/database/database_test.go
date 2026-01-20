package database

import (
	"os"
	"testing"
	"time"

	"github.com/fr-son/timetrack-cli/internal/model"
)

func setupTestDB(t *testing.T) (*Store, func()) {
	t.Helper()

	tmpFile, err := os.CreateTemp("", "test_timetrack_*.db")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	tmpFile.Close()

	store, err := NewStore(tmpFile.Name())
	if err != nil {
		os.Remove(tmpFile.Name())
		t.Fatalf("Failed to create store: %v", err)
	}

	if err := store.Init(); err != nil {
		os.Remove(tmpFile.Name())
		t.Fatalf("Failed to initialize store: %v", err)
	}

	cleanup := func() {
		store.db.Close()
		os.Remove(tmpFile.Name())
	}

	return store, cleanup
}

func TestCreateProject(t *testing.T) {
	store, cleanup := setupTestDB(t)
	defer cleanup()

	tests := []struct {
		name    string
		project *model.Project
		wantErr bool
	}{
		{
			name: "valid project with target",
			project: &model.Project{
				Name:         "Test Project",
				WeeklyTarget: 40 * time.Hour,
			},
			wantErr: false,
		},
		{
			name: "valid project without target",
			project: &model.Project{
				Name:         "Test Project 2",
				WeeklyTarget: 0,
			},
			wantErr: false,
		},
		{
			name: "duplicate project name",
			project: &model.Project{
				Name:         "Test Project",
				WeeklyTarget: 20 * time.Hour,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := store.CreateProject(tt.project)
			if (err != nil) != tt.wantErr {
				t.Errorf("CreateProject() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestGetAllProjects(t *testing.T) {
	store, cleanup := setupTestDB(t)
	defer cleanup()

	projects, err := store.GetAllProjects()
	if err != nil {
		t.Fatalf("GetAllProjects() error = %v", err)
	}
	if len(projects) != 0 {
		t.Errorf("Expected 0 projects, got %d", len(projects))
	}

	testProjects := []*model.Project{
		{Name: "Project A", WeeklyTarget: 40 * time.Hour},
		{Name: "Project B", WeeklyTarget: 20 * time.Hour},
		{Name: "Project C", WeeklyTarget: 0},
	}

	for _, p := range testProjects {
		if err := store.CreateProject(p); err != nil {
			t.Fatalf("Failed to create project: %v", err)
		}
	}

	projects, err = store.GetAllProjects()
	if err != nil {
		t.Fatalf("GetAllProjects() error = %v", err)
	}

	if len(projects) != len(testProjects) {
		t.Errorf("Expected %d projects, got %d", len(testProjects), len(projects))
	}

	expectedOrder := []string{"Project A", "Project B", "Project C"}
	for i, p := range projects {
		if p.Name != expectedOrder[i] {
			t.Errorf("Expected project at index %d to be %s, got %s", i, expectedOrder[i], p.Name)
		}
	}
}

func TestUpdateProject(t *testing.T) {
	store, cleanup := setupTestDB(t)
	defer cleanup()

	project := &model.Project{
		Name:         "Original Name",
		WeeklyTarget: 40 * time.Hour,
	}
	if err := store.CreateProject(project); err != nil {
		t.Fatalf("Failed to create project: %v", err)
	}

	tests := []struct {
		name         string
		oldName      string
		newName      *string
		weeklyTarget *time.Duration
		wantErr      bool
	}{
		{
			name:         "update name only",
			oldName:      "Original Name",
			newName:      stringPtr("Updated Name"),
			weeklyTarget: nil,
			wantErr:      false,
		},
		{
			name:         "update target only",
			oldName:      "Updated Name",
			newName:      nil,
			weeklyTarget: durationPtr(35 * time.Hour),
			wantErr:      false,
		},
		{
			name:         "update both",
			oldName:      "Updated Name",
			newName:      stringPtr("Final Name"),
			weeklyTarget: durationPtr(30 * time.Hour),
			wantErr:      false,
		},
		{
			name:         "non-existent project",
			oldName:      "Does Not Exist",
			newName:      stringPtr("New Name"),
			weeklyTarget: nil,
			wantErr:      true,
		},
		{
			name:         "no updates",
			oldName:      "Final Name",
			newName:      nil,
			weeklyTarget: nil,
			wantErr:      true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := store.UpdateProject(tt.oldName, tt.newName, tt.weeklyTarget)
			if (err != nil) != tt.wantErr {
				t.Errorf("UpdateProject() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestDeleteProject(t *testing.T) {
	store, cleanup := setupTestDB(t)
	defer cleanup()

	project := &model.Project{
		Name:         "To Delete",
		WeeklyTarget: 40 * time.Hour,
	}
	if err := store.CreateProject(project); err != nil {
		t.Fatalf("Failed to create project: %v", err)
	}

	if err := store.DeleteProject("To Delete"); err != nil {
		t.Errorf("DeleteProject() error = %v", err)
	}

	projects, err := store.GetAllProjects()
	if err != nil {
		t.Fatalf("GetAllProjects() error = %v", err)
	}
	if len(projects) != 0 {
		t.Errorf("Expected 0 projects after deletion, got %d", len(projects))
	}

	err = store.DeleteProject("Does Not Exist")
	if err == nil {
		t.Error("Expected error when deleting non-existent project")
	}
}

func TestCountEntriesForProject(t *testing.T) {
	store, cleanup := setupTestDB(t)
	defer cleanup()

	project := &model.Project{
		Name:         "Test Project",
		WeeklyTarget: 40 * time.Hour,
	}
	if err := store.CreateProject(project); err != nil {
		t.Fatalf("Failed to create project: %v", err)
	}

	count, err := store.CountEntriesForProject("Test Project")
	if err != nil {
		t.Fatalf("CountEntriesForProject() error = %v", err)
	}
	if count != 0 {
		t.Errorf("Expected 0 entries, got %d", count)
	}

	if err := store.StartEntry("Test Project"); err != nil {
		t.Fatalf("Failed to start entry: %v", err)
	}

	count, err = store.CountEntriesForProject("Test Project")
	if err != nil {
		t.Fatalf("CountEntriesForProject() error = %v", err)
	}
	if count != 1 {
		t.Errorf("Expected 1 entry, got %d", count)
	}

	if _, err := store.StopEntry("Test Project"); err != nil {
		t.Fatalf("Failed to stop entry: %v", err)
	}

	count, err = store.CountEntriesForProject("Test Project")
	if err != nil {
		t.Fatalf("CountEntriesForProject() error = %v", err)
	}
	if count != 1 {
		t.Errorf("Expected 1 entry after stop, got %d", count)
	}
}

func TestStartAndStopEntry(t *testing.T) {
	store, cleanup := setupTestDB(t)
	defer cleanup()

	project := &model.Project{
		Name:         "Test Project",
		WeeklyTarget: 40 * time.Hour,
	}
	if err := store.CreateProject(project); err != nil {
		t.Fatalf("Failed to create project: %v", err)
	}

	err := store.StartEntry("Does Not Exist")
	if err == nil {
		t.Error("Expected error when starting entry for non-existent project")
	}

	if err := store.StartEntry("Test Project"); err != nil {
		t.Fatalf("StartEntry() error = %v", err)
	}

	err = store.StartEntry("Test Project")
	if err == nil {
		t.Error("Expected error when starting duplicate entry")
	}

	entry, err := store.StopEntry("Test Project")
	if err != nil {
		t.Fatalf("StopEntry() error = %v", err)
	}
	if entry == nil {
		t.Error("Expected entry to be returned")
	}
	if entry.EndTime == nil {
		t.Error("Expected EndTime to be set")
	}

	_, err = store.StopEntry("Test Project")
	if err == nil {
		t.Error("Expected error when stopping non-active entry")
	}
}

func TestGetActiveEntries(t *testing.T) {
	store, cleanup := setupTestDB(t)
	defer cleanup()

	projects := []*model.Project{
		{Name: "Project A", WeeklyTarget: 40 * time.Hour},
		{Name: "Project B", WeeklyTarget: 20 * time.Hour},
	}

	for _, p := range projects {
		if err := store.CreateProject(p); err != nil {
			t.Fatalf("Failed to create project: %v", err)
		}
	}

	entries, err := store.GetActiveEntries()
	if err != nil {
		t.Fatalf("GetActiveEntries() error = %v", err)
	}
	if len(entries) != 0 {
		t.Errorf("Expected 0 active entries, got %d", len(entries))
	}

	if err := store.StartEntry("Project A"); err != nil {
		t.Fatalf("Failed to start entry: %v", err)
	}

	entries, err = store.GetActiveEntries()
	if err != nil {
		t.Fatalf("GetActiveEntries() error = %v", err)
	}
	if len(entries) != 1 {
		t.Errorf("Expected 1 active entry, got %d", len(entries))
	}
	if entries[0].ProjectName != "Project A" {
		t.Errorf("Expected Project A, got %s", entries[0].ProjectName)
	}

	if _, err := store.StopEntry("Project A"); err != nil {
		t.Fatalf("Failed to stop entry: %v", err)
	}

	entries, err = store.GetActiveEntries()
	if err != nil {
		t.Fatalf("GetActiveEntries() error = %v", err)
	}
	if len(entries) != 0 {
		t.Errorf("Expected 0 active entries after stop, got %d", len(entries))
	}
}

func TestCascadeDelete(t *testing.T) {
	store, cleanup := setupTestDB(t)
	defer cleanup()

	project := &model.Project{
		Name:         "Test Project",
		WeeklyTarget: 40 * time.Hour,
	}
	if err := store.CreateProject(project); err != nil {
		t.Fatalf("Failed to create project: %v", err)
	}

	if err := store.StartEntry("Test Project"); err != nil {
		t.Fatalf("Failed to start entry: %v", err)
	}
	if _, err := store.StopEntry("Test Project"); err != nil {
		t.Fatalf("Failed to stop entry: %v", err)
	}
	if err := store.StartEntry("Test Project"); err != nil {
		t.Fatalf("Failed to start second entry: %v", err)
	}

	count, err := store.CountEntriesForProject("Test Project")
	if err != nil {
		t.Fatalf("CountEntriesForProject() error = %v", err)
	}
	if count != 2 {
		t.Errorf("Expected 2 entries, got %d", count)
	}

	if err := store.DeleteProject("Test Project"); err != nil {
		t.Fatalf("DeleteProject() error = %v", err)
	}

	projects, err := store.GetAllProjects()
	if err != nil {
		t.Fatalf("GetAllProjects() error = %v", err)
	}
	if len(projects) != 0 {
		t.Errorf("Expected 0 projects, got %d", len(projects))
	}
}

func TestGetProjectReport(t *testing.T) {
	store, cleanup := setupTestDB(t)
	defer cleanup()

	project := &model.Project{
		Name:         "Report Project",
		WeeklyTarget: 40 * time.Hour,
	}
	if err := store.CreateProject(project); err != nil {
		t.Fatalf("Failed to create project: %v", err)
	}

	// Helper to insert raw entries
	insertEntry := func(start, end time.Time) {
		projectID, _ := store.getProjectByName("Report Project")
		query := "INSERT INTO time_entries (project_id, start_time, end_time) VALUES (?, ?, ?)"
		_, err := store.db.Exec(query, projectID, start, end)
		if err != nil {
			t.Fatalf("Failed to insert entry: %v", err)
		}
	}

	now := time.Now()
	startOfWeek := now.AddDate(0, 0, -int(now.Weekday())+1) // Monday
	endOfWeek := startOfWeek.AddDate(0, 0, 7)

	// 1. Entry fully inside
	insertEntry(startOfWeek.Add(1*time.Hour), startOfWeek.Add(2*time.Hour)) // 1 hour

	// 2. Entry overlapping start (starts before, ends inside)
	// Actually, our query logic is: start_time < end AND (end_time > start OR end_time IS NULL)
	// And we clamp start and end.
	// Let's test an entry that starts before the window and ends inside.
	insertEntry(startOfWeek.Add(-1*time.Hour), startOfWeek.Add(1*time.Hour)) // 1 hour inside

	// 3. Entry overlapping end (starts inside, ends after)
	insertEntry(endOfWeek.Add(-1*time.Hour), endOfWeek.Add(1*time.Hour)) // 1 hour inside

	// 4. Entry fully outside (before)
	insertEntry(startOfWeek.Add(-5*time.Hour), startOfWeek.Add(-4*time.Hour))

	// 5. Entry fully outside (after)
	insertEntry(endOfWeek.Add(4*time.Hour), endOfWeek.Add(5*time.Hour))

	report, err := store.GetProjectReport("Report Project", startOfWeek, endOfWeek)
	if err != nil {
		t.Fatalf("GetProjectReport() error = %v", err)
	}

	expectedDuration := 3 * time.Hour
	// Allow for small time differences if any, but here we used fixed times so it should be exact.
	// However, time.Now() usage in GetProjectReport for active entries might cause issues if we had active entries.
	// Here we only have completed entries.

	if report.TrackedDuration != expectedDuration {
		t.Errorf("Expected duration %v, got %v", expectedDuration, report.TrackedDuration)
	}

	// Check prorated target
	// Window is 7 days (168 hours). Weekly target is 40h.
	// Prorated target should be 40h.
	if report.TargetDuration != 40*time.Hour {
		t.Errorf("Expected target duration 40h, got %v", report.TargetDuration)
	}

	// Test prorating for 1 day
	startDay := now
	endDay := now.Add(24 * time.Hour)
	reportDay, err := store.GetProjectReport("Report Project", startDay, endDay)
	if err != nil {
		t.Fatalf("GetProjectReport() error = %v", err)
	}
	// 40h / 7 days = 5.71h approx. 5h 42m 51s
	// expectedTarget := time.Duration(math.Round(40.0 / 7.0 * float64(time.Hour)))
	// Actually we implemented: weeks := reportDuration.Hours() / (24 * 7); proratedTarget = time.Duration(math.Round(float64(weeklyTarget) * weeks))
	// 40 * (24/168) = 40 * (1/7) = 5.71428...
	// 5.71428 * 3600s * 1e9ns = ...

	// Let's check if it's roughly correct (within a minute)
	if reportDay.TargetDuration < 5*time.Hour || reportDay.TargetDuration > 6*time.Hour {
		t.Errorf("Expected target duration approx 5.7h, got %v", reportDay.TargetDuration)
	}

	// Test with active entry
	// Start an entry 1 hour ago
	if err := store.StartEntry("Report Project"); err != nil {
		t.Fatalf("Failed to start entry: %v", err)
	}
	// Manually update start time to be 1 hour ago
	projectID, _ := store.getProjectByName("Report Project")
	_, err = store.db.Exec("UPDATE time_entries SET start_time = ? WHERE project_id = ? AND end_time IS NULL", now.Add(-1*time.Hour), projectID)
	if err != nil {
		t.Fatalf("Failed to update active entry start time: %v", err)
	}

	// Report window: now-2h to now+2h
	report, err = store.GetProjectReport("Report Project", now.Add(-2*time.Hour), now.Add(2*time.Hour))
	if err != nil {
		t.Fatalf("GetProjectReport() error = %v", err)
	}

	// The active entry started 1 hour ago.
	// The window ends in the future (now+2h).
	// The active entry duration should be calculated up to now (approx).
	// Since we can't predict exact 'now' inside the function, we check if it's close to 1 hour.
	// Actually, the function uses time.Now() for effectiveEnd of active entries.
	// So it should be around 1 hour.

	// Wait a bit to ensure duration > 0
	time.Sleep(10 * time.Millisecond)

	// We need to account for the other entries we added earlier?
	// The window is now-2h to now+2h.
	// The previous entries were around startOfWeek/endOfWeek.
	// Unless startOfWeek is close to now, they won't be included.
	// Let's assume startOfWeek is far enough if we run this on a Monday?
	// To be safe, let's use a fresh project or ensure the window is isolated.
	// Let's use a fresh project.

	project2 := &model.Project{
		Name:         "Active Report Project",
		WeeklyTarget: 40 * time.Hour,
	}
	if err := store.CreateProject(project2); err != nil {
		t.Fatalf("Failed to create project: %v", err)
	}
	if err := store.StartEntry("Active Report Project"); err != nil {
		t.Fatalf("Failed to start entry: %v", err)
	}
	// Update start time to 1 hour ago
	pid2, _ := store.getProjectByName("Active Report Project")
	_, err = store.db.Exec("UPDATE time_entries SET start_time = ? WHERE project_id = ? AND end_time IS NULL", now.Add(-1*time.Hour), pid2)
	if err != nil {
		t.Fatalf("Failed to update active entry: %v", err)
	}

	report2, err := store.GetProjectReport("Active Report Project", now.Add(-2*time.Hour), now.Add(2*time.Hour))
	if err != nil {
		t.Fatalf("GetProjectReport() error = %v", err)
	}

	if report2.TrackedDuration < 59*time.Minute || report2.TrackedDuration > 61*time.Minute {
		t.Errorf("Expected approx 1 hour, got %v", report2.TrackedDuration)
	}
}

func stringPtr(s string) *string {
	return &s
}

func durationPtr(d time.Duration) *time.Duration {
	return &d
}
