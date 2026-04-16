package app_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/javierdemarco/keygo/internal/app"
)

// TestParseCheatFile tests parsing of .cheat files.
// These files contain application shortcuts in a simple format:
//   - First non-empty line: app name (can be overridden by filename)
//   - Subsequent lines: "shortcut; description" pairs
//   - Empty lines are ignored
//   - Lines without exactly one semicolon are skipped
func TestParseCheatFile(t *testing.T) {
	t.Run("valid cheat file", func(t *testing.T) {
		// Create a temporary .cheat file with app name and shortcuts
		tmpDir := t.TempDir()
		content := `vim
j;down
k;up
`
		tmpFile := filepath.Join(tmpDir, "vim.cheat")
		if err := os.WriteFile(tmpFile, []byte(content), 0o644); err != nil {
			t.Fatalf("failed to write temp file: %v", err)
		}

		appName, shortcuts, err := app.ParseCheatFile(tmpFile)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if appName != "vim" {
			t.Errorf("expected app to be 'vim', got %q", appName)
		}
		if len(shortcuts) != 2 {
			t.Fatalf("expected 2 shortcuts, got %d", len(shortcuts))
		}
		if shortcuts[0].Keys != "j" || shortcuts[0].Action != "down" {
			t.Errorf("unexpected shortcut: %+v", shortcuts[0])
		}
		if shortcuts[1].Keys != "k" || shortcuts[1].Action != "up" {
			t.Errorf("unexpected shortcut: %+v", shortcuts[1])
		}
	})

	t.Run("file not found", func(t *testing.T) {
		// Should return an error when file doesn't exist
		_, _, err := app.ParseCheatFile("/nonexistent/file.cheat")
		if err == nil {
			t.Error("expected error for nonexistent file")
		}
	})

	t.Run("empty file", func(t *testing.T) {
		// Empty file should return empty app name and no shortcuts
		tmpDir := t.TempDir()
		tmpFile := filepath.Join(tmpDir, "empty.cheat")
		if err := os.WriteFile(tmpFile, []byte(""), 0o644); err != nil {
			t.Fatalf("failed to write temp file: %v", err)
		}

		appName, shortcuts, err := app.ParseCheatFile(tmpFile)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if appName != "" {
			t.Errorf("expected app to be '', got %q", appName)
		}
		if len(shortcuts) != 0 {
			t.Errorf("expected 0 shortcuts, got %d", len(shortcuts))
		}
	})

	t.Run("file with invalid lines", func(t *testing.T) {
		// Lines without semicolon separator should be ignored
		tmpDir := t.TempDir()
		content := `test
invalid line
only_one_part
j;down
`
		tmpFile := filepath.Join(tmpDir, "test.cheat")
		if err := os.WriteFile(tmpFile, []byte(content), 0o644); err != nil {
			t.Fatalf("failed to write temp file: %v", err)
		}

		appName, shortcuts, err := app.ParseCheatFile(tmpFile)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if appName != "test" {
			t.Errorf("expected app to be 'test', got %q", appName)
		}
		if len(shortcuts) != 1 {
			t.Errorf("expected 1 shortcut, got %d", len(shortcuts))
		}
	})

	t.Run("whitespace trimming", func(t *testing.T) {
		// Leading/trailing whitespace should be trimmed from keys and actions
		tmpDir := t.TempDir()
		content := "  vim  \n  j  ;  down  \n"
		tmpFile := filepath.Join(tmpDir, "vim.cheat")
		if err := os.WriteFile(tmpFile, []byte(content), 0o644); err != nil {
			t.Fatalf("failed to write temp file: %v", err)
		}

		_, shortcuts, err := app.ParseCheatFile(tmpFile)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if shortcuts[0].Keys != "j" || shortcuts[0].Action != "down" {
			t.Errorf("expected trimmed keys/action, got %q/%q", shortcuts[0].Keys, shortcuts[0].Action)
		}
	})
}

// TestLoadCheatDir tests loading all .cheat files from a directory.
// Each .cheat file becomes one AppGroup with the filename (minus .cheat) as the name.
func TestLoadCheatDir(t *testing.T) {
	t.Run("loads cheat files from directory", func(t *testing.T) {
		// Create multiple .cheat files and verify all are loaded
		tmpDir := t.TempDir()
		vimContent := "vim\nj;down\nk;up\n"
		if err := os.WriteFile(filepath.Join(tmpDir, "vim.cheat"), []byte(vimContent), 0o644); err != nil {
			t.Fatalf("failed to write vim.cheat: %v", err)
		}
		emacsContent := "emacs\nC-n;next\n"
		if err := os.WriteFile(filepath.Join(tmpDir, "emacs.cheat"), []byte(emacsContent), 0o644); err != nil {
			t.Fatalf("failed to write emacs.cheat: %v", err)
		}

		apps, err := app.LoadCheatDir(tmpDir)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(apps) != 2 {
			t.Errorf("expected 2 apps, got %d", len(apps))
		}
	})

	t.Run("ignores directories", func(t *testing.T) {
		// Subdirectories should be ignored, only .cheat files processed
		tmpDir := t.TempDir()
		subDir := filepath.Join(tmpDir, "subdir")
		if err := os.MkdirAll(subDir, 0o755); err != nil {
			t.Fatalf("failed to create subdir: %v", err)
		}
		if err := os.WriteFile(filepath.Join(tmpDir, "vim.cheat"), []byte("vim\nj;down\n"), 0o644); err != nil {
			t.Fatalf("failed to write vim.cheat: %v", err)
		}

		apps, err := app.LoadCheatDir(tmpDir)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(apps) != 1 {
			t.Errorf("expected 1 app, got %d", len(apps))
		}
	})

	t.Run("ignores non-cheat files", func(t *testing.T) {
		// Only .cheat files should be loaded, other files ignored
		tmpDir := t.TempDir()
		if err := os.WriteFile(filepath.Join(tmpDir, "readme.txt"), []byte("readme"), 0o644); err != nil {
			t.Fatalf("failed to write readme.txt: %v", err)
		}
		if err := os.WriteFile(filepath.Join(tmpDir, "vim.cheat"), []byte("vim\nj;down\n"), 0o644); err != nil {
			t.Fatalf("failed to write vim.cheat: %v", err)
		}

		apps, err := app.LoadCheatDir(tmpDir)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(apps) != 1 {
			t.Errorf("expected 1 app, got %d", len(apps))
		}
	})

	t.Run("directory not found", func(t *testing.T) {
		// Should return an error when directory doesn't exist
		_, err := app.LoadCheatDir("/nonexistent/directory")
		if err == nil {
			t.Error("expected error for nonexistent directory")
		}
	})
}

// TestFilterRows tests fuzzy search filtering of shortcuts.
// The function searches the combined Text field of each Row.
func TestFilterRows(t *testing.T) {
	rows := []app.Row{
		{Text: "vim down"},
		{Text: "emacs next"},
		{Text: "bash ls"},
	}

	tests := []struct {
		name     string
		query    string
		expected int
	}{
		{"empty query returns all", "", 3},
		{"exact match", "vim", 1},
		{"partial match", "em", 1},
		{"no match", "xyz", 0},
		{"case sensitive partial", "ba", 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := app.FilterRows(rows, tt.query)
			if len(result) != tt.expected {
				t.Errorf("expected %d results, got %d", tt.expected, len(result))
			}
		})
	}
}
