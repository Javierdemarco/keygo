package app

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/sahilm/fuzzy"
)

// FilterRows filters shortcuts using fuzzy search on the combined Text field.
// Returns all rows if query is empty.
func FilterRows(rows []Row, query string) []Row {
	if query == "" {
		return rows
	}

	texts := make([]string, len(rows))
	for i, r := range rows {
		texts[i] = r.Text
	}

	matches := fuzzy.Find(query, texts)

	result := make([]Row, 0, len(matches))
	for _, m := range matches {
		result = append(result, rows[m.Index])
	}

	return result
}

// LoadCheatDir reads all .cheat files from a directory and returns them as AppGroups.
// Each .cheat file becomes one AppGroup with the filename (minus .cheat extension) as the name.
//
// Directory format expected:
//   - Files with .cheat extension
//   - Directories are ignored
//   - Non-.cheat files are ignored
func LoadCheatDir(dir string) ([]AppGroup, error) {
	files, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	var apps []AppGroup

	for _, file := range files {
		if file.IsDir() || !strings.HasSuffix(file.Name(), ".cheat") {
			continue
		}

		filePath := filepath.Join(dir, file.Name())
		appName, shortcuts, err := ParseCheatFile(filePath)
		if err != nil {
			return nil, err
		}

		apps = append(apps, AppGroup{
			Name:      appName,
			Shortcuts: shortcuts,
		})

	}

	return apps, nil
}

// ParseCheatFile parses a .cheat file and extracts the app name and shortcuts.
//
// File format:
//   - First non-empty line: app name (derived from filename, but can be overridden)
//   - Subsequent lines: "shortcut; description" pairs
//   - Empty lines are skipped
//   - Lines without exactly one semicolon are skipped
func ParseCheatFile(path string) (string, []Shortcut, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", nil, err
	}

	lines := strings.Split(string(data), "\n")

	var app string
	var shortcuts []Shortcut

	for _, line := range lines {
		line = strings.TrimSpace(line)

		if line == "" {
			continue
		}

		// First non-empty line = app name
		if app == "" {
			app = strings.TrimSuffix(line, ".cheat")
			continue
		}

		parts := strings.SplitN(line, ";", 2)
		if len(parts) != 2 {
			continue
		}

		shortcuts = append(shortcuts, Shortcut{
			Keys:   strings.TrimSpace(parts[0]),
			Action: strings.TrimSpace(parts[1]),
		})
	}

	return app, shortcuts, nil
}
