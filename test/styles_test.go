package app_test

import (
	"testing"

	"github.com/javierdemarco/keygo/internal/app"
)

// TestPadRight tests string padding utility.
// Pads a string to the right with spaces to reach the specified length.
func TestPadRight(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		length   int
		expected string
	}{
		{"shorter string gets padded", "hi", 5, "hi   "},
		{"exact length returns as is", "hello", 5, "hello"},
		{"longer string returns as is", "toolong", 5, "toolong"},
		{"empty string", "", 3, "   "},
		{"zero length", "test", 0, "test"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := app.PadRight(tt.input, tt.length)
			if result != tt.expected {
				t.Errorf("PadRight(%q, %d) = %q, want %q", tt.input, tt.length, result, tt.expected)
			}
		})
	}
}

// TestTruncate tests string truncation utility.
// Shortens a string to fit within the maximum length, appending "..." if truncated.
func TestTruncate(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		max      int
		expected string
	}{
		{"shorter than max returns as is", "hi", 5, "hi"},
		{"exact length returns as is", "hello", 5, "hello"},
		{"longer than max gets truncated", "toolong", 5, "to..."},
		{"empty string", "", 5, ""},
		{"max of 3 truncates to ...", "abcd", 3, "..."},
		{"max of 4 returns full string", "abcd", 4, "abcd"},
		{"max of 5 returns full string", "abcd", 5, "abcd"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := app.Truncate(tt.input, tt.max)
			if result != tt.expected {
				t.Errorf("Truncate(%q, %d) = %q, want %q", tt.input, tt.max, result, tt.expected)
			}
		})
	}
}

// TestSpaces tests space string generation.
// Generates a string of n space characters.
func TestSpaces(t *testing.T) {
	tests := []struct {
		name     string
		n        int
		expected string
	}{
		{"positive n", 3, "   "},
		{"zero n", 0, ""},
		{"negative n", -1, ""},
		{"one space", 1, " "},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := app.Spaces(tt.n)
			if result != tt.expected {
				t.Errorf("Spaces(%d) = %q, want %q", tt.n, result, tt.expected)
			}
		})
	}
}
