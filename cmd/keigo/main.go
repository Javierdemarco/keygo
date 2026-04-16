package main

import (
	"fmt"
	"os"

	"keigo/internal/app"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	rows, err := app.LoadCheatDir("./shortcuts")
	if err != nil {
		fmt.Println("Error loading data:", err)
		os.Exit(1)
	}

	m := app.NewModel(rows)

	p := tea.NewProgram(m)
	if _, err := p.Run(); err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}
}
