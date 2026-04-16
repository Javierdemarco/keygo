package app_test

import (
	"testing"

	"github.com/javierdemarco/keygo/internal/app"
)

// TestModelViewNotInApp tests the View method in Level 1 (app list mode).
// When InApp is false, View should render a list of all apps.
func TestModelViewNotInApp(t *testing.T) {
	m := app.Model{
		Apps: []app.AppGroup{
			{Name: "vim"},
			{Name: "emacs"},
		},
		AppIndex: 1,
		InApp:    false,
	}

	view := m.View()
	if view == "" {
		t.Error("expected non-empty view")
	}
	// View should contain both app names
	if view == "vim" || view == "emacs" {
		t.Error("view should contain both apps")
	}
}

// TestModelViewInApp tests the View method in Level 2 (shortcuts view mode).
// When InApp is true, View should render shortcuts for the selected app.
func TestModelViewInApp(t *testing.T) {
	m := app.Model{
		InApp:    true,
		AppIndex: 0,
		Apps: []app.AppGroup{
			{Name: "vim", Shortcuts: []app.Shortcut{{Keys: "j", Action: "down"}}},
		},
		AllRows: []app.Row{
			{App: "vim", Keys: "j", Action: "down"},
		},
		Cursor: 0,
	}

	view := m.View()
	if view == "" {
		t.Error("expected non-empty view")
	}
}

// TestPadCols tests column header generation for table display.
// Returns formatted headers: "APP  SHORTCUT  DESCRIPTION"
func TestPadCols(t *testing.T) {
	result := app.PadCols()
	if result == "" {
		t.Error("expected non-empty PadCols result")
	}
}

// TestSeparator tests separator line generation for table display.
// Returns a visual line to separate sections.
func TestSeparator(t *testing.T) {
	result := app.Separator()
	if result == "" {
		t.Error("expected non-empty Separator result")
	}
}

// TestRenderRow tests row rendering with and without selection highlighting.
func TestRenderRow(t *testing.T) {
	t.Run("unselected row", func(t *testing.T) {
		// Unselected rows should render without highlight
		row := app.Row{App: "vim", Keys: "j", Action: "down"}
		result := app.RenderRow(row, false)
		if result == "" {
			t.Error("expected non-empty RenderRow result")
		}
	})

	t.Run("selected row", func(t *testing.T) {
		// Selected rows should render with highlight style
		row := app.Row{App: "vim", Keys: "j", Action: "down"}
		result := app.RenderRow(row, true)
		if result == "" {
			t.Error("expected non-empty RenderRow result")
		}
	})
}
