package cmd

import (
	"testing"

	"github.com/n0v/obsidian-cli/internal/filter"
)

func TestFilterDataviewResults(t *testing.T) {
	// Create a path filter that denies "Private/**"
	pathFilter := filter.NewPathFilter([]string{"Private/**"}, nil)

	tests := []struct {
		name     string
		input    interface{}
		expected int // expected number of results after filtering
	}{
		{
			name: "filters denied paths",
			input: []interface{}{
				map[string]interface{}{"filename": "Notes/allowed.md", "result": map[string]interface{}{}},
				map[string]interface{}{"filename": "Private/secret.md", "result": map[string]interface{}{}},
				map[string]interface{}{"filename": "Projects/todo.md", "result": map[string]interface{}{}},
			},
			expected: 2, // Private/secret.md should be filtered out
		},
		{
			name: "allows all when no denied matches",
			input: []interface{}{
				map[string]interface{}{"filename": "Notes/note1.md", "result": map[string]interface{}{}},
				map[string]interface{}{"filename": "Notes/note2.md", "result": map[string]interface{}{}},
			},
			expected: 2,
		},
		{
			name: "filters all when all denied",
			input: []interface{}{
				map[string]interface{}{"filename": "Private/secret1.md", "result": map[string]interface{}{}},
				map[string]interface{}{"filename": "Private/secret2.md", "result": map[string]interface{}{}},
			},
			expected: 0,
		},
		{
			name:     "handles empty array",
			input:    []interface{}{},
			expected: 0,
		},
		{
			name:     "handles nil input",
			input:    nil,
			expected: -1, // special case: returns nil as-is
		},
		{
			name: "skips items without filename (fail-closed)",
			input: []interface{}{
				map[string]interface{}{"filename": "Notes/allowed.md", "result": map[string]interface{}{}},
				map[string]interface{}{"result": map[string]interface{}{}}, // no filename
				map[string]interface{}{"filename": "", "result": map[string]interface{}{}}, // empty filename
			},
			expected: 1, // only the first item passes
		},
		{
			name: "skips non-object items (fail-closed)",
			input: []interface{}{
				map[string]interface{}{"filename": "Notes/allowed.md", "result": map[string]interface{}{}},
				"not an object",
				42,
			},
			expected: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := filterDataviewResults(tt.input, pathFilter)

			// Special case for nil input
			if tt.expected == -1 {
				if result != nil {
					t.Errorf("expected nil, got %v", result)
				}
				return
			}

			// Type assert to slice for counting
			arr, ok := result.([]interface{})
			if !ok {
				if tt.expected == 0 && result == nil {
					return // nil is acceptable for 0 expected
				}
				t.Errorf("expected slice result, got %T", result)
				return
			}

			if len(arr) != tt.expected {
				t.Errorf("expected %d results, got %d", tt.expected, len(arr))
			}
		})
	}
}

func TestFilterDataviewResultsWithAllowOverride(t *testing.T) {
	// Create a filter that denies "Private/**" but allows "Private/public.md"
	pathFilter := filter.NewPathFilter([]string{"Private/**"}, []string{"Private/public.md"})

	input := []interface{}{
		map[string]interface{}{"filename": "Private/secret.md", "result": map[string]interface{}{}},
		map[string]interface{}{"filename": "Private/public.md", "result": map[string]interface{}{}},
	}

	result := filterDataviewResults(input, pathFilter)
	arr := result.([]interface{})

	if len(arr) != 1 {
		t.Errorf("expected 1 result (allow override), got %d", len(arr))
	}

	// Verify the allowed file is the one that passed
	if arr[0].(map[string]interface{})["filename"] != "Private/public.md" {
		t.Errorf("expected Private/public.md to pass, got %v", arr[0])
	}
}

func TestFilterDataviewResultsNonArrayInput(t *testing.T) {
	pathFilter := filter.NewPathFilter([]string{"Private/**"}, nil)

	// Test with string input - should pass through unchanged
	stringInput := "some string"
	result := filterDataviewResults(stringInput, pathFilter)
	if result != stringInput {
		t.Errorf("expected string input to pass through unchanged")
	}

	// Test with int input - should pass through unchanged
	intInput := 42
	result = filterDataviewResults(intInput, pathFilter)
	if result != intInput {
		t.Errorf("expected int input to pass through unchanged")
	}

	// Test with map input - should pass through unchanged (not a slice)
	mapInput := map[string]interface{}{"error": "some error"}
	result = filterDataviewResults(mapInput, pathFilter)
	if resultMap, ok := result.(map[string]interface{}); !ok {
		t.Errorf("expected map input to pass through, got %T", result)
	} else if resultMap["error"] != "some error" {
		t.Errorf("map content changed")
	}
}
