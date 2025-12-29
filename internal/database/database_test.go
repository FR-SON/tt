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

func stringPtr(s string) *string {
	return &s
}

func durationPtr(d time.Duration) *time.Duration {
	return &d
}
