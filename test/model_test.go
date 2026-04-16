package app_test

import (
	"testing"

	"github.com/javierdemarco/keygo/internal/app"
)

// TestNewModel tests the model constructor.
// Verifies that NewModel properly initializes all fields with correct default values.
func TestNewModel(t *testing.T) {
	apps := []app.AppGroup{
		{Name: "vim", Shortcuts: []app.Shortcut{{Keys: "j", Action: "down"}}},
		{Name: "emacs", Shortcuts: []app.Shortcut{{Keys: "C-n", Action: "next"}}},
	}

	m := app.NewModel(apps)

	// Apps should be set to the provided value
	if len(m.Apps) != len(apps) {
		t.Errorf("expected Apps length to be %d, got %d", len(apps), len(m.Apps))
	}
	// AppIndex should default to 0 (first app selected)
	if m.AppIndex != 0 {
		t.Errorf("expected AppIndex to be 0, got %d", m.AppIndex)
	}
	// InApp should be false (browsing apps, not shortcuts)
	if m.InApp {
		t.Error("expected InApp to be false")
	}
	// AllRows should be nil (not browsing shortcuts yet)
	if m.AllRows != nil {
		t.Error("expected AllRows to be nil")
	}
	// Filtered should be nil (no search query)
	if m.Filtered != nil {
		t.Error("expected Filtered to be nil")
	}
	// Cursor should default to 0
	if m.Cursor != 0 {
		t.Errorf("expected Cursor to be 0, got %d", m.Cursor)
	}
	// Input should be empty (no search query)
	if m.Input != "" {
		t.Errorf("expected Input to be empty, got %q", m.Input)
	}
}
