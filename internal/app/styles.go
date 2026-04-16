package app

import (
	"github.com/charmbracelet/lipgloss"
)

const (
	AppWidth    = 10
	KeysWidth   = 18
	ActionWidth = 30
)

var (
	HeaderStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("15"))

	SelectedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("15")).
			Background(lipgloss.Color("75"))
)

func padRight(str string, length int) string {
	if len(str) >= length {
		return str
	}
	return str + spaces(length-len(str))
}

func truncate(str string, max int) string {
	if len(str) <= max {
		return str
	}
	return str[:max-3] + "..."
}

func spaces(n int) string {
	if n <= 0 {
		return ""
	}
	result := make([]byte, n)
	for i := range result {
		result[i] = ' '
	}
	return string(result)
}
