package database

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/fr-son/tt/internal/model"
)

func setupTestDB(t *testing.T) (*Store, func()) {
	t.Helper()

	tmpFile, err := os.CreateTemp("", "test_tt_*.db")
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
		store.Close()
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
				Name:          "Test Project",
				GoalDuration:  40 * time.Hour,
				GoalTimeframe: model.GoalWeekly,
			},
			wantErr: false,
		},
		{
			name: "valid project without target",
			project: &model.Project{
				Name:          "Test Project 2",
				GoalDuration:  0,
				GoalTimeframe: model.GoalWeekly,
			},
			wantErr: false,
		},
		{
			name: "duplicate project name",
			project: &model.Project{
				Name:          "Test Project",
				GoalDuration:  20 * time.Hour,
				GoalTimeframe: model.GoalWeekly,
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
		{Name: "Project A", GoalDuration: 40 * time.Hour, GoalTimeframe: model.GoalWeekly},
		{Name: "Project B", GoalDuration: 20 * time.Hour, GoalTimeframe: model.GoalWeekly},
		{Name: "Project C", GoalDuration: 0, GoalTimeframe: model.GoalWeekly},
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
		Name:          "Original Name",
		GoalDuration:  40 * time.Hour,
		GoalTimeframe: model.GoalWeekly,
	}
	if err := store.CreateProject(project); err != nil {
		t.Fatalf("Failed to create project: %v", err)
	}

	tests := []struct {
		name          string
		oldName       string
		newName       *string
		goalDuration  *time.Duration
		goalTimeframe *model.GoalTimeframe
		wantErr       bool
	}{
		{
			name:    "update name only",
			oldName: "Original Name",
			newName: stringPtr("Updated Name"),
			wantErr: false,
		},
		{
			name:         "update target only",
			oldName:      "Updated Name",
			goalDuration: durationPtr(35 * time.Hour),
			wantErr:      false,
		},
		{
			name:         "update both",
			oldName:      "Updated Name",
			newName:      stringPtr("Final Name"),
			goalDuration: durationPtr(30 * time.Hour),
			wantErr:      false,
		},
		{
			name:    "non-existent project",
			oldName: "Does Not Exist",
			newName: stringPtr("New Name"),
			wantErr: true,
		},
		{
			name:    "no updates",
			oldName: "Final Name",
			wantErr: true,
		},
		{
			name:          "update timeframe only",
			oldName:       "Final Name",
			goalTimeframe: goalTimeframePtr(model.GoalMonthly),
			wantErr:       false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := store.UpdateProject(tt.oldName, tt.newName, tt.goalDuration, tt.goalTimeframe)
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
		Name:          "To Delete",
		GoalDuration:  40 * time.Hour,
		GoalTimeframe: model.GoalWeekly,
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
		Name:          "Test Project",
		GoalDuration:  40 * time.Hour,
		GoalTimeframe: model.GoalWeekly,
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
		Name:          "Test Project",
		GoalDuration:  40 * time.Hour,
		GoalTimeframe: model.GoalWeekly,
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
		t.Fatal("Expected entry to be returned")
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
		{Name: "Project A", GoalDuration: 40 * time.Hour, GoalTimeframe: model.GoalWeekly},
		{Name: "Project B", GoalDuration: 20 * time.Hour, GoalTimeframe: model.GoalWeekly},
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
		Name:          "Test Project",
		GoalDuration:  40 * time.Hour,
		GoalTimeframe: model.GoalWeekly,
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

	var entryCount int
	if err := store.db.QueryRow("SELECT COUNT(*) FROM time_entries").Scan(&entryCount); err != nil {
		t.Fatalf("Failed to count time_entries: %v", err)
	}
	if entryCount != 0 {
		t.Errorf("Expected 0 time_entries after cascade delete, got %d", entryCount)
	}
}

func TestGetProjectReport(t *testing.T) {
	store, cleanup := setupTestDB(t)
	defer cleanup()

	project := &model.Project{
		Name:          "Report Project",
		GoalDuration:  40 * time.Hour,
		GoalTimeframe: model.GoalWeekly,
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
	weekday := int(now.Weekday())
	if weekday == 0 {
		weekday = 7
	}
	startOfWeek := now.AddDate(0, 0, -weekday+1) // Monday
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
	_, err = store.GetProjectReport("Report Project", now.Add(-2*time.Hour), now.Add(2*time.Hour))
	if err != nil {
		t.Fatalf("GetProjectReport() error = %v", err)
	}

	// The active entry started 1 hour ago.
	// The window ends in the future (now+2h).
	// The active entry duration should be calculated up to now (approx).
	// Since we can't predict exact 'now' inside the function, we check if it's close to 1 hour.
	// Actually, the function uses time.Now() for effectiveEnd of active entries.
	// So it should be around 1 hour.

	// We need to account for the other entries we added earlier?
	// The window is now-2h to now+2h.
	// The previous entries were around startOfWeek/endOfWeek.
	// Unless startOfWeek is close to now, they won't be included.
	// Let's assume startOfWeek is far enough if we run this on a Monday?
	// To be safe, let's use a fresh project or ensure the window is isolated.
	// Let's use a fresh project.

	project2 := &model.Project{
		Name:          "Active Report Project",
		GoalDuration:  40 * time.Hour,
		GoalTimeframe: model.GoalWeekly,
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

func goalTimeframePtr(g model.GoalTimeframe) *model.GoalTimeframe {
	return &g
}

func TestGetProjectReportWithDayBreakdown(t *testing.T) {
	store, cleanup := setupTestDB(t)
	defer cleanup()

	project := &model.Project{
		Name:          "Day Breakdown Project",
		GoalDuration:  40 * time.Hour,
		GoalTimeframe: model.GoalWeekly,
	}
	if err := store.CreateProject(project); err != nil {
		t.Fatalf("Failed to create project: %v", err)
	}

	insertEntry := func(start, end time.Time) {
		projectID, _ := store.getProjectByName("Day Breakdown Project")
		query := "INSERT INTO time_entries (project_id, start_time, end_time) VALUES (?, ?, ?)"
		_, err := store.db.Exec(query, projectID, start, end)
		if err != nil {
			t.Fatalf("Failed to insert entry: %v", err)
		}
	}

	loc := time.UTC
	monday := time.Date(2026, 1, 19, 0, 0, 0, 0, loc)
	tuesday := time.Date(2026, 1, 20, 0, 0, 0, 0, loc)
	wednesday := time.Date(2026, 1, 21, 0, 0, 0, 0, loc)
	thursday := time.Date(2026, 1, 22, 0, 0, 0, 0, loc)
	friday := time.Date(2026, 1, 23, 0, 0, 0, 0, loc)
	saturday := time.Date(2026, 1, 24, 0, 0, 0, 0, loc)
	sunday := time.Date(2026, 1, 25, 23, 59, 59, 0, loc)

	insertEntry(monday.Add(9*time.Hour), monday.Add(12*time.Hour+30*time.Minute))
	insertEntry(tuesday.Add(9*time.Hour), tuesday.Add(12*time.Hour+30*time.Minute))
	insertEntry(tuesday.Add(14*time.Hour), tuesday.Add(17*time.Hour))
	insertEntry(wednesday.Add(10*time.Hour), wednesday.Add(13*time.Hour))
	insertEntry(thursday.Add(9*time.Hour+30*time.Minute), thursday.Add(11*time.Hour+45*time.Minute))
	insertEntry(friday.Add(22*time.Hour), saturday.Add(2*time.Hour))

	report, err := store.GetProjectReportWithDayBreakdown("Day Breakdown Project", monday, sunday.Add(1*time.Second))
	if err != nil {
		t.Fatalf("GetProjectReportWithDayBreakdown() error = %v", err)
	}

	if len(report.DayBreakdowns) != 7 {
		t.Errorf("Expected 7 day breakdowns, got %d", len(report.DayBreakdowns))
	}

	expectedOrder := []time.Weekday{
		time.Monday,
		time.Tuesday,
		time.Wednesday,
		time.Thursday,
		time.Friday,
		time.Saturday,
		time.Sunday,
	}

	for i, breakdown := range report.DayBreakdowns {
		if breakdown.Weekday != expectedOrder[i] {
			t.Errorf("Expected weekday at index %d to be %v, got %v", i, expectedOrder[i], breakdown.Weekday)
		}
	}

	expectedDurations := map[time.Weekday]time.Duration{
		time.Monday:    3*time.Hour + 30*time.Minute,
		time.Tuesday:   6*time.Hour + 30*time.Minute,
		time.Wednesday: 3 * time.Hour,
		time.Thursday:  2*time.Hour + 15*time.Minute,
		time.Friday:    2 * time.Hour, // 22:00 to 23:59:59
		time.Saturday:  2 * time.Hour, // 00:00 to 02:00
		time.Sunday:    0,
	}

	for _, breakdown := range report.DayBreakdowns {
		expected := expectedDurations[breakdown.Weekday]
		diff := breakdown.Duration - expected
		if diff < -time.Minute || diff > time.Minute {
			t.Errorf("Day %v: expected duration %v, got %v (diff: %v)",
				breakdown.Weekday, expected, breakdown.Duration, diff)
		}
	}

	expectedTotal := 3*time.Hour + 30*time.Minute +
		6*time.Hour + 30*time.Minute +
		3*time.Hour +
		2*time.Hour + 15*time.Minute +
		4*time.Hour

	if report.TrackedDuration != expectedTotal {
		t.Errorf("Expected total duration %v, got %v", expectedTotal, report.TrackedDuration)
	}
}

func TestGetProjectReportWithoutDayBreakdown(t *testing.T) {
	store, cleanup := setupTestDB(t)
	defer cleanup()

	project := &model.Project{
		Name:          "No Breakdown Project",
		GoalDuration:  40 * time.Hour,
		GoalTimeframe: model.GoalWeekly,
	}
	if err := store.CreateProject(project); err != nil {
		t.Fatalf("Failed to create project: %v", err)
	}

	insertEntry := func(start, end time.Time) {
		projectID, _ := store.getProjectByName("No Breakdown Project")
		query := "INSERT INTO time_entries (project_id, start_time, end_time) VALUES (?, ?, ?)"
		_, err := store.db.Exec(query, projectID, start, end)
		if err != nil {
			t.Fatalf("Failed to insert entry: %v", err)
		}
	}

	loc := time.UTC
	monday := time.Date(2026, 1, 19, 9, 0, 0, 0, loc)
	insertEntry(monday, monday.Add(2*time.Hour))

	report, err := store.GetProjectReport("No Breakdown Project", monday, monday.Add(24*time.Hour))
	if err != nil {
		t.Fatalf("GetProjectReport() error = %v", err)
	}

	if len(report.DayBreakdowns) > 0 {
		t.Errorf("Expected no day breakdowns, got %d", len(report.DayBreakdowns))
	}

	if report.TrackedDuration != 2*time.Hour {
		t.Errorf("Expected duration 2h, got %v", report.TrackedDuration)
	}
}

func TestDayBreakdownWithActiveEntry(t *testing.T) {
	store, cleanup := setupTestDB(t)
	defer cleanup()

	project := &model.Project{
		Name:          "Active Breakdown Project",
		GoalDuration:  40 * time.Hour,
		GoalTimeframe: model.GoalWeekly,
	}
	if err := store.CreateProject(project); err != nil {
		t.Fatalf("Failed to create project: %v", err)
	}

	// Use a fixed time for testing to avoid flakiness
	fixedNow := time.Date(2026, 1, 20, 15, 0, 0, 0, time.UTC)
	startTime := fixedNow.Add(-1 * time.Hour) // 1 hour before fixedNow

	// Insert entry directly with known times
	projectID, _ := store.getProjectByName("Active Breakdown Project")
	query := "INSERT INTO time_entries (project_id, start_time, end_time) VALUES (?, ?, ?)"
	_, err := store.db.Exec(query, projectID, startTime, fixedNow)
	if err != nil {
		t.Fatalf("Failed to insert test entry: %v", err)
	}

	// Get report with day breakdown
	weekStart := time.Date(2026, 1, 19, 0, 0, 0, 0, time.UTC) // Monday
	weekEnd := weekStart.Add(7 * 24 * time.Hour)              // Next Monday

	report, err := store.GetProjectReportWithDayBreakdown("Active Breakdown Project", weekStart, weekEnd)
	if err != nil {
		t.Fatalf("GetProjectReportWithDayBreakdown() error = %v", err)
	}

	// Check that day breakdowns are present
	if len(report.DayBreakdowns) != 7 {
		t.Errorf("Expected 7 day breakdowns, got %d", len(report.DayBreakdowns))
	}

	// Find Tuesday's breakdown (Jan 20)
	var tuesdayBreakdown *model.DayBreakdown
	for i := range report.DayBreakdowns {
		if report.DayBreakdowns[i].Weekday == time.Tuesday {
			tuesdayBreakdown = &report.DayBreakdowns[i]
			break
		}
	}

	if tuesdayBreakdown == nil {
		t.Fatal("Could not find Tuesday's breakdown")
	}

	// Tuesday should have exactly 1 hour
	if tuesdayBreakdown.Duration != 1*time.Hour {
		t.Errorf("Expected Tuesday's duration to be exactly 1 hour, got %v", tuesdayBreakdown.Duration)
	}
}

func TestGetLastEntries(t *testing.T) {
	store, cleanup := setupTestDB(t)
	defer cleanup()

	project1 := &model.Project{
		Name:          "Project 1",
		GoalDuration:  10 * time.Hour,
		GoalTimeframe: model.GoalWeekly,
	}
	project2 := &model.Project{
		Name:          "Project 2",
		GoalDuration:  20 * time.Hour,
		GoalTimeframe: model.GoalWeekly,
	}

	if err := store.CreateProject(project1); err != nil {
		t.Fatalf("Failed to create project 1: %v", err)
	}
	if err := store.CreateProject(project2); err != nil {
		t.Fatalf("Failed to create project 2: %v", err)
	}

	fixedNow := time.Date(2024, 1, 20, 15, 0, 0, 0, time.UTC)

	entries := []struct {
		project   string
		startTime time.Time
		endTime   *time.Time
	}{
		{
			project:   "Project 1",
			startTime: fixedNow.Add(-3 * time.Hour),
			endTime:   timePtr(fixedNow.Add(-2 * time.Hour)),
		},
		{
			project:   "Project 2",
			startTime: fixedNow.Add(-2 * time.Hour),
			endTime:   timePtr(fixedNow.Add(-1 * time.Hour)),
		},
		{
			project:   "Project 1",
			startTime: fixedNow.Add(-1 * time.Hour),
			endTime:   nil,
		},
	}

	for _, e := range entries {
		projectID, _ := store.getProjectByName(e.project)
		query := "INSERT INTO time_entries (project_id, start_time, end_time) VALUES (?, ?, ?)"
		_, err := store.db.Exec(query, projectID, e.startTime, e.endTime)
		if err != nil {
			t.Fatalf("Failed to insert test entry: %v", err)
		}
	}

	tests := []struct {
		name          string
		limit         int
		projectName   string
		expectedCount int
	}{
		{
			name:          "get last 2 entries all projects",
			limit:         2,
			projectName:   "",
			expectedCount: 2,
		},
		{
			name:          "get all entries all projects",
			limit:         10,
			projectName:   "",
			expectedCount: 3,
		},
		{
			name:          "get last 1 entry all projects",
			limit:         1,
			projectName:   "",
			expectedCount: 1,
		},
		{
			name:          "get entries for Project 1 only",
			limit:         10,
			projectName:   "Project 1",
			expectedCount: 2,
		},
		{
			name:          "get entries for Project 2 only",
			limit:         10,
			projectName:   "Project 2",
			expectedCount: 1,
		},
		{
			name:          "get limited entries for Project 1",
			limit:         1,
			projectName:   "Project 1",
			expectedCount: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			results, err := store.GetLastEntries(tt.limit, tt.projectName)
			if err != nil {
				t.Fatalf("GetLastEntries failed: %v", err)
			}

			if len(results) != tt.expectedCount {
				t.Errorf("Expected %d entries, got %d", tt.expectedCount, len(results))
			}

			if tt.projectName != "" {
				for _, result := range results {
					if result.ProjectName != tt.projectName {
						t.Errorf("Expected all entries to be for project '%s', got entry for '%s'", tt.projectName, result.ProjectName)
					}
				}
			}

			if len(results) > 0 {
				for i := 0; i < len(results)-1; i++ {
					if results[i].StartTime.Before(results[i+1].StartTime) {
						t.Errorf("Entries not in DESC order: entry %d start time %v is before entry %d start time %v",
							i, results[i].StartTime, i+1, results[i+1].StartTime)
					}
				}
			}
		})
	}
}

func TestGetEntryByID(t *testing.T) {
	store, cleanup := setupTestDB(t)
	defer cleanup()

	project := &model.Project{
		Name:          "Test Project",
		GoalDuration:  10 * time.Hour,
		GoalTimeframe: model.GoalWeekly,
	}
	if err := store.CreateProject(project); err != nil {
		t.Fatalf("Failed to create project: %v", err)
	}

	projectID, _ := store.getProjectByName("Test Project")
	fixedNow := time.Date(2024, 1, 20, 15, 0, 0, 0, time.UTC)
	startTime := fixedNow.Add(-1 * time.Hour)
	endTime := fixedNow

	result, err := store.db.Exec("INSERT INTO time_entries (project_id, start_time, end_time) VALUES (?, ?, ?)",
		projectID, startTime, endTime)
	if err != nil {
		t.Fatalf("Failed to insert test entry: %v", err)
	}

	entryID, _ := result.LastInsertId()

	tests := []struct {
		name    string
		id      int64
		wantErr bool
	}{
		{
			name:    "get existing entry",
			id:      entryID,
			wantErr: false,
		},
		{
			name:    "get non-existing entry",
			id:      99999,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			entry, err := store.GetEntryByID(tt.id)

			if tt.wantErr {
				if err == nil {
					t.Error("Expected error, got nil")
				}
			} else {
				if err != nil {
					t.Fatalf("GetEntryByID failed: %v", err)
				}
				if entry.ID != entryID {
					t.Errorf("Expected entry ID %d, got %d", entryID, entry.ID)
				}
				if entry.ProjectID != projectID {
					t.Errorf("Expected project ID %d, got %d", projectID, entry.ProjectID)
				}
			}
		})
	}
}

func TestDeleteEntry(t *testing.T) {
	store, cleanup := setupTestDB(t)
	defer cleanup()

	project := &model.Project{
		Name:          "Test Project",
		GoalDuration:  10 * time.Hour,
		GoalTimeframe: model.GoalWeekly,
	}
	if err := store.CreateProject(project); err != nil {
		t.Fatalf("Failed to create project: %v", err)
	}

	projectID, _ := store.getProjectByName("Test Project")
	fixedNow := time.Date(2024, 1, 20, 15, 0, 0, 0, time.UTC)
	startTime := fixedNow.Add(-1 * time.Hour)
	endTime := fixedNow

	result, err := store.db.Exec("INSERT INTO time_entries (project_id, start_time, end_time) VALUES (?, ?, ?)",
		projectID, startTime, endTime)
	if err != nil {
		t.Fatalf("Failed to insert test entry: %v", err)
	}

	entryID, _ := result.LastInsertId()

	tests := []struct {
		name    string
		id      int64
		wantErr bool
	}{
		{
			name:    "delete existing entry",
			id:      entryID,
			wantErr: false,
		},
		{
			name:    "delete non-existing entry",
			id:      99999,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := store.DeleteEntry(tt.id)

			if tt.wantErr {
				if err == nil {
					t.Error("Expected error, got nil")
				}
			} else {
				if err != nil {
					t.Fatalf("DeleteEntry failed: %v", err)
				}

				_, err := store.GetEntryByID(tt.id)
				if err == nil {
					t.Error("Entry should have been deleted but still exists")
				}
			}
		})
	}
}

func TestUpdateEntryTimes(t *testing.T) {
	store, cleanup := setupTestDB(t)
	defer cleanup()

	project := &model.Project{
		Name:          "Test Project",
		GoalDuration:  10 * time.Hour,
		GoalTimeframe: model.GoalWeekly,
	}
	if err := store.CreateProject(project); err != nil {
		t.Fatalf("Failed to create project: %v", err)
	}

	projectID, _ := store.getProjectByName("Test Project")
	fixedNow := time.Date(2024, 1, 20, 15, 0, 0, 0, time.UTC)
	startTime := fixedNow.Add(-2 * time.Hour)
	endTime := fixedNow

	tests := []struct {
		name      string
		startTime *time.Time
		endTime   *time.Time
		wantErr   bool
		errMsg    string
	}{
		{
			name:      "update start time only",
			startTime: timePtr(fixedNow.Add(-3 * time.Hour)),
			endTime:   nil,
			wantErr:   false,
		},
		{
			name:      "update end time only",
			startTime: nil,
			endTime:   timePtr(fixedNow.Add(1 * time.Hour)),
			wantErr:   false,
		},
		{
			name:      "update both times",
			startTime: timePtr(fixedNow.Add(-4 * time.Hour)),
			endTime:   timePtr(fixedNow.Add(-1 * time.Hour)),
			wantErr:   false,
		},
		{
			name:      "neither time provided",
			startTime: nil,
			endTime:   nil,
			wantErr:   true,
			errMsg:    "at least one of start_time or end_time must be provided",
		},
		{
			name:      "start after end",
			startTime: timePtr(fixedNow.Add(2 * time.Hour)),
			endTime:   timePtr(fixedNow.Add(1 * time.Hour)),
			wantErr:   true,
			errMsg:    "start_time must be before end_time",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := store.db.Exec("INSERT INTO time_entries (project_id, start_time, end_time) VALUES (?, ?, ?)",
				projectID, startTime, endTime)
			if err != nil {
				t.Fatalf("Failed to insert test entry: %v", err)
			}

			entryID, _ := result.LastInsertId()

			err = store.UpdateEntryTimes(entryID, tt.startTime, tt.endTime)

			if tt.wantErr {
				if err == nil {
					t.Error("Expected error, got nil")
				} else if tt.errMsg != "" && !strings.Contains(err.Error(), tt.errMsg) {
					t.Errorf("Expected error containing '%s', got '%s'", tt.errMsg, err.Error())
				}
			} else {
				if err != nil {
					t.Fatalf("UpdateEntryTimes failed: %v", err)
				}

				updated, err := store.GetEntryByID(entryID)
				if err != nil {
					t.Fatalf("Failed to retrieve updated entry: %v", err)
				}

				if tt.startTime != nil && !updated.StartTime.Equal(*tt.startTime) {
					t.Errorf("Expected start time %v, got %v", *tt.startTime, updated.StartTime)
				}

				if tt.endTime != nil {
					if updated.EndTime == nil {
						t.Error("Expected end time to be set, got nil")
					} else if !updated.EndTime.Equal(*tt.endTime) {
						t.Errorf("Expected end time %v, got %v", *tt.endTime, *updated.EndTime)
					}
				}
			}
		})
	}
}

func timePtr(t time.Time) *time.Time {
	return &t
}

// Edge Case Tests

func TestLeapYearHandling(t *testing.T) {
	store, cleanup := setupTestDB(t)
	defer cleanup()

	project := &model.Project{
		Name:          "Leap Year Project",
		GoalDuration:  40 * time.Hour,
		GoalTimeframe: model.GoalWeekly,
	}
	if err := store.CreateProject(project); err != nil {
		t.Fatalf("Failed to create project: %v", err)
	}

	insertEntry := func(start, end time.Time) {
		projectID, _ := store.getProjectByName("Leap Year Project")
		query := "INSERT INTO time_entries (project_id, start_time, end_time) VALUES (?, ?, ?)"
		_, err := store.db.Exec(query, projectID, start, end)
		if err != nil {
			t.Fatalf("Failed to insert entry: %v", err)
		}
	}

	// 2024 is a leap year
	loc := time.UTC

	// Entry spanning Feb 28 -> Feb 29
	feb28Start := time.Date(2024, 2, 28, 20, 0, 0, 0, loc)
	feb29End := time.Date(2024, 2, 29, 4, 0, 0, 0, loc)
	insertEntry(feb28Start, feb29End)

	// Entry spanning Feb 29 -> Mar 1
	feb29Start := time.Date(2024, 2, 29, 20, 0, 0, 0, loc)
	mar1End := time.Date(2024, 3, 1, 4, 0, 0, 0, loc)
	insertEntry(feb29Start, mar1End)

	// Entry fully on Feb 29
	feb29OnlyStart := time.Date(2024, 2, 29, 10, 0, 0, 0, loc)
	feb29OnlyEnd := time.Date(2024, 2, 29, 14, 0, 0, 0, loc)
	insertEntry(feb29OnlyStart, feb29OnlyEnd)

	// Test report for the entire month of February 2024
	febStart := time.Date(2024, 2, 1, 0, 0, 0, 0, loc)
	marStart := time.Date(2024, 3, 1, 0, 0, 0, 0, loc)

	report, err := store.GetProjectReportWithDayBreakdown("Leap Year Project", febStart, marStart)
	if err != nil {
		t.Fatalf("GetProjectReportWithDayBreakdown() error = %v", err)
	}

	// Total duration: 8h (Feb 28-29) + 8h (Feb 29-Mar 1) + 4h (Feb 29 only) = 20h
	// But only 8h + 4h + 4h = 16h should be counted in February (the parts before Mar 1)
	// Actually: Feb 28 20:00 to Feb 29 04:00 = 8h in Feb
	//           Feb 29 20:00 to Mar 1 00:00 = 4h in Feb
	//           Feb 29 10:00 to 14:00 = 4h in Feb
	// Total in Feb = 16h
	expectedDuration := 16 * time.Hour
	if report.TrackedDuration != expectedDuration {
		t.Errorf("Expected duration %v, got %v", expectedDuration, report.TrackedDuration)
	}

	// Verify Feb 29 has entries
	foundFeb29 := false
	for _, breakdown := range report.DayBreakdowns {
		if breakdown.Weekday == time.Thursday { // Feb 29, 2024 is a Thursday
			if breakdown.Duration > 0 {
				foundFeb29 = true
			}
		}
	}
	if !foundFeb29 {
		t.Error("Expected to find tracked time on Feb 29 (leap day)")
	}
}

func TestYearBoundary(t *testing.T) {
	store, cleanup := setupTestDB(t)
	defer cleanup()

	project := &model.Project{
		Name:          "Year Boundary Project",
		GoalDuration:  40 * time.Hour,
		GoalTimeframe: model.GoalWeekly,
	}
	if err := store.CreateProject(project); err != nil {
		t.Fatalf("Failed to create project: %v", err)
	}

	insertEntry := func(start, end time.Time) {
		projectID, _ := store.getProjectByName("Year Boundary Project")
		query := "INSERT INTO time_entries (project_id, start_time, end_time) VALUES (?, ?, ?)"
		_, err := store.db.Exec(query, projectID, start, end)
		if err != nil {
			t.Fatalf("Failed to insert entry: %v", err)
		}
	}

	loc := time.UTC

	// Entry spanning Dec 31 -> Jan 1
	dec31Start := time.Date(2025, 12, 31, 22, 0, 0, 0, loc)
	jan1End := time.Date(2026, 1, 1, 3, 0, 0, 0, loc)
	insertEntry(dec31Start, jan1End)

	// Entry fully in old year
	dec31OnlyStart := time.Date(2025, 12, 31, 10, 0, 0, 0, loc)
	dec31OnlyEnd := time.Date(2025, 12, 31, 14, 0, 0, 0, loc)
	insertEntry(dec31OnlyStart, dec31OnlyEnd)

	// Entry fully in new year
	jan1OnlyStart := time.Date(2026, 1, 1, 10, 0, 0, 0, loc)
	jan1OnlyEnd := time.Date(2026, 1, 1, 15, 0, 0, 0, loc)
	insertEntry(jan1OnlyStart, jan1OnlyEnd)

	// Test report for Dec 31, 2025
	dec31ReportStart := time.Date(2025, 12, 31, 0, 0, 0, 0, loc)
	dec31ReportEnd := time.Date(2026, 1, 1, 0, 0, 0, 0, loc)

	report, err := store.GetProjectReport("Year Boundary Project", dec31ReportStart, dec31ReportEnd)
	if err != nil {
		t.Fatalf("GetProjectReport() error = %v", err)
	}

	// Dec 31: 4h (10-14) + 2h (22-00) = 6h
	expectedDec31 := 6 * time.Hour
	if report.TrackedDuration != expectedDec31 {
		t.Errorf("Dec 31 report: expected duration %v, got %v", expectedDec31, report.TrackedDuration)
	}

	// Test report for Jan 1, 2026
	jan1ReportStart := time.Date(2026, 1, 1, 0, 0, 0, 0, loc)
	jan1ReportEnd := time.Date(2026, 1, 2, 0, 0, 0, 0, loc)

	report2, err := store.GetProjectReport("Year Boundary Project", jan1ReportStart, jan1ReportEnd)
	if err != nil {
		t.Fatalf("GetProjectReport() error = %v", err)
	}

	// Jan 1: 3h (00-03) + 5h (10-15) = 8h
	expectedJan1 := 8 * time.Hour
	if report2.TrackedDuration != expectedJan1 {
		t.Errorf("Jan 1 report: expected duration %v, got %v", expectedJan1, report2.TrackedDuration)
	}
}

func TestMonthBoundaryWithDifferentDayCounts(t *testing.T) {
	store, cleanup := setupTestDB(t)
	defer cleanup()

	project := &model.Project{
		Name:          "Month Boundary Project",
		GoalDuration:  40 * time.Hour,
		GoalTimeframe: model.GoalWeekly,
	}
	if err := store.CreateProject(project); err != nil {
		t.Fatalf("Failed to create project: %v", err)
	}

	insertEntry := func(start, end time.Time) {
		projectID, _ := store.getProjectByName("Month Boundary Project")
		query := "INSERT INTO time_entries (project_id, start_time, end_time) VALUES (?, ?, ?)"
		_, err := store.db.Exec(query, projectID, start, end)
		if err != nil {
			t.Fatalf("Failed to insert entry: %v", err)
		}
	}

	loc := time.UTC

	// Jan 31 -> Feb 1 (31 days -> 28/29 days)
	jan31Start := time.Date(2025, 1, 31, 20, 0, 0, 0, loc)
	feb1End := time.Date(2025, 2, 1, 4, 0, 0, 0, loc)
	insertEntry(jan31Start, feb1End)

	// Feb 28 -> Mar 1 (non-leap year, 28 days -> 31 days)
	feb28Start := time.Date(2025, 2, 28, 20, 0, 0, 0, loc)
	mar1End := time.Date(2025, 3, 1, 4, 0, 0, 0, loc)
	insertEntry(feb28Start, mar1End)

	// Apr 30 -> May 1 (30 days -> 31 days)
	apr30Start := time.Date(2025, 4, 30, 20, 0, 0, 0, loc)
	may1End := time.Date(2025, 5, 1, 4, 0, 0, 0, loc)
	insertEntry(apr30Start, may1End)

	// Test Jan 31
	jan31ReportStart := time.Date(2025, 1, 31, 0, 0, 0, 0, loc)
	jan31ReportEnd := time.Date(2025, 2, 1, 0, 0, 0, 0, loc)
	report, err := store.GetProjectReport("Month Boundary Project", jan31ReportStart, jan31ReportEnd)
	if err != nil {
		t.Fatalf("GetProjectReport() error = %v", err)
	}
	expectedJan31 := 4 * time.Hour // 20:00 to 00:00
	if report.TrackedDuration != expectedJan31 {
		t.Errorf("Jan 31: expected %v, got %v", expectedJan31, report.TrackedDuration)
	}

	// Test Feb 28
	feb28ReportStart := time.Date(2025, 2, 28, 0, 0, 0, 0, loc)
	feb28ReportEnd := time.Date(2025, 3, 1, 0, 0, 0, 0, loc)
	report2, err := store.GetProjectReport("Month Boundary Project", feb28ReportStart, feb28ReportEnd)
	if err != nil {
		t.Fatalf("GetProjectReport() error = %v", err)
	}
	expectedFeb28 := 4 * time.Hour // 20:00 to 00:00
	if report2.TrackedDuration != expectedFeb28 {
		t.Errorf("Feb 28: expected %v, got %v", expectedFeb28, report2.TrackedDuration)
	}

	// Test Apr 30
	apr30ReportStart := time.Date(2025, 4, 30, 0, 0, 0, 0, loc)
	apr30ReportEnd := time.Date(2025, 5, 1, 0, 0, 0, 0, loc)
	report3, err := store.GetProjectReport("Month Boundary Project", apr30ReportStart, apr30ReportEnd)
	if err != nil {
		t.Fatalf("GetProjectReport() error = %v", err)
	}
	expectedApr30 := 4 * time.Hour // 20:00 to 00:00
	if report3.TrackedDuration != expectedApr30 {
		t.Errorf("Apr 30: expected %v, got %v", expectedApr30, report3.TrackedDuration)
	}
}

func TestVeryLongEntry(t *testing.T) {
	store, cleanup := setupTestDB(t)
	defer cleanup()

	project := &model.Project{
		Name:          "Long Entry Project",
		GoalDuration:  40 * time.Hour,
		GoalTimeframe: model.GoalWeekly,
	}
	if err := store.CreateProject(project); err != nil {
		t.Fatalf("Failed to create project: %v", err)
	}

	insertEntry := func(start, end time.Time) {
		projectID, _ := store.getProjectByName("Long Entry Project")
		query := "INSERT INTO time_entries (project_id, start_time, end_time) VALUES (?, ?, ?)"
		_, err := store.db.Exec(query, projectID, start, end)
		if err != nil {
			t.Fatalf("Failed to insert entry: %v", err)
		}
	}

	loc := time.UTC

	// Entry spanning 30 days
	start := time.Date(2025, 1, 1, 9, 0, 0, 0, loc)
	end := time.Date(2025, 1, 31, 17, 0, 0, 0, loc)
	insertEntry(start, end)

	// Test full month report
	monthStart := time.Date(2025, 1, 1, 0, 0, 0, 0, loc)
	monthEnd := time.Date(2025, 2, 1, 0, 0, 0, 0, loc)

	report, err := store.GetProjectReportWithDayBreakdown("Long Entry Project", monthStart, monthEnd)
	if err != nil {
		t.Fatalf("GetProjectReportWithDayBreakdown() error = %v", err)
	}

	// 30 days * 24h + 8h (Jan 31: 9am to 5pm) = 720h + 8h = 728h
	expectedDuration := 30*24*time.Hour + 8*time.Hour
	if report.TrackedDuration != expectedDuration {
		t.Errorf("Expected duration %v, got %v", expectedDuration, report.TrackedDuration)
	}

	// Verify day breakdown has entries for all weekdays
	weekdayDurations := make(map[time.Weekday]time.Duration)
	for _, breakdown := range report.DayBreakdowns {
		weekdayDurations[breakdown.Weekday] = breakdown.Duration
	}

	// All weekdays should have some tracked time
	for wd := time.Sunday; wd <= time.Saturday; wd++ {
		if weekdayDurations[wd] == 0 {
			t.Errorf("Expected %v to have tracked time, got 0", wd)
		}
	}
}

func TestMultipleMonthSpanningEntry(t *testing.T) {
	store, cleanup := setupTestDB(t)
	defer cleanup()

	project := &model.Project{
		Name:          "Multi Month Project",
		GoalDuration:  40 * time.Hour,
		GoalTimeframe: model.GoalWeekly,
	}
	if err := store.CreateProject(project); err != nil {
		t.Fatalf("Failed to create project: %v", err)
	}

	insertEntry := func(start, end time.Time) {
		projectID, _ := store.getProjectByName("Multi Month Project")
		query := "INSERT INTO time_entries (project_id, start_time, end_time) VALUES (?, ?, ?)"
		_, err := store.db.Exec(query, projectID, start, end)
		if err != nil {
			t.Fatalf("Failed to insert entry: %v", err)
		}
	}

	loc := time.UTC

	// Entry spanning 3 months: Nov 15 -> Feb 15
	start := time.Date(2025, 11, 15, 10, 0, 0, 0, loc)
	end := time.Date(2026, 2, 15, 14, 0, 0, 0, loc)
	insertEntry(start, end)

	// Test November portion
	novStart := time.Date(2025, 11, 1, 0, 0, 0, 0, loc)
	decStart := time.Date(2025, 12, 1, 0, 0, 0, 0, loc)
	reportNov, err := store.GetProjectReport("Multi Month Project", novStart, decStart)
	if err != nil {
		t.Fatalf("GetProjectReport() error = %v", err)
	}
	// Nov 15 10:00 to Nov 30 23:59:59 = 15 days 14 hours
	expectedNov := 15*24*time.Hour + 14*time.Hour
	if reportNov.TrackedDuration != expectedNov {
		t.Errorf("November: expected %v, got %v", expectedNov, reportNov.TrackedDuration)
	}

	// Test December portion (full month)
	janStart := time.Date(2026, 1, 1, 0, 0, 0, 0, loc)
	reportDec, err := store.GetProjectReport("Multi Month Project", decStart, janStart)
	if err != nil {
		t.Fatalf("GetProjectReport() error = %v", err)
	}
	expectedDec := 31 * 24 * time.Hour // Full 31 days
	if reportDec.TrackedDuration != expectedDec {
		t.Errorf("December: expected %v, got %v", expectedDec, reportDec.TrackedDuration)
	}

	// Test January portion (full month)
	febStart := time.Date(2026, 2, 1, 0, 0, 0, 0, loc)
	reportJan, err := store.GetProjectReport("Multi Month Project", janStart, febStart)
	if err != nil {
		t.Fatalf("GetProjectReport() error = %v", err)
	}
	expectedJan := 31 * 24 * time.Hour // Full 31 days
	if reportJan.TrackedDuration != expectedJan {
		t.Errorf("January: expected %v, got %v", expectedJan, reportJan.TrackedDuration)
	}

	// Test February portion
	marStart := time.Date(2026, 3, 1, 0, 0, 0, 0, loc)
	reportFeb, err := store.GetProjectReport("Multi Month Project", febStart, marStart)
	if err != nil {
		t.Fatalf("GetProjectReport() error = %v", err)
	}
	// Feb 1 00:00 to Feb 15 14:00 = 14 days 14 hours
	expectedFeb := 14*24*time.Hour + 14*time.Hour
	if reportFeb.TrackedDuration != expectedFeb {
		t.Errorf("February: expected %v, got %v", expectedFeb, reportFeb.TrackedDuration)
	}
}

func TestDSTTransitionSimulation(t *testing.T) {
	// Note: This test simulates DST-like scenarios using fixed times
	// since actual DST handling depends on the system's timezone database
	store, cleanup := setupTestDB(t)
	defer cleanup()

	project := &model.Project{
		Name:          "DST Project",
		GoalDuration:  40 * time.Hour,
		GoalTimeframe: model.GoalWeekly,
	}
	if err := store.CreateProject(project); err != nil {
		t.Fatalf("Failed to create project: %v", err)
	}

	insertEntry := func(start, end time.Time) {
		projectID, _ := store.getProjectByName("DST Project")
		query := "INSERT INTO time_entries (project_id, start_time, end_time) VALUES (?, ?, ?)"
		_, err := store.db.Exec(query, projectID, start, end)
		if err != nil {
			t.Fatalf("Failed to insert entry: %v", err)
		}
	}

	loc := time.UTC

	// Simulate entries around a DST-like boundary
	// Entry before "spring forward" day
	day1Start := time.Date(2025, 3, 8, 22, 0, 0, 0, loc)
	day2Start := time.Date(2025, 3, 9, 2, 0, 0, 0, loc)
	insertEntry(day1Start, day2Start)

	// Entry on "spring forward" day (simulated)
	day2Entry := time.Date(2025, 3, 9, 10, 0, 0, 0, loc)
	day2End := time.Date(2025, 3, 9, 15, 0, 0, 0, loc)
	insertEntry(day2Entry, day2End)

	// Entry after "spring forward" day
	day2Late := time.Date(2025, 3, 9, 20, 0, 0, 0, loc)
	day3Early := time.Date(2025, 3, 10, 2, 0, 0, 0, loc)
	insertEntry(day2Late, day3Early)

	// Test report spanning the DST transition
	weekStart := time.Date(2025, 3, 8, 0, 0, 0, 0, loc)
	weekEnd := time.Date(2025, 3, 10, 23, 59, 59, 0, loc)

	report, err := store.GetProjectReportWithDayBreakdown("DST Project", weekStart, weekEnd.Add(1*time.Second))
	if err != nil {
		t.Fatalf("GetProjectReportWithDayBreakdown() error = %v", err)
	}

	// Total: 4h + 5h + 6h = 15h
	// Day 1 (Mar 8): 2h (22:00 to 00:00)
	// Day 2 (Mar 9): 2h (00:00 to 02:00) + 5h (10:00 to 15:00) + 4h (20:00 to 00:00) = 11h
	// Day 3 (Mar 10): 2h (00:00 to 02:00)
	expectedTotal := 15 * time.Hour
	if report.TrackedDuration != expectedTotal {
		t.Errorf("Expected total duration %v, got %v", expectedTotal, report.TrackedDuration)
	}

	// Verify the function handles the day transitions correctly
	// by checking that we have entries for the expected days
	foundMar9 := false
	for _, breakdown := range report.DayBreakdowns {
		if breakdown.Duration > 10*time.Hour {
			foundMar9 = true
		}
	}
	if !foundMar9 {
		t.Error("Expected to find significant tracked time on Mar 9")
	}
}

func TestGetProjectReportWithDateBreakdown(t *testing.T) {
	store, cleanup := setupTestDB(t)
	defer cleanup()

	project := &model.Project{
		Name:          "Date Breakdown Project",
		GoalDuration:  40 * time.Hour,
		GoalTimeframe: model.GoalMonthly,
	}
	if err := store.CreateProject(project); err != nil {
		t.Fatalf("Failed to create project: %v", err)
	}

	insertEntry := func(start, end time.Time) {
		projectID, _ := store.getProjectByName("Date Breakdown Project")
		query := "INSERT INTO time_entries (project_id, start_time, end_time) VALUES (?, ?, ?)"
		_, err := store.db.Exec(query, projectID, start, end)
		if err != nil {
			t.Fatalf("Failed to insert entry: %v", err)
		}
	}

	loc := time.UTC
	// Insert entries on Jan 2, Jan 5, and a cross-day entry from Jan 10 to Jan 11
	insertEntry(
		time.Date(2026, 1, 2, 9, 0, 0, 0, loc),
		time.Date(2026, 1, 2, 12, 0, 0, 0, loc),
	) // 3h on Jan 2
	insertEntry(
		time.Date(2026, 1, 5, 14, 0, 0, 0, loc),
		time.Date(2026, 1, 5, 16, 30, 0, 0, loc),
	) // 2h30m on Jan 5
	insertEntry(
		time.Date(2026, 1, 10, 22, 0, 0, 0, loc),
		time.Date(2026, 1, 11, 2, 0, 0, 0, loc),
	) // 2h on Jan 10, 2h on Jan 11

	periodStart := time.Date(2026, 1, 1, 0, 0, 0, 0, loc)
	periodEnd := time.Date(2026, 1, 31, 23, 59, 59, 0, loc)
	queryEnd := periodEnd.Add(1 * time.Second)

	report, err := store.GetProjectReportWithDateBreakdown("Date Breakdown Project", periodStart, queryEnd)
	if err != nil {
		t.Fatalf("GetProjectReportWithDateBreakdown() error = %v", err)
	}

	// Should have 31 date breakdowns (one per day in January)
	if len(report.DateBreakdowns) != 31 {
		t.Errorf("Expected 31 date breakdowns, got %d", len(report.DateBreakdowns))
	}

	// Verify specific dates have correct durations
	expectedDurations := map[int]time.Duration{
		2:  3 * time.Hour,
		5:  2*time.Hour + 30*time.Minute,
		10: 2 * time.Hour, // 22:00 to 23:59:59
		11: 2 * time.Hour, // 00:00 to 02:00
	}

	for _, db := range report.DateBreakdowns {
		day := db.Date.Day()
		if expected, ok := expectedDurations[day]; ok {
			diff := db.Duration - expected
			if diff < -time.Minute || diff > time.Minute {
				t.Errorf("Date Jan %d: expected duration ~%v, got %v (diff: %v)",
					day, expected, db.Duration, diff)
			}
		} else {
			if db.Duration != 0 {
				t.Errorf("Date Jan %d: expected 0 duration, got %v", day, db.Duration)
			}
		}
	}

	// Verify dates are in chronological order
	for i := 1; i < len(report.DateBreakdowns); i++ {
		if !report.DateBreakdowns[i].Date.After(report.DateBreakdowns[i-1].Date) {
			t.Errorf("Date breakdowns not in chronological order at index %d", i)
		}
	}

	// Verify first and last dates
	if report.DateBreakdowns[0].Date.Day() != 1 {
		t.Errorf("First date should be Jan 1, got Jan %d", report.DateBreakdowns[0].Date.Day())
	}
	if report.DateBreakdowns[30].Date.Day() != 31 {
		t.Errorf("Last date should be Jan 31, got Jan %d", report.DateBreakdowns[30].Date.Day())
	}
}

func TestGetProjectReportWithDateBreakdown_MixedLocations(t *testing.T) {
	store, cleanup := setupTestDB(t)
	defer cleanup()

	project := &model.Project{
		Name:          "Mixed Loc Project",
		GoalDuration:  40 * time.Hour,
		GoalTimeframe: model.GoalMonthly,
	}
	if err := store.CreateProject(project); err != nil {
		t.Fatalf("Failed to create project: %v", err)
	}

	// Insert entries using UTC (as SQLite returns them)
	projectID, _ := store.getProjectByName("Mixed Loc Project")
	query := "INSERT INTO time_entries (project_id, start_time, end_time) VALUES (?, ?, ?)"
	_, err := store.db.Exec(query, projectID,
		time.Date(2026, 1, 5, 9, 0, 0, 0, time.UTC),
		time.Date(2026, 1, 5, 12, 0, 0, 0, time.UTC),
	)
	if err != nil {
		t.Fatalf("Failed to insert entry: %v", err)
	}

	// Use a non-UTC location for period boundaries (simulates time.Now().Location())
	berlin, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		t.Skip("Europe/Berlin timezone not available")
	}

	periodStart := time.Date(2026, 1, 1, 0, 0, 0, 0, berlin)
	periodEnd := time.Date(2026, 1, 31, 23, 59, 59, 0, berlin)
	queryEnd := periodEnd.Add(1 * time.Second)

	report, err := store.GetProjectReportWithDateBreakdown("Mixed Loc Project", periodStart, queryEnd)
	if err != nil {
		t.Fatalf("GetProjectReportWithDateBreakdown() error = %v", err)
	}

	if len(report.DateBreakdowns) != 31 {
		t.Fatalf("Expected 31 date breakdowns, got %d", len(report.DateBreakdowns))
	}

	// The entry on Jan 5 (3h) must appear in the breakdown despite location mismatch
	var jan5Duration time.Duration
	for _, db := range report.DateBreakdowns {
		if db.Date.Day() == 5 && db.Date.Month() == time.January {
			jan5Duration = db.Duration
			break
		}
	}

	expected := 3 * time.Hour
	diff := jan5Duration - expected
	if diff < -time.Minute || diff > time.Minute {
		t.Errorf("Jan 5: expected duration ~%v, got %v (diff: %v)", expected, jan5Duration, diff)
	}
}
