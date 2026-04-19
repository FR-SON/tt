package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/fr-son/tt/internal/database"
	"github.com/fr-son/tt/internal/model"
)

func setupTestStore(t *testing.T) (*database.Store, func()) {
	t.Helper()

	tmpDir, err := os.MkdirTemp("", "tt_test_*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}

	dbPath := filepath.Join(tmpDir, ".tt.db")
	testStore, err := database.NewStore(dbPath)
	if err != nil {
		os.RemoveAll(tmpDir)
		t.Fatalf("Failed to create test store: %v", err)
	}

	if err := testStore.Init(); err != nil {
		os.RemoveAll(tmpDir)
		t.Fatalf("Failed to initialize test store: %v", err)
	}

	cleanup := func() {
		if testStore != nil {
			testStore.Close()
		}
		os.RemoveAll(tmpDir)
	}

	return testStore, cleanup
}

// Test project commands through the store layer
func TestProjectCommands(t *testing.T) {
	testStore, cleanup := setupTestStore(t)
	defer cleanup()

	// Test: Add project with target
	err := testStore.CreateProject(&model.Project{
		Name:          "Test Project",
		GoalDuration:  40 * time.Hour,
		GoalTimeframe: model.GoalWeekly,
	})
	if err != nil {
		t.Errorf("Failed to create project: %v", err)
	}

	// Test: Add project without target
	err = testStore.CreateProject(&model.Project{
		Name:          "Another Project",
		GoalDuration:  0,
		GoalTimeframe: model.GoalWeekly,
	})
	if err != nil {
		t.Errorf("Failed to create project without target: %v", err)
	}

	// Test: List projects
	projects, err := testStore.GetAllProjects()
	if err != nil {
		t.Fatalf("Failed to get projects: %v", err)
	}
	if len(projects) != 2 {
		t.Errorf("Expected 2 projects, got %d", len(projects))
	}

	// Test: Edit project name
	newName := "Updated Project"
	err = testStore.UpdateProject("Test Project", &newName, nil, nil)
	if err != nil {
		t.Errorf("Failed to update project name: %v", err)
	}

	// Test: Edit project target
	newTarget := 35 * time.Hour
	err = testStore.UpdateProject("Updated Project", nil, &newTarget, nil)
	if err != nil {
		t.Errorf("Failed to update project target: %v", err)
	}

	// Test: Verify update
	projects, err = testStore.GetAllProjects()
	if err != nil {
		t.Fatalf("Failed to get projects after update: %v", err)
	}
	found := false
	for _, p := range projects {
		if p.Name == "Updated Project" && p.GoalDuration == 35*time.Hour {
			found = true
			break
		}
	}
	if !found {
		t.Error("Project not updated correctly")
	}

	// Test: Delete project
	err = testStore.DeleteProject("Another Project")
	if err != nil {
		t.Errorf("Failed to delete project: %v", err)
	}

	projects, err = testStore.GetAllProjects()
	if err != nil {
		t.Fatalf("Failed to get projects after delete: %v", err)
	}
	if len(projects) != 1 {
		t.Errorf("Expected 1 project after delete, got %d", len(projects))
	}
}

func TestTimeTrackingCommands(t *testing.T) {
	testStore, cleanup := setupTestStore(t)
	defer cleanup()

	// Setup: Create a project
	err := testStore.CreateProject(&model.Project{
		Name:          "Tracking Project",
		GoalDuration:  40 * time.Hour,
		GoalTimeframe: model.GoalWeekly,
	})
	if err != nil {
		t.Fatalf("Failed to create project: %v", err)
	}

	// Test: Start tracking
	err = testStore.StartEntry("Tracking Project")
	if err != nil {
		t.Errorf("Failed to start tracking: %v", err)
	}

	// Test: Get active entries
	entries, err := testStore.GetActiveEntries()
	if err != nil {
		t.Fatalf("Failed to get active entries: %v", err)
	}
	if len(entries) != 1 {
		t.Errorf("Expected 1 active entry, got %d", len(entries))
	}
	if len(entries) > 0 && entries[0].ProjectName != "Tracking Project" {
		t.Errorf("Expected project 'Tracking Project', got '%s'", entries[0].ProjectName)
	}

	// Test: Start duplicate (should fail)
	err = testStore.StartEntry("Tracking Project")
	if err == nil {
		t.Error("Expected error when starting duplicate tracking")
	}

	// Test: Stop tracking
	entry, err := testStore.StopEntry("Tracking Project")
	if err != nil {
		t.Errorf("Failed to stop tracking: %v", err)
	}
	if entry == nil {
		t.Error("Expected entry to be returned")
	}
	if entry != nil && entry.EndTime == nil {
		t.Error("Expected EndTime to be set")
	}

	// Test: No active entries after stop
	entries, err = testStore.GetActiveEntries()
	if err != nil {
		t.Fatalf("Failed to get active entries after stop: %v", err)
	}
	if len(entries) != 0 {
		t.Errorf("Expected 0 active entries after stop, got %d", len(entries))
	}

	// Test: Stop non-active (should fail)
	_, err = testStore.StopEntry("Tracking Project")
	if err == nil {
		t.Error("Expected error when stopping non-active tracking")
	}
}

func TestErrorCases(t *testing.T) {
	testStore, cleanup := setupTestStore(t)
	defer cleanup()

	// Test: Start tracking for non-existent project
	err := testStore.StartEntry("Does Not Exist")
	if err == nil {
		t.Error("Expected error when starting tracking for non-existent project")
	}

	// Test: Stop tracking for non-existent project
	_, err = testStore.StopEntry("Does Not Exist")
	if err == nil {
		t.Error("Expected error when stopping tracking for non-existent project")
	}

	// Test: Delete non-existent project
	err = testStore.DeleteProject("Does Not Exist")
	if err == nil {
		t.Error("Expected error when deleting non-existent project")
	}

	// Test: Update non-existent project
	newName := "New Name"
	err = testStore.UpdateProject("Does Not Exist", &newName, nil, nil)
	if err == nil {
		t.Error("Expected error when updating non-existent project")
	}

	// Test: Create duplicate project
	err = testStore.CreateProject(&model.Project{
		Name:          "Duplicate Test",
		GoalDuration:  40 * time.Hour,
		GoalTimeframe: model.GoalWeekly,
	})
	if err != nil {
		t.Fatalf("Failed to create first project: %v", err)
	}

	err = testStore.CreateProject(&model.Project{
		Name:          "Duplicate Test",
		GoalDuration:  20 * time.Hour,
		GoalTimeframe: model.GoalWeekly,
	})
	if err == nil {
		t.Error("Expected error when creating duplicate project")
	}
}

func TestCascadeDeleteWithEntries(t *testing.T) {
	testStore, cleanup := setupTestStore(t)
	defer cleanup()

	// Create project
	err := testStore.CreateProject(&model.Project{
		Name:          "Delete Me",
		GoalDuration:  40 * time.Hour,
		GoalTimeframe: model.GoalWeekly,
	})
	if err != nil {
		t.Fatalf("Failed to create project: %v", err)
	}

	// Create entries
	err = testStore.StartEntry("Delete Me")
	if err != nil {
		t.Fatalf("Failed to start entry: %v", err)
	}

	_, err = testStore.StopEntry("Delete Me")
	if err != nil {
		t.Fatalf("Failed to stop entry: %v", err)
	}

	err = testStore.StartEntry("Delete Me")
	if err != nil {
		t.Fatalf("Failed to start second entry: %v", err)
	}

	// Count entries
	count, err := testStore.CountEntriesForProject("Delete Me")
	if err != nil {
		t.Fatalf("Failed to count entries: %v", err)
	}
	if count != 2 {
		t.Errorf("Expected 2 entries, got %d", count)
	}

	// Delete project (should cascade delete entries)
	err = testStore.DeleteProject("Delete Me")
	if err != nil {
		t.Errorf("Failed to delete project: %v", err)
	}

	// Verify project is gone
	projects, err := testStore.GetAllProjects()
	if err != nil {
		t.Fatalf("Failed to get projects: %v", err)
	}
	if len(projects) != 0 {
		t.Errorf("Expected 0 projects after delete, got %d", len(projects))
	}
}

func TestReportCommand(t *testing.T) {
	testStore, cleanup := setupTestStore(t)
	defer cleanup()

	// Create project
	err := testStore.CreateProject(&model.Project{
		Name:          "Report Project",
		GoalDuration:  40 * time.Hour,
		GoalTimeframe: model.GoalWeekly,
	})
	if err != nil {
		t.Fatalf("Failed to create project: %v", err)
	}

	// Start and stop an entry to create a non-zero duration
	err = testStore.StartEntry("Report Project")
	if err != nil {
		t.Fatalf("Failed to start entry: %v", err)
	}
	_, err = testStore.StopEntry("Report Project")
	if err != nil {
		t.Fatalf("Failed to stop entry: %v", err)
	}

	// Get report for current week (default)
	start, end := getWeekBounds(time.Now())

	report, err := testStore.GetProjectReport("Report Project", start, end)
	if err != nil {
		t.Fatalf("Failed to get report: %v", err)
	}

	if report.ProjectName != "Report Project" {
		t.Errorf("Expected project 'Report Project', got '%s'", report.ProjectName)
	}
	if report.TrackedDuration == 0 {
		t.Error("Expected tracked duration > 0")
	}
}

func TestVersionCommand(t *testing.T) {
	cmd := newVersionCmd()
	if err := cmd.Execute(); err != nil {
		t.Errorf("version command returned unexpected error: %v", err)
	}
}

func TestReportRequiresProject(t *testing.T) {
	cmd := newReportCmd()
	err := cmd.Execute()
	if err == nil {
		t.Error("report command without --project should return error")
	}
	if err != nil && !strings.Contains(err.Error(), "project name is required") {
		t.Errorf("expected 'project name is required' error, got: %v", err)
	}
}
