package app

import (
	tea "github.com/charmbracelet/bubbletea"
)

// Init implements the tea.Model interface.
// Returns nil as there are no background tasks to run on startup.
func (m Model) Init() tea.Cmd {
	return nil
}

// Update handles user input and updates the model state.
// Implements the tea.Model interface.
//
// Supported key bindings:
//   - up/down: Navigate through apps or shortcuts
//   - enter: Open an app to view its shortcuts
//   - esc: Go back from shortcuts view or quit the application
//   - ctrl+c: Quit the application
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:

		switch msg.String() {

		case "ctrl+c", "esc":
			if m.InApp {
				m.InApp = false
				m.Cursor = 0
				return m, nil
			}
			return m, tea.Quit

		case "up":
			if m.InApp {
				if m.Cursor > 0 {
					m.Cursor--
				}
			} else {
				if m.AppIndex > 0 {
					m.AppIndex--
				}
			}

		case "down":
			if m.InApp {
				if m.Cursor < len(m.AllRows)-1 {
					m.Cursor++
				}
			} else {
				if m.AppIndex < len(m.Apps)-1 {
					m.AppIndex++
				}
			}

		case "enter":
			if !m.InApp {
				// enter app
				app := m.Apps[m.AppIndex]

				m.AllRows = []Row{}
				for _, sc := range app.Shortcuts {
					m.AllRows = append(m.AllRows, Row{
						App:    app.Name,
						Keys:   sc.Keys,
						Action: sc.Action,
					})
				}

				m.InApp = true
				m.Cursor = 0
			}
		}
	}

	return m, nil
}
