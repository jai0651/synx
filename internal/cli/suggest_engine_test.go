package cli

import (
	"strings"
	"testing"
)

func TestParseSuggestions(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected int
	}{
		{"simple command", "build ./cmd/synx", 1},
		{"multiple comma-separated", "build ./cmd/synx, go test", 2},
		{"markdown code block", "```bash\nbuild ./cmd/synx\n```", 1},
		{"quoted", `"build ./cmd/synx"`, 1},
		{"empty", "", 0},
		{"with explanation", "build ./cmd/synx - builds the binary", 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := parseSuggestions(tt.input)
			if len(result) < tt.expected {
				t.Errorf("parseSuggestions(%q) = %d suggestions, want >= %d, got: %v", tt.input, len(result), tt.expected, result)
			}
		})
	}
}

func TestParseSuggestionsEdgeCases(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		minCount int
		check    func([]string) bool
	}{
		{"with reasoning text", "build ./cmd/synx\n\nI should build this", 1, func(s []string) bool {
			return len(s) > 0 && strings.Contains(s[0], "build")
		}},
		{"newline separated", "build ./cmd/synx\ngo test", 1, func(s []string) bool { return true }},
		{"with comment", "build ./cmd/synx # builds binary", 1, func(s []string) bool {
			return len(s) > 0 && !strings.Contains(s[0], "#")
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := parseSuggestions(tt.input)
			if len(result) < tt.minCount {
				t.Errorf("parseSuggestions() = %d suggestions, want >= %d", len(result), tt.minCount)
			}
			if tt.check != nil && !tt.check(result) {
				t.Errorf("parseSuggestions() check failed for result: %v", result)
			}
		})
	}
}

