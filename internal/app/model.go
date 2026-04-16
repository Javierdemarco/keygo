package app

// Model defines the state for the keyboard shortcuts TUI.
// It supports two navigation levels:
//   - Level 1: Browse list of apps
//   - Level 2: Browse shortcuts for a selected app
type Model struct {
	Apps     []AppGroup // List of applications with their shortcuts
	AppIndex int        // Current cursor position in the apps list
	InApp    bool       // Whether user is browsing shortcuts (Level 2)
	AllRows  []Row      // All shortcuts for the current app
	Filtered []Row      // Filtered shortcuts based on search query
	Cursor   int        // Current cursor position in shortcuts list
	Input    string     // Current search query
}

// Shortcut represents a single keyboard shortcut with its action description.
type Shortcut struct {
	Keys   string `json:"keys"`   // The keyboard shortcut (e.g., ":w", "Ctrl+C")
	Action string `json:"action"` // Description of what the shortcut does
}

// AppGroup groups shortcuts under a single application name.
type AppGroup struct {
	Name      string     // Application name
	Shortcuts []Shortcut // List of shortcuts for this app
}

// App represents an application with its shortcuts in JSON format.
// This type is kept for potential JSON import/export functionality.
type App struct {
	App       string     `json:"app"`
	Shortcuts []Shortcut `json:"shortcuts"`
}

// Row represents a single row in the shortcuts list display.
// Text is used for fuzzy searching.
type Row struct {
	App    string // Application name
	Keys   string // Keyboard shortcut
	Action string // Action description
	Text   string // Combined text for fuzzy search
}

// NewModel creates a new Model instance with the provided applications.
// Use this constructor instead of direct struct initialization.
func NewModel(apps []AppGroup) Model {
	return Model{
		Apps:     apps,
		AppIndex: 0,
		InApp:    false,
		AllRows:  nil,
		Filtered: nil,
		Cursor:   0,
		Input:    "",
	}
}
