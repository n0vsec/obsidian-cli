package filter

import (
	"os"
	"path/filepath"
)

// DefaultIgnoreFileName is the name of the vault-level ignore file
const DefaultIgnoreFileName = ".obsidian-cli-ignore"

// Config holds filter configuration from the config file
type Config struct {
	Deny  []string `mapstructure:"deny"`
	Allow []string `mapstructure:"allow"`
}

// LoadFilters creates a PathFilter from config and vault ignore file.
// Config patterns are loaded first, then vault ignore file patterns are appended.
// Returns nil if no patterns are configured.
func LoadFilters(cfg *Config, vaultPath string) (*PathFilter, error) {
	var configFilter *PathFilter
	var ignoreFilter *PathFilter

	// Load from config if provided
	if cfg != nil && (len(cfg.Deny) > 0 || len(cfg.Allow) > 0) {
		configFilter = NewPathFilter(cfg.Deny, cfg.Allow)
	}

	// Load from vault ignore file if vault path provided
	if vaultPath != "" {
		ignorePath := filepath.Join(vaultPath, DefaultIgnoreFileName)
		if _, err := os.Stat(ignorePath); err == nil {
			var err error
			ignoreFilter, err = LoadFromFile(ignorePath)
			if err != nil {
				return nil, err
			}
		}
		// Silently skip if file doesn't exist
	}

	// Merge filters (config first, then ignore file)
	if configFilter == nil && ignoreFilter == nil {
		return nil, nil
	}

	return Merge(configFilter, ignoreFilter), nil
}

// LoadFromVault loads filter patterns from a vault's .obsidian-cli-ignore file.
// Returns nil if the file doesn't exist.
func LoadFromVault(vaultPath string) (*PathFilter, error) {
	if vaultPath == "" {
		return nil, nil
	}

	ignorePath := filepath.Join(vaultPath, DefaultIgnoreFileName)
	if _, err := os.Stat(ignorePath); os.IsNotExist(err) {
		return nil, nil
	}

	return LoadFromFile(ignorePath)
}

// DefaultPatterns returns recommended default filter patterns.
// These can be used as a starting point for users.
func DefaultPatterns() []string {
	return []string{
		"# Obsidian internals (safe defaults)",
		".obsidian/workspace*",
		".obsidian/plugins/*/data.json",
		".trash/**",
		"",
		"# Common sensitive directories (uncomment as needed)",
		"# Private/**",
		"# Journal/**",
		"# Daily/**",
		"# Templates/**",
	}
}

// CreateIgnoreFile creates a .obsidian-cli-ignore file with default patterns.
// Returns an error if the file already exists.
func CreateIgnoreFile(vaultPath string, patterns []string) error {
	ignorePath := filepath.Join(vaultPath, DefaultIgnoreFileName)

	// Check if file already exists
	if _, err := os.Stat(ignorePath); err == nil {
		return os.ErrExist
	}

	content := `# obsidian-cli ignore patterns
# Paths matching these patterns will be inaccessible via the CLI
# Uses gitignore syntax: https://git-scm.com/docs/gitignore
#
# Pattern examples:
#   Private/**         - block entire directory recursively
#   **/*.secret.md     - block files by extension pattern
#   !Private/Public/** - allow exception to a deny rule
#

`
	for _, p := range patterns {
		content += p + "\n"
	}

	return os.WriteFile(ignorePath, []byte(content), 0644)
}
