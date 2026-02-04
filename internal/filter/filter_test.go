package filter

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNewPathFilter(t *testing.T) {
	tests := []struct {
		name  string
		deny  []string
		allow []string
	}{
		{
			name:  "empty patterns",
			deny:  nil,
			allow: nil,
		},
		{
			name:  "simple deny pattern",
			deny:  []string{"Private/**"},
			allow: nil,
		},
		{
			name:  "deny and allow patterns",
			deny:  []string{"Private/**"},
			allow: []string{"Private/Shareable/**"},
		},
		{
			name:  "multiple patterns",
			deny:  []string{"Private/**", "Journal/**", "**/*.secret.md"},
			allow: []string{"Private/Shareable/**"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := NewPathFilter(tt.deny, tt.allow)
			if f == nil {
				t.Error("NewPathFilter() returned nil filter")
			}
		})
	}
}

func TestPathFilter_IsAllowed(t *testing.T) {
	tests := []struct {
		name    string
		deny    []string
		allow   []string
		path    string
		allowed bool
	}{
		{
			name:    "nil filter allows all",
			deny:    nil,
			allow:   nil,
			path:    "anything/goes.md",
			allowed: true,
		},
		{
			name:    "empty filter allows all",
			deny:    []string{},
			allow:   []string{},
			path:    "anything/goes.md",
			allowed: true,
		},
		{
			name:    "simple deny blocks path",
			deny:    []string{"Private/**"},
			allow:   nil,
			path:    "Private/secret.md",
			allowed: false,
		},
		{
			name:    "deny does not affect other paths",
			deny:    []string{"Private/**"},
			allow:   nil,
			path:    "Public/readme.md",
			allowed: true,
		},
		{
			name:    "allow overrides deny",
			deny:    []string{"Private/**"},
			allow:   []string{"Private/Shareable/**"},
			path:    "Private/Shareable/public.md",
			allowed: true,
		},
		{
			name:    "deny still blocks non-allowed paths",
			deny:    []string{"Private/**"},
			allow:   []string{"Private/Shareable/**"},
			path:    "Private/secret.md",
			allowed: false,
		},
		{
			name:    "glob pattern matches extension",
			deny:    []string{"**/*.secret.md"},
			allow:   nil,
			path:    "Projects/credentials.secret.md",
			allowed: false,
		},
		{
			name:    "glob pattern allows non-matching extension",
			deny:    []string{"**/*.secret.md"},
			allow:   nil,
			path:    "Projects/credentials.md",
			allowed: true,
		},
		{
			name:    "directory wildcard matches subdirs",
			deny:    []string{"Journal/**"},
			allow:   nil,
			path:    "Journal/2026/01/27.md",
			allowed: false,
		},
		{
			name:    "single wildcard in path segment",
			deny:    []string{"Daily/*.md"},
			allow:   nil,
			path:    "Daily/2026-01-27.md",
			allowed: false,
		},
		{
			name:    "path with leading slash normalized",
			deny:    []string{"Private/**"},
			allow:   nil,
			path:    "/Private/secret.md",
			allowed: false,
		},
		{
			name:    "multiple deny patterns",
			deny:    []string{"Private/**", "Journal/**"},
			allow:   nil,
			path:    "Journal/entry.md",
			allowed: false,
		},
		{
			name:    "nested allow override",
			deny:    []string{"Private/**"},
			allow:   []string{"Private/Work/**"},
			path:    "Private/Work/project.md",
			allowed: true,
		},
		{
			name:    "deep nesting denied",
			deny:    []string{"Private/**"},
			allow:   nil,
			path:    "Private/very/deep/nested/secret.md",
			allowed: false,
		},
		{
			name:    "root level file",
			deny:    []string{"Private/**"},
			allow:   nil,
			path:    "README.md",
			allowed: true,
		},
		{
			name:    "obsidian workspace pattern",
			deny:    []string{".obsidian/workspace*"},
			allow:   nil,
			path:    ".obsidian/workspace.json",
			allowed: false,
		},
		{
			name:    "obsidian workspace pattern allows other files",
			deny:    []string{".obsidian/workspace*"},
			allow:   nil,
			path:    ".obsidian/app.json",
			allowed: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := NewPathFilter(tt.deny, tt.allow)

			got := f.IsAllowed(tt.path)
			if got != tt.allowed {
				t.Errorf("IsAllowed(%q) = %v, want %v", tt.path, got, tt.allowed)
			}
		})
	}
}

