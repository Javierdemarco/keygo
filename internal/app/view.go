package app

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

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

func padCols() string {
	return padRight("APP", AppWidth) + "  " +
		padRight("SHORTCUT", KeysWidth) + "  " +
		padRight("DESCRIPTION", ActionWidth)
}

func separator() string {
	return lipgloss.NewStyle().
		Foreground(lipgloss.Color("240")).
		Render(padRight("", AppWidth+KeysWidth+ActionWidth+4))
}

func renderRow(row Row, selected bool) string {
	cursor := " "
	style := lipgloss.NewStyle()

	if selected {
		cursor = ">"
		style = SelectedStyle
	}

	return cursor + " " +
		style.Render(padRight(row.App, AppWidth)) + "  " +
		style.Render(padRight(row.Keys, KeysWidth)) + "  " +
		style.Render(padRight(truncate(row.Action, ActionWidth), ActionWidth)) + "\n"
}
