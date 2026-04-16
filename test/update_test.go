package app_test

import (
	"testing"

	"github.com/javierdemarco/keygo/internal/app"

	tea "github.com/charmbracelet/bubbletea"
)

// TestModelInit tests the Init method of the Bubble Tea Model interface.
// Init is called once when the program starts and should return nil (no background tasks).
func TestModelInit(t *testing.T) {
	m := app.Model{}
	cmd := m.Init()
	if cmd != nil {
		t.Error("Init should return nil cmd")
	}
}

// TestModelUpdateCtrlC tests Ctrl+C key handling.
// Ctrl+C should quit the application when not in app mode,
// or exit app mode and reset cursor when viewing shortcuts.
func TestModelUpdateCtrlC(t *testing.T) {
	t.Run("ctrl+c quits when not in app", func(t *testing.T) {
		// When browsing apps (Level 1), Ctrl+C should quit the program
		m := app.Model{InApp: false}
		newModel, cmd := m.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
		if cmd == nil {
			t.Error("expected non-nil cmd for quit")
		}
		if newModel.(app.Model).InApp {
			t.Error("expected InApp to remain false")
		}
	})

	t.Run("ctrl+c exits app mode", func(t *testing.T) {
		// When viewing shortcuts (Level 2), Ctrl+C should exit back to apps
		m := app.Model{
			InApp:    true,
			Cursor:   5,
			Apps:     []app.AppGroup{{Name: "vim"}},
			AppIndex: 0,
		}
		newModel, cmd := m.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
		if cmd != nil {
			t.Error("expected nil cmd when exiting app mode")
		}
		nm := newModel.(app.Model)
		if nm.InApp {
			t.Error("expected InApp to be false")
		}
		if nm.Cursor != 0 {
			t.Error("expected Cursor to be reset to 0")
		}
	})
}

// TestModelUpdateEsc tests Escape key handling.
// Escape should quit when not in app mode, or exit app mode when viewing shortcuts.
func TestModelUpdateEsc(t *testing.T) {
	t.Run("esc quits when not in app", func(t *testing.T) {
		m := app.Model{InApp: false}
		_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEsc})
		if cmd == nil {
			t.Error("expected non-nil cmd for quit")
		}
	})

	t.Run("esc exits app mode", func(t *testing.T) {
		m := app.Model{InApp: true, Cursor: 5}
		newModel, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEsc})
		if cmd != nil {
			t.Error("expected nil cmd when exiting app mode")
		}
		nm := newModel.(app.Model)
		if nm.InApp {
			t.Error("expected InApp to be false")
		}
		if nm.Cursor != 0 {
			t.Error("expected Cursor to be reset to 0")
		}
	})
}

// TestModelUpdateUp tests up arrow key navigation.
// Navigate through apps (Level 1) or shortcuts (Level 2) using up arrow.
func TestModelUpdateUp(t *testing.T) {
	t.Run("up decreases app index", func(t *testing.T) {
		// In app list (Level 1), up should decrease AppIndex
		m := app.Model{
			InApp:    false,
			Apps:     []app.AppGroup{{Name: "a"}, {Name: "b"}},
			AppIndex: 1,
		}
		newModel, _ := m.Update(tea.KeyMsg{Type: tea.KeyUp})
		nm := newModel.(app.Model)
		if nm.AppIndex != 0 {
			t.Errorf("expected AppIndex to be 0, got %d", nm.AppIndex)
		}
	})

	t.Run("up at zero stays at zero", func(t *testing.T) {
		// Can't go above first item
		m := app.Model{InApp: false, Apps: []app.AppGroup{{Name: "a"}}, AppIndex: 0}
		newModel, _ := m.Update(tea.KeyMsg{Type: tea.KeyUp})
		nm := newModel.(app.Model)
		if nm.AppIndex != 0 {
			t.Errorf("expected AppIndex to remain 0, got %d", nm.AppIndex)
		}
	})

	t.Run("up decreases cursor in app mode", func(t *testing.T) {
		// In shortcuts list (Level 2), up should decrease Cursor
		m := app.Model{
			InApp:   true,
			Cursor:  2,
			AllRows: []app.Row{{}, {}, {}},
		}
		newModel, _ := m.Update(tea.KeyMsg{Type: tea.KeyUp})
		nm := newModel.(app.Model)
		if nm.Cursor != 1 {
			t.Errorf("expected Cursor to be 1, got %d", nm.Cursor)
		}
	})

	t.Run("up at zero cursor stays at zero", func(t *testing.T) {
		// Can't go above first shortcut
		m := app.Model{InApp: true, Cursor: 0, AllRows: []app.Row{{}}}
		newModel, _ := m.Update(tea.KeyMsg{Type: tea.KeyUp})
		nm := newModel.(app.Model)
		if nm.Cursor != 0 {
			t.Errorf("expected Cursor to remain 0, got %d", nm.Cursor)
		}
	})
}

