package app

import (
	"github.com/charmbracelet/lipgloss"
)

// Column width constants for table layout.
const (
	AppWidth    = 10 // Width reserved for app names
	KeysWidth   = 18 // Width reserved for keyboard shortcuts
	ActionWidth = 30 // Width reserved for action descriptions
)

// Style definitions for consistent TUI formatting.
var (
	// HeaderStyle is used for main section headers.
	HeaderStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("15"))

	// SelectedStyle highlights the currently selected item.
	SelectedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("15")).
			Background(lipgloss.Color("75"))
)

// PadRight pads a string to the right with spaces to reach the specified length.
// If the string is already at or exceeds the length, it is returned unchanged.
func PadRight(str string, length int) string {
	if len(str) >= length {
		return str
	}
	return str + Spaces(length-len(str))
}

// Truncate shortens a string to fit within the maximum length.
// If truncation is needed, it appends "..." to indicate truncation.
func Truncate(str string, max int) string {
	if len(str) <= max {
		return str
	}
	return str[:max-3] + "..."
}

// Spaces generates a string of n space characters.
// Returns empty string if n is 0 or negative.
func Spaces(n int) string {
	if n <= 0 {
		return ""
	}
	result := make([]byte, n)
	for i := range result {
		result[i] = ' '
	}
	return string(result)
}
