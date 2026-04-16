package main

import (
	"fmt"
	"os"

	"github.com/javierdemarco/keygo/internal/app"

	tea "github.com/charmbracelet/bubbletea"
)

// main is the entry point for the keyboard shortcuts viewer.
// It loads shortcuts from ./shortcuts directory and starts the TUI.
func main() {
	// Load all shortcuts from the shortcuts directory
	rows, err := app.LoadCheatDir("./shortcuts")
	if err != nil {
		fmt.Println("Error loading data:", err)
		os.Exit(1)
	}

	// Initialize the model with loaded shortcuts
	m := app.NewModel(rows)

	// Create and run the Bubble Tea TUI program
	p := tea.NewProgram(m)
	if _, err := p.Run(); err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}
}
