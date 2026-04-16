package app

type Model struct {
	Apps     []AppGroup
	AppIndex int
	InApp    bool
	AllRows  []Row
	Filtered []Row
	Cursor   int
	Input    string
}

type Shortcut struct {
	Keys   string `json:"keys"`
	Action string `json:"action"`
}

type AppGroup struct {
	Name      string
	Shortcuts []Shortcut
}

type App struct {
	App       string     `json:"app"`
	Shortcuts []Shortcut `json:"shortcuts"`
}

type Row struct {
	App    string
	Keys   string
	Action string
	Text   string
}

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
