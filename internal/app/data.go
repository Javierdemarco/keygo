package app

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/sahilm/fuzzy"
)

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
