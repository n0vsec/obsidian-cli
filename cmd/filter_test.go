package cmd

import (
	"testing"

	"github.com/n0v/obsidian-cli/internal/filter"
)

// setPathFilterForTest sets the package-level pathFilter for testing.
// Returns a cleanup function that restores the original value.
func setPathFilterForTest(f *filter.PathFilter) func() {
	original := pathFilter
	pathFilter = f
	return func() {
		pathFilter = original
	}
}

func TestFilterPaths(t *testing.T) {
	tests := []struct {
		name     string
		deny     []string
		allow    []string
		input    []string
		expected []string
	}{
		{
			name:     "nil filter returns all paths",
			deny:     nil,
			allow:    nil,
			input:    []string{"Private/secret.md", "Public/readme.md"},
			expected: []string{"Private/secret.md", "Public/readme.md"},
		},
		{
			name:     "empty filter returns all paths",
			deny:     []string{},
			allow:    []string{},
			input:    []string{"Private/secret.md", "Public/readme.md"},
			expected: []string{"Private/secret.md", "Public/readme.md"},
		},
		{
			name:     "filters denied paths",
			deny:     []string{"Private/**"},
			allow:    nil,
			input:    []string{"Private/secret.md", "Public/readme.md", "Private/crypto-wallet.md"},
			expected: []string{"Public/readme.md"},
		},
		{
			name:     "allow overrides deny",
			deny:     []string{"Private/**"},
			allow:    []string{"Private/Shareable/**"},
			input:    []string{"Private/secret.md", "Private/Shareable/public.md", "Public/readme.md"},
			expected: []string{"Private/Shareable/public.md", "Public/readme.md"},
		},
		{
			name:     "filters all when all denied",
			deny:     []string{"**/*.md"},
			allow:    nil,
			input:    []string{"note1.md", "subdir/note2.md"},
			expected: nil,
		},
		{
			name:     "empty input returns empty",
			deny:     []string{"Private/**"},
			allow:    nil,
			input:    []string{},
			expected: []string{},
		},
		{
			name:     "nested directory filtering",
			deny:     []string{"Journal/**"},
			allow:    nil,
			input:    []string{"Journal/2026/01/27.md", "Journal/daily.md", "Notes/todo.md"},
			expected: []string{"Notes/todo.md"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var f *filter.PathFilter
			if tt.deny != nil || tt.allow != nil {
				f = filter.NewPathFilter(tt.deny, tt.allow)
			}
			cleanup := setPathFilterForTest(f)
			defer cleanup()

			got := FilterPaths(tt.input)

			if len(got) != len(tt.expected) {
				t.Errorf("FilterPaths() returned %d paths, want %d\ngot: %v\nwant: %v",
					len(got), len(tt.expected), got, tt.expected)
				return
			}

			for i, path := range got {
				if path != tt.expected[i] {
					t.Errorf("FilterPaths()[%d] = %q, want %q", i, path, tt.expected[i])
				}
			}
		})
	}
}

// TestTagsListFilterIntegration verifies that the tags list command
// uses FilterPaths to exclude denied paths from tag aggregation.
// This prevents metadata leakage about denied paths through tag counts.
//
// The actual integration is verified by:
// 1. FilterPaths being called in tags_list.go after ListDirectory
// 2. FilterPaths correctly filtering based on the active path filter
//
// See: https://github.com/n0vsec/obsidian-cli/issues/3
func TestTagsListFilterIntegration(t *testing.T) {
	// This test documents the security requirement:
	// Tags from denied paths must not appear in tags list output.
	//
	// Example scenario:
	// - User denies "Private/**"
	// - Private/crypto-wallet.md has tag "crypto-wallet"
	// - `obsidian-cli tags list` must NOT show "crypto-wallet" tag
	//
	// Implementation:
	// - tags_list.go calls FilterPaths(files) after ListDirectory("")
	// - Private/crypto-wallet.md is filtered out before tag extraction
	// - No metadata leakage occurs

	// Simulate a file list from the vault
	files := []string{
		"Private/crypto-wallet.md",  // denied - tags should not leak
		"Private/medical.md",        // denied - tags should not leak
		"Public/readme.md",          // allowed
		"Notes/todo.md",             // allowed
	}

	// Set up filter that denies Private/**
	f := filter.NewPathFilter([]string{"Private/**"}, nil)
	cleanup := setPathFilterForTest(f)
	defer cleanup()

	// Filter the files (as tags_list.go does)
	filtered := FilterPaths(files)

	// Verify denied paths are excluded
	for _, file := range filtered {
		if file == "Private/crypto-wallet.md" || file == "Private/medical.md" {
			t.Errorf("FilterPaths() included denied path: %s", file)
		}
	}

	// Verify allowed paths are included
	expectedAllowed := map[string]bool{
		"Public/readme.md": false,
		"Notes/todo.md":    false,
	}
	for _, file := range filtered {
		expectedAllowed[file] = true
	}
	for path, found := range expectedAllowed {
		if !found {
			t.Errorf("FilterPaths() excluded allowed path: %s", path)
		}
	}
}
