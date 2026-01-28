package filter

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadFilters(t *testing.T) {
	// Create temp vault directory
	tmpVault, err := os.MkdirTemp("", "vault-test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpVault)

	// Create ignore file in vault
	ignoreContent := `Private/**
Journal/**`
	ignorePath := filepath.Join(tmpVault, DefaultIgnoreFileName)
	if err := os.WriteFile(ignorePath, []byte(ignoreContent), 0644); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name        string
		cfg         *Config
		vaultPath   string
		testPath    string
		allowed     bool
		wantNil     bool
	}{
		{
			name:      "nil config and no vault",
			cfg:       nil,
			vaultPath: "",
			testPath:  "Private/secret.md",
			allowed:   true,
			wantNil:   true,
		},
		{
			name: "config only",
			cfg: &Config{
				Deny: []string{"Secret/**"},
			},
			vaultPath: "",
			testPath:  "Secret/creds.md",
			allowed:   false,
			wantNil:   false,
		},
		{
			name:      "vault ignore file only",
			cfg:       nil,
			vaultPath: tmpVault,
			testPath:  "Private/diary.md",
			allowed:   false,
			wantNil:   false,
		},
		{
			name: "config and vault merged",
			cfg: &Config{
				Deny: []string{"Secret/**"},
			},
			vaultPath: tmpVault,
			testPath:  "Journal/entry.md",
			allowed:   false,
			wantNil:   false,
		},
		{
			name: "config and vault merged - config pattern",
			cfg: &Config{
				Deny: []string{"Secret/**"},
			},
			vaultPath: tmpVault,
			testPath:  "Secret/creds.md",
			allowed:   false,
			wantNil:   false,
		},
		{
			name: "config and vault merged - allowed path",
			cfg: &Config{
				Deny: []string{"Secret/**"},
			},
			vaultPath: tmpVault,
			testPath:  "Public/readme.md",
			allowed:   true,
			wantNil:   false,
		},
		{
			name: "config with allow override",
			cfg: &Config{
				Deny:  []string{"Private/**"},
				Allow: []string{"Private/Shareable/**"},
			},
			vaultPath: "",
			testPath:  "Private/Shareable/doc.md",
			allowed:   true,
			wantNil:   false,
		},
		{
			name:      "nonexistent vault path",
			cfg:       nil,
			vaultPath: "/nonexistent/vault/path",
			testPath:  "anything.md",
			allowed:   true,
			wantNil:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, err := LoadFilters(tt.cfg, tt.vaultPath)
			if err != nil {
				t.Fatalf("LoadFilters() error = %v", err)
			}

			if tt.wantNil {
				if f != nil {
					t.Error("LoadFilters() expected nil filter")
				}
				return
			}

			if f == nil {
				t.Fatal("LoadFilters() returned nil unexpectedly")
			}

			got := f.IsAllowed(tt.testPath)
			if got != tt.allowed {
				t.Errorf("IsAllowed(%q) = %v, want %v", tt.testPath, got, tt.allowed)
			}
		})
	}
}

func TestLoadFromVault(t *testing.T) {
	// Create temp vault directory
	tmpVault, err := os.MkdirTemp("", "vault-test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpVault)

	tests := []struct {
		name          string
		createFile    bool
		fileContent   string
		testPath      string
		allowed       bool
		wantNil       bool
	}{
		{
			name:       "no ignore file",
			createFile: false,
			testPath:   "Private/secret.md",
			allowed:    true,
			wantNil:    true,
		},
		{
			name:        "with ignore file",
			createFile:  true,
			fileContent: "Private/**",
			testPath:    "Private/secret.md",
			allowed:     false,
			wantNil:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create a fresh subdir for each test
			testVault := filepath.Join(tmpVault, tt.name)
			if err := os.MkdirAll(testVault, 0755); err != nil {
				t.Fatal(err)
			}

			if tt.createFile {
				ignorePath := filepath.Join(testVault, DefaultIgnoreFileName)
				if err := os.WriteFile(ignorePath, []byte(tt.fileContent), 0644); err != nil {
					t.Fatal(err)
				}
			}

			f, err := LoadFromVault(testVault)
			if err != nil {
				t.Fatalf("LoadFromVault() error = %v", err)
			}

			if tt.wantNil {
				if f != nil {
					t.Error("LoadFromVault() expected nil filter")
				}
				return
			}

			if f == nil {
				t.Fatal("LoadFromVault() returned nil unexpectedly")
			}

			got := f.IsAllowed(tt.testPath)
			if got != tt.allowed {
				t.Errorf("IsAllowed(%q) = %v, want %v", tt.testPath, got, tt.allowed)
			}
		})
	}
}

func TestLoadFromVault_EmptyPath(t *testing.T) {
	f, err := LoadFromVault("")
	if err != nil {
		t.Fatalf("LoadFromVault(\"\") error = %v", err)
	}
	if f != nil {
		t.Error("LoadFromVault(\"\") should return nil")
	}
}

func TestCreateIgnoreFile(t *testing.T) {
	tmpVault, err := os.MkdirTemp("", "vault-test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpVault)

	patterns := []string{"Private/**", "Journal/**"}

	// Create ignore file
	err = CreateIgnoreFile(tmpVault, patterns)
	if err != nil {
		t.Fatalf("CreateIgnoreFile() error = %v", err)
	}

	// Verify file exists and has content
	ignorePath := filepath.Join(tmpVault, DefaultIgnoreFileName)
	content, err := os.ReadFile(ignorePath)
	if err != nil {
		t.Fatalf("Failed to read created file: %v", err)
	}

	// Check that patterns are in the file
	for _, p := range patterns {
		if !contains(string(content), p) {
			t.Errorf("Created file should contain pattern %q", p)
		}
	}

	// Try to create again - should fail
	err = CreateIgnoreFile(tmpVault, patterns)
	if err == nil {
		t.Error("CreateIgnoreFile() should error when file exists")
	}
}

func TestDefaultPatterns(t *testing.T) {
	patterns := DefaultPatterns()
	if len(patterns) == 0 {
		t.Error("DefaultPatterns() should return non-empty slice")
	}

	// Check that it includes safe defaults
	hasWorkspace := false
	for _, p := range patterns {
		if contains(p, "workspace") {
			hasWorkspace = true
			break
		}
	}
	if !hasWorkspace {
		t.Error("DefaultPatterns() should include workspace pattern")
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsHelper(s, substr))
}

func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