func TestPathFilter_IsAllowed_NilFilter(t *testing.T) {
	var f *PathFilter
	if !f.IsAllowed("anything/goes.md") {
		t.Error("nil PathFilter should allow all paths")
	}
}

func TestPathFilter_WhyDenied(t *testing.T) {
	tests := []struct {
		name        string
		deny        []string
		allow       []string
		path        string
		wantPattern string
	}{
		{
			name:        "returns matching deny pattern",
			deny:        []string{"Private/**"},
			allow:       nil,
			path:        "Private/secret.md",
			wantPattern: "Private/**",
		},
		{
			name:        "returns empty for allowed path",
			deny:        []string{"Private/**"},
			allow:       nil,
			path:        "Public/readme.md",
			wantPattern: "",
		},
		{
			name:        "returns empty when allow overrides",
			deny:        []string{"Private/**"},
			allow:       []string{"Private/Shareable/**"},
			path:        "Private/Shareable/public.md",
			wantPattern: "",
		},
		{
			name:        "returns first matching pattern",
			deny:        []string{"Private/**", "**/*.secret.md"},
			allow:       nil,
			path:        "Private/creds.secret.md",
			wantPattern: "Private/**",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := NewPathFilter(tt.deny, tt.allow)

			got := f.WhyDenied(tt.path)
			if got != tt.wantPattern {
				t.Errorf("WhyDenied(%q) = %q, want %q", tt.path, got, tt.wantPattern)
			}
		})
	}
}

func TestPathFilter_WhyDenied_NilFilter(t *testing.T) {
	var f *PathFilter
	if f.WhyDenied("Private/secret.md") != "" {
		t.Error("nil PathFilter should return empty string for WhyDenied")
	}
}

func TestLoadFromFile(t *testing.T) {
	// Create temp directory for test files
	tmpDir, err := os.MkdirTemp("", "filter-test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	tests := []struct {
		name        string
		fileContent string
		testPath    string
		allowed     bool
		wantErr     bool
	}{
		{
			name: "basic deny patterns",
			fileContent: `# This is a comment
Private/**
Journal/**

# Another comment
**/*.secret.md`,
			testPath: "Private/secret.md",
			allowed:  false,
			wantErr:  false,
		},
		{
			name: "deny with allow override",
			fileContent: `Private/**
!Private/Shareable/**`,
			testPath: "Private/Shareable/public.md",
			allowed:  true,
			wantErr:  false,
		},
		{
			name: "deny with allow override still blocks others",
			fileContent: `Private/**
!Private/Shareable/**`,
			testPath: "Private/secret.md",
			allowed:  false,
			wantErr:  false,
		},
		{
			name:        "empty file allows all",
			fileContent: "",
			testPath:    "Private/secret.md",
			allowed:     true,
			wantErr:     false,
		},
		{
			name: "only comments allows all",
			fileContent: `# Comment only
# No patterns here`,
			testPath: "Private/secret.md",
			allowed:  true,
			wantErr:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Write test file
			filePath := filepath.Join(tmpDir, "test-ignore")
			if err := os.WriteFile(filePath, []byte(tt.fileContent), 0644); err != nil {
				t.Fatal(err)
			}

			f, err := LoadFromFile(filePath)
			if (err != nil) != tt.wantErr {
				t.Errorf("LoadFromFile() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				got := f.IsAllowed(tt.testPath)
				if got != tt.allowed {
					t.Errorf("IsAllowed(%q) = %v, want %v", tt.testPath, got, tt.allowed)
				}
			}
		})
	}
}

func TestLoadFromFile_NotExists(t *testing.T) {
	_, err := LoadFromFile("/nonexistent/path/to/file")
	if err == nil {
		t.Error("LoadFromFile() should return error for nonexistent file")
	}
}

