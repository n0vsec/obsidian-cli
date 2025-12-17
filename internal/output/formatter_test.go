package output

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestFormatterJSON(t *testing.T) {
	var buf bytes.Buffer
	f := NewFormatter("json").WithWriter(&buf)

	data := map[string]string{"key": "value", "another": "test"}
	if err := f.Output(data); err != nil {
		t.Fatalf("Output() error = %v", err)
	}

	var result map[string]string
	if err := json.Unmarshal(buf.Bytes(), &result); err != nil {
		t.Fatalf("JSON unmarshal error = %v, output was: %s", err, buf.String())
	}

	if result["key"] != "value" {
		t.Errorf("Output() key = %q, want %q", result["key"], "value")
	}
}

func TestFormatterJSONL(t *testing.T) {
	var buf bytes.Buffer
	f := NewFormatter("jsonl").WithWriter(&buf)

	data := []map[string]string{
		{"name": "file1.md"},
		{"name": "file2.md"},
	}
	if err := f.Output(data); err != nil {
		t.Fatalf("Output() error = %v", err)
	}

	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != 2 {
		t.Errorf("Output() produced %d lines, want 2", len(lines))
	}

	var first map[string]string
	if err := json.Unmarshal([]byte(lines[0]), &first); err != nil {
		t.Fatalf("JSON unmarshal first line error = %v", err)
	}
	if first["name"] != "file1.md" {
		t.Errorf("First line name = %q, want %q", first["name"], "file1.md")
	}
}

func TestFormatterText(t *testing.T) {
	tests := []struct {
		name     string
		data     interface{}
		contains string
	}{
		{
			name:     "string output",
			data:     "Hello, World!",
			contains: "Hello, World!",
		},
		{
			name:     "string slice",
			data:     []string{"line1", "line2", "line3"},
			contains: "line1\nline2\nline3",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			f := NewFormatter("text").WithWriter(&buf)
			if err := f.Output(tt.data); err != nil {
				t.Fatalf("Output() error = %v", err)
			}
			if !strings.Contains(buf.String(), tt.contains) {
				t.Errorf("Output() = %q, want to contain %q", buf.String(), tt.contains)
			}
		})
	}
}

func TestFormatterTable(t *testing.T) {
	tests := []struct {
		name     string
		format   string
		headers  []string
		rows     [][]string
		contains string
	}{
		{
			name:     "text table",
			format:   "text",
			headers:  []string{"Name", "Count"},
			rows:     [][]string{{"tag1", "5"}, {"tag2", "3"}},
			contains: "tag1",
		},
		{
			name:    "json table",
			format:  "json",
			headers: []string{"Name", "Count"},
			rows:    [][]string{{"tag1", "5"}},
			// JSON should have the header as keys
			contains: `"Name"`,
		},
		{
			name:     "markdown table",
			format:   "markdown",
			headers:  []string{"Name", "Count"},
			rows:     [][]string{{"tag1", "5"}},
			contains: "| --- |", // separator line
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			f := NewFormatter(tt.format).WithWriter(&buf)
			f.OutputTable(tt.headers, tt.rows)
			if !strings.Contains(buf.String(), tt.contains) {
				t.Errorf("OutputTable() = %q, want to contain %q", buf.String(), tt.contains)
			}
		})
	}
}

func TestFormatterError(t *testing.T) {
	tests := []struct {
		name     string
		format   string
		contains string
	}{
		{
			name:     "text error",
			format:   "text",
			contains: "Error: test error",
		},
		{
			name:     "json error",
			format:   "json",
			contains: `"error"`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			f := NewFormatter(tt.format).WithErrorWriter(&buf)
			f.Error(testError{})
			if !strings.Contains(buf.String(), tt.contains) {
				t.Errorf("Error() = %q, want to contain %q", buf.String(), tt.contains)
			}
		})
	}
}

func TestFormat(t *testing.T) {
	f := NewFormatter("json")
	if f.Format() != FormatJSON {
		t.Errorf("Format() = %q, want %q", f.Format(), FormatJSON)
	}
}

type testError struct{}

func (e testError) Error() string { return "test error" }
