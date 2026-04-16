package app

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// View renders the TUI based on the current model state.
// Implements the tea.Model interface.
//
// Displays two levels:
//   - Level 1: List of applications (when InApp is false)
//   - Level 2: Shortcuts for selected app (when InApp is true)
func (m Model) View() string {
	var b strings.Builder

	if !m.InApp {
		b.WriteString("📚 Apps\n\n")

		for i, app := range m.Apps {
			cursor := " "
			if i == m.AppIndex {
				cursor = ">"
			}

			b.WriteString(fmt.Sprintf("%s %s\n", cursor, app.Name))
		}

		b.WriteString("\nEnter → open app\nEsc → quit\n")
		return b.String()
	}

	// LEVEL 2
	app := m.Apps[m.AppIndex]

	b.WriteString(fmt.Sprintf("📖 %s\n", app.Name))
	b.WriteString("--------------------------\n")

	for i, row := range m.AllRows {
		cursor := " "
		if i == m.Cursor {
			cursor = ">"
		}

		b.WriteString(fmt.Sprintf("%s %-15s %s\n",
			cursor,
			row.Keys,
			row.Action,
		))
	}

	b.WriteString("\nEsc → back\n")
	return b.String()
}

// PadCols returns the column headers for table display (APP, SHORTCUT, DESCRIPTION).
func PadCols() string {
	return PadRight("APP", AppWidth) + "  " +
		PadRight("SHORTCUT", KeysWidth) + "  " +
		PadRight("DESCRIPTION", ActionWidth)
}

// Separator returns a visual separator line for table display.
func Separator() string {
	return lipgloss.NewStyle().
		Foreground(lipgloss.Color("240")).
		Render(PadRight("", AppWidth+KeysWidth+ActionWidth+4))
}

// RenderRow renders a single row with optional selection highlighting.
func RenderRow(row Row, selected bool) string {
	cursor := " "
	style := lipgloss.NewStyle()

	if selected {
		cursor = ">"
		style = SelectedStyle
	}

	return cursor + " " +
		style.Render(PadRight(row.App, AppWidth)) + "  " +
		style.Render(PadRight(row.Keys, KeysWidth)) + "  " +
		style.Render(PadRight(Truncate(row.Action, ActionWidth), ActionWidth)) + "\n"
}
