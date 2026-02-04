package filter

import (
	"bufio"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	gitignore "github.com/sabhiram/go-gitignore"
)

// NormalizePath standardizes path format for consistent matching.
// Handles: URL encoding, leading/trailing slashes, double slashes, .., ., backslashes.
// Returns empty string for paths that attempt to escape vault root (leading ..).
func NormalizePath(path string) string {
	// Handle empty path
	if path == "" {
		return ""
	}

	// URL-decode the path to prevent encoding bypasses (%2F → /)
	if decoded, err := url.PathUnescape(path); err == nil {
		path = decoded
	}

	// Normalize backslashes to forward slashes before Clean (cross-platform)
	path = strings.ReplaceAll(path, "\\", "/")

	// Clean path (resolves .., //, ., etc.)
	path = filepath.Clean(path)

	// Handle edge case: Clean() returns "." for empty/current dir
	if path == "." {
		return ""
	}

	// Ensure forward slashes (cross-platform consistency)
	path = filepath.ToSlash(path)

	// Remove leading slash (do this after Clean to handle //path → /path)
	path = strings.TrimPrefix(path, "/")

	// Reject paths that attempt to escape vault root
	if strings.HasPrefix(path, "..") {
		return ""
	}

	return path
}

// PathFilter applies gitignore-style pattern matching to determine
// which vault paths are accessible. Uses deny-first with allow overrides.
type PathFilter struct {
	denyPatterns  []string
	allowPatterns []string
	denyMatcher   *gitignore.GitIgnore
	allowMatcher  *gitignore.GitIgnore
}

// NewPathFilter creates a filter from deny and allow pattern lists.
// Patterns use gitignore syntax (*, **, !, etc).
func NewPathFilter(deny, allow []string) *PathFilter {
	f := &PathFilter{
		denyPatterns:  deny,
		allowPatterns: allow,
	}

	if len(deny) > 0 {
		f.denyMatcher = gitignore.CompileIgnoreLines(deny...)
	}

	if len(allow) > 0 {
		f.allowMatcher = gitignore.CompileIgnoreLines(allow...)
	}

	return f
}

// LoadFromFile creates a filter from a gitignore-style file.
// Lines starting with ! are allow patterns; others are deny patterns.
// Comments (#) and blank lines are ignored.
func LoadFromFile(path string) (*PathFilter, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("cannot open filter file: %w", err)
	}
	defer file.Close()

	var deny, allow []string
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		// Skip empty lines and comments
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// Lines starting with ! are allow patterns (negation)
		if strings.HasPrefix(line, "!") {
			// Remove the ! prefix for the allow matcher
			pattern := strings.TrimPrefix(line, "!")
			allow = append(allow, pattern)
		} else {
			deny = append(deny, line)
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading filter file: %w", err)
	}

	return NewPathFilter(deny, allow), nil
}

// Merge combines two filters. The overlay's patterns are appended to the base.
// Returns a new filter; does not modify the inputs.
func Merge(base, overlay *PathFilter) *PathFilter {
	if base == nil && overlay == nil {
		return NewPathFilter(nil, nil)
	}
	if base == nil {
		return NewPathFilter(overlay.denyPatterns, overlay.allowPatterns)
	}
	if overlay == nil {
		return NewPathFilter(base.denyPatterns, base.allowPatterns)
	}

	deny := append([]string{}, base.denyPatterns...)
	deny = append(deny, overlay.denyPatterns...)

	allow := append([]string{}, base.allowPatterns...)
	allow = append(allow, overlay.allowPatterns...)

	return NewPathFilter(deny, allow)
}

// IsAllowed checks if a path should be accessible.
// Precedence: if denied, check for allow override; otherwise allow.
func (f *PathFilter) IsAllowed(path string) bool {
	if f == nil {
		return true
	}

	// Track original path to detect vault escape attempts
	originalPath := path

	// Normalize path for consistent matching
	path = NormalizePath(path)

	// If original was non-empty but normalized to empty, it's a vault escape attempt
	if originalPath != "" && path == "" {
		return false
	}

	// If no deny patterns, everything is allowed
	if f.denyMatcher == nil {
		return true
	}

	// Check if denied
	if !f.denyMatcher.MatchesPath(path) {
		return true // Not denied = allowed
	}

	// Denied - check for allow override
	if f.allowMatcher != nil && f.allowMatcher.MatchesPath(path) {
		return true // Allow overrides deny
	}

	return false // Denied
}

// WhyDenied returns the first deny pattern that matches the path,
// or an empty string if the path is allowed.
func (f *PathFilter) WhyDenied(path string) string {
	if f == nil || f.IsAllowed(path) {
		return ""
	}

	// Normalize path for consistent matching
	path = NormalizePath(path)

	// Find matching deny pattern
	for _, pattern := range f.denyPatterns {
		matcher := gitignore.CompileIgnoreLines(pattern)
		if matcher.MatchesPath(path) {
			// Check if this specific deny is overridden by allow
			if f.allowMatcher != nil && f.allowMatcher.MatchesPath(path) {
				continue // This deny is overridden
			}
			return pattern
		}
	}

	return ""
}

// DenyPatterns returns a copy of the deny patterns.
func (f *PathFilter) DenyPatterns() []string {
	if f == nil {
		return nil
	}
	result := make([]string, len(f.denyPatterns))
	copy(result, f.denyPatterns)
	return result
}

// AllowPatterns returns a copy of the allow patterns.
func (f *PathFilter) AllowPatterns() []string {
	if f == nil {
		return nil
	}
	result := make([]string, len(f.allowPatterns))
	copy(result, f.allowPatterns)
	return result
}

// Empty returns true if the filter has no patterns.
func (f *PathFilter) Empty() bool {
	if f == nil {
		return true
	}
	return len(f.denyPatterns) == 0 && len(f.allowPatterns) == 0
}

// AccessDeniedError indicates a path was blocked by filter rules.
type AccessDeniedError struct {
	Path    string
	Pattern string
}

func (e *AccessDeniedError) Error() string {
	if e.Pattern != "" {
		return fmt.Sprintf("access denied: %s (matches pattern %q)", e.Path, e.Pattern)
	}
	return fmt.Sprintf("access denied: %s", e.Path)
}

// IsAccessDenied checks if an error is an AccessDeniedError.
func IsAccessDenied(err error) bool {
	_, ok := err.(*AccessDeniedError)
	return ok
}