func TestMerge(t *testing.T) {
	tests := []struct {
		name         string
		baseDeny     []string
		baseAllow    []string
		overlayDeny  []string
		overlayAllow []string
		testPath     string
		allowed      bool
	}{
		{
			name:         "nil base uses overlay",
			baseDeny:     nil,
			baseAllow:    nil,
			overlayDeny:  []string{"Private/**"},
			overlayAllow: nil,
			testPath:     "Private/secret.md",
			allowed:      false,
		},
		{
			name:         "nil overlay uses base",
			baseDeny:     []string{"Private/**"},
			baseAllow:    nil,
			overlayDeny:  nil,
			overlayAllow: nil,
			testPath:     "Private/secret.md",
			allowed:      false,
		},
		{
			name:         "merge combines deny patterns",
			baseDeny:     []string{"Private/**"},
			baseAllow:    nil,
			overlayDeny:  []string{"Journal/**"},
			overlayAllow: nil,
			testPath:     "Journal/entry.md",
			allowed:      false,
		},
		{
			name:         "merge combines allow patterns",
			baseDeny:     []string{"Private/**"},
			baseAllow:    nil,
			overlayDeny:  nil,
			overlayAllow: []string{"Private/Shareable/**"},
			testPath:     "Private/Shareable/public.md",
			allowed:      true,
		},
		{
			name:         "overlay allow overrides base deny",
			baseDeny:     []string{"Private/**"},
			baseAllow:    nil,
			overlayDeny:  nil,
			overlayAllow: []string{"Private/Work/**"},
			testPath:     "Private/Work/project.md",
			allowed:      true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var base, overlay *PathFilter

			if tt.baseDeny != nil || tt.baseAllow != nil {
				base = NewPathFilter(tt.baseDeny, tt.baseAllow)
			}

			if tt.overlayDeny != nil || tt.overlayAllow != nil {
				overlay = NewPathFilter(tt.overlayDeny, tt.overlayAllow)
			}

			merged := Merge(base, overlay)

			got := merged.IsAllowed(tt.testPath)
			if got != tt.allowed {
				t.Errorf("Merged filter IsAllowed(%q) = %v, want %v", tt.testPath, got, tt.allowed)
			}
		})
	}
}

func TestMerge_BothNil(t *testing.T) {
	merged := Merge(nil, nil)
	if !merged.Empty() {
		t.Error("Merge(nil, nil) should return empty filter")
	}
	if !merged.IsAllowed("anything.md") {
		t.Error("Empty merged filter should allow all paths")
	}
}

func TestPathFilter_DenyPatterns(t *testing.T) {
	deny := []string{"Private/**", "Journal/**"}
	f := NewPathFilter(deny, nil)

	got := f.DenyPatterns()
	if len(got) != len(deny) {
		t.Errorf("DenyPatterns() returned %d patterns, want %d", len(got), len(deny))
	}

	// Verify it's a copy
	got[0] = "modified"
	if f.denyPatterns[0] == "modified" {
		t.Error("DenyPatterns() should return a copy, not the original slice")
	}
}

func TestPathFilter_AllowPatterns(t *testing.T) {
	allow := []string{"Private/Shareable/**"}
	f := NewPathFilter(nil, allow)

	got := f.AllowPatterns()
	if len(got) != len(allow) {
		t.Errorf("AllowPatterns() returned %d patterns, want %d", len(got), len(allow))
	}
}

func TestPathFilter_Empty(t *testing.T) {
	tests := []struct {
		name  string
		deny  []string
		allow []string
		empty bool
	}{
		{"nil filter", nil, nil, true},
		{"empty slices", []string{}, []string{}, true},
		{"only deny", []string{"Private/**"}, nil, false},
		{"only allow", nil, []string{"Public/**"}, false},
		{"both", []string{"Private/**"}, []string{"Public/**"}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := NewPathFilter(tt.deny, tt.allow)
			if f.Empty() != tt.empty {
				t.Errorf("Empty() = %v, want %v", f.Empty(), tt.empty)
			}
		})
	}
}

func TestPathFilter_Empty_NilFilter(t *testing.T) {
	var f *PathFilter
	if !f.Empty() {
		t.Error("nil PathFilter should be empty")
	}
}

func TestAccessDeniedError(t *testing.T) {
	tests := []struct {
		name    string
		err     *AccessDeniedError
		wantMsg string
	}{
		{
			name:    "with pattern",
			err:     &AccessDeniedError{Path: "Private/secret.md", Pattern: "Private/**"},
			wantMsg: `access denied: Private/secret.md (matches pattern "Private/**")`,
		},
		{
			name:    "without pattern",
			err:     &AccessDeniedError{Path: "Private/secret.md"},
			wantMsg: "access denied: Private/secret.md",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.err.Error() != tt.wantMsg {
				t.Errorf("Error() = %q, want %q", tt.err.Error(), tt.wantMsg)
			}
		})
	}
}

func TestIsAccessDenied(t *testing.T) {
	err := &AccessDeniedError{Path: "test.md"}

	if !IsAccessDenied(err) {
		t.Error("IsAccessDenied() returned false for AccessDeniedError")
	}

	if IsAccessDenied(nil) {
		t.Error("IsAccessDenied(nil) returned true")
	}
}