// TestModelUpdateDown tests down arrow key navigation.
// Navigate through apps (Level 1) or shortcuts (Level 2) using down arrow.
func TestModelUpdateDown(t *testing.T) {
	t.Run("down increases app index", func(t *testing.T) {
		// In app list (Level 1), down should increase AppIndex
		m := app.Model{
			InApp:    false,
			Apps:     []app.AppGroup{{Name: "a"}, {Name: "b"}},
			AppIndex: 0,
		}
		newModel, _ := m.Update(tea.KeyMsg{Type: tea.KeyDown})
		nm := newModel.(app.Model)
		if nm.AppIndex != 1 {
			t.Errorf("expected AppIndex to be 1, got %d", nm.AppIndex)
		}
	})

	t.Run("down at end stays at end", func(t *testing.T) {
		// Can't go beyond last item
		m := app.Model{
			InApp:    false,
			Apps:     []app.AppGroup{{Name: "a"}, {Name: "b"}},
			AppIndex: 1,
		}
		newModel, _ := m.Update(tea.KeyMsg{Type: tea.KeyDown})
		nm := newModel.(app.Model)
		if nm.AppIndex != 1 {
			t.Errorf("expected AppIndex to remain 1, got %d", nm.AppIndex)
		}
	})

	t.Run("down increases cursor in app mode", func(t *testing.T) {
		// In shortcuts list (Level 2), down should increase Cursor
		m := app.Model{
			InApp:   true,
			Cursor:  1,
			AllRows: []app.Row{{}, {}, {}},
		}
		newModel, _ := m.Update(tea.KeyMsg{Type: tea.KeyDown})
		nm := newModel.(app.Model)
		if nm.Cursor != 2 {
			t.Errorf("expected Cursor to be 2, got %d", nm.Cursor)
		}
	})

	t.Run("down at end cursor stays at end", func(t *testing.T) {
		// Can't go beyond last shortcut
		m := app.Model{
			InApp:   true,
			Cursor:  2,
			AllRows: []app.Row{{}, {}, {}},
		}
		newModel, _ := m.Update(tea.KeyMsg{Type: tea.KeyDown})
		nm := newModel.(app.Model)
		if nm.Cursor != 2 {
			t.Errorf("expected Cursor to remain 2, got %d", nm.Cursor)
		}
	})
}

// TestModelUpdateEnter tests Enter key handling.
// Enter opens an app to view its shortcuts (transitions from Level 1 to Level 2).
func TestModelUpdateEnter(t *testing.T) {
	t.Run("enter enters app mode", func(t *testing.T) {
		// Enter should switch to app mode and load shortcuts
		m := app.Model{
			InApp: false,
			Apps: []app.AppGroup{
				{
					Name:      "vim",
					Shortcuts: []app.Shortcut{{Keys: "j", Action: "down"}, {Keys: "k", Action: "up"}},
				},
			},
			AppIndex: 0,
		}
		newModel, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
		nm := newModel.(app.Model)
		if !nm.InApp {
			t.Error("expected InApp to be true")
		}
		if nm.Cursor != 0 {
			t.Error("expected Cursor to be 0")
		}
		if len(nm.AllRows) != 2 {
			t.Errorf("expected 2 AllRows, got %d", len(nm.AllRows))
		}
	})

	t.Run("enter does nothing in app mode", func(t *testing.T) {
		// Enter while viewing shortcuts should be ignored
		m := app.Model{
			InApp:    true,
			Cursor:   1,
			AllRows:  []app.Row{{Text: "one"}, {Text: "two"}},
			AppIndex: 0,
		}
		newModel, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
		nm := newModel.(app.Model)
		if nm.InApp != true {
			t.Error("expected InApp to remain true")
		}
	})

	t.Run("enter with multiple apps", func(t *testing.T) {
		// Enter should load shortcuts for the currently selected app
		m := app.Model{
			InApp: false,
			Apps: []app.AppGroup{
				{Name: "vim", Shortcuts: []app.Shortcut{{Keys: "j", Action: "down"}}},
				{Name: "emacs", Shortcuts: []app.Shortcut{{Keys: "C-x", Action: "prefix"}}},
			},
			AppIndex: 1,
		}
		newModel, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
		nm := newModel.(app.Model)
		if len(nm.AllRows) != 1 {
			t.Errorf("expected 1 AllRow, got %d", len(nm.AllRows))
		}
		if nm.AllRows[0].App != "emacs" {
			t.Errorf("expected App to be 'emacs', got %q", nm.AllRows[0].App)
		}
	})
}

// TestModelUpdateOtherKeys tests that unsupported keys and messages are ignored.
func TestModelUpdateOtherKeys(t *testing.T) {
	t.Run("other keys do nothing", func(t *testing.T) {
		// Keys like Space should not change state or trigger quit
		m := app.Model{
			InApp:    true,
			Apps:     []app.AppGroup{{Name: "vim"}},
			Cursor:   0,
			AppIndex: 0,
			AllRows:  []app.Row{{}},
		}
		newModel, cmd := m.Update(tea.KeyMsg{Type: tea.KeySpace})
		if cmd != nil {
			t.Error("expected nil cmd for other keys")
		}
		nm := newModel.(app.Model)
		if nm.InApp != true || nm.Cursor != 0 || nm.AppIndex != 0 {
			t.Error("model state should not change for other keys")
		}
	})

	t.Run("non-key messages do nothing", func(t *testing.T) {
		// Non-key messages should be ignored
		m := app.Model{InApp: false}
		newModel, cmd := m.Update("some string message")
		if cmd != nil {
			t.Error("expected nil cmd for non-key messages")
		}
		nm := newModel.(app.Model)
		if nm.InApp != false {
			t.Error("model state should not change for non-key messages")
		}
	})
}