func TestNormalizePath(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"empty path", "", ""},
		{"simple path", "file.md", "file.md"},
		{"leading slash", "/Private/file.md", "Private/file.md"},
		{"trailing slash", "Private/", "Private"},
		{"double slashes", "Private//file.md", "Private/file.md"},
		{"parent reference", "Private/../Public/file.md", "Public/file.md"},
		{"current dir", "./Private/file.md", "Private/file.md"},
		{"complex path", "/./Private/../Public//file.md", "Public/file.md"},
		{"multiple parent refs", "a/b/c/../../d/file.md", "a/d/file.md"},
		{"root only slash", "/", ""},
		{"dot only", ".", ""},
		{"multiple leading slashes", "///Private/file.md", "Private/file.md"},
		{"nested double slashes", "a//b//c//file.md", "a/b/c/file.md"},
		{"parent at start rejects vault escape", "../sibling/file.md", ""},
		// URL encoding bypass attempts
		{"url encoded slash", "Private%2Fsecret.md", "Private/secret.md"},
		{"url encoded parent", "Private%2F..%2FPublic/file.md", "Public/file.md"},
		{"double url encoded", "Private%252Fsecret.md", "Private%2Fsecret.md"},
		{"url encoded backslash", "Private%5Csecret.md", "Private/secret.md"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NormalizePath(tt.input)
			if got != tt.expected {
				t.Errorf("NormalizePath(%q) = %q, want %q", tt.input, got, tt.expected)
			}
		})
	}
}

func TestPathFilter_IsAllowed_Normalization(t *testing.T) {
	// These tests verify that bypass attempts via path manipulation are blocked
	tests := []struct {
		name    string
		deny    []string
		allow   []string
		path    string
		allowed bool
	}{
		{
			name:    "bypass attempt with double slash",
			deny:    []string{"Private/**"},
			allow:   nil,
			path:    "Private//secret.md",
			allowed: false,
		},
		{
			name:    "bypass attempt with parent reference",
			deny:    []string{"Private/**"},
			allow:   nil,
			path:    "Private/../Private/secret.md",
			allowed: false,
		},
		{
			name:    "bypass attempt with current dir",
			deny:    []string{"Private/**"},
			allow:   nil,
			path:    "./Private/secret.md",
			allowed: false,
		},
		{
			name:    "bypass attempt with trailing slash",
			deny:    []string{"Private/**"},
			allow:   nil,
			path:    "Private/secret.md/",
			allowed: false,
		},
		{
			name:    "bypass attempt with complex path",
			deny:    []string{"Private/**"},
			allow:   nil,
			path:    "/./Private/../Private//secret.md",
			allowed: false,
		},
		{
			name:    "parent ref escaping to allowed path",
			deny:    []string{"Private/**"},
			allow:   nil,
			path:    "Private/../Public/readme.md",
			allowed: true, // Normalizes to Public/readme.md which is not denied
		},
		{
			name:    "legitimate path still works",
			deny:    []string{"Private/**"},
			allow:   nil,
			path:    "Public/readme.md",
			allowed: true,
		},
		// URL encoding bypass attempts
		{
			name:    "url encoded slash bypass blocked",
			deny:    []string{"Private/**"},
			allow:   nil,
			path:    "Private%2Fsecret.md",
			allowed: false, // Decodes to Private/secret.md, matches deny
		},
		{
			name:    "url encoded traversal blocked",
			deny:    []string{"Private/**"},
			allow:   nil,
			path:    "Public%2F..%2FPrivate/secret.md",
			allowed: false, // Decodes and normalizes to Private/secret.md
		},
		// Vault escape attempts
		{
			name:    "vault escape attempt blocked",
			deny:    []string{"Private/**"},
			allow:   nil,
			path:    "../Private/secret.md",
			allowed: false, // Vault escape, normalizes to empty → denied
		},
		{
			name:    "deep vault escape blocked",
			deny:    []string{"Private/**"},
			allow:   nil,
			path:    "../../etc/passwd",
			allowed: false, // Vault escape attempt
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := NewPathFilter(tt.deny, tt.allow)

			got := f.IsAllowed(tt.path)
			if got != tt.allowed {
				t.Errorf("IsAllowed(%q) = %v, want %v", tt.path, got, tt.allowed)
			}
		})
	}
}
