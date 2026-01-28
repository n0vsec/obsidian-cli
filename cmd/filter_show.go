package cmd

import (
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"github.com/n0v/obsidian-cli/internal/filter"
)

var filterShowCmd = &cobra.Command{
	Use:   "show",
	Short: "Display active filter rules",
	Long: `Display the currently active path filter rules.

Shows deny patterns (blocked paths) and allow patterns (overrides).
Also shows the source of the patterns (config file, vault ignore file).

Examples:
  obsidian-cli filter show
  obsidian-cli --format json filter show`,
	RunE: func(cmd *cobra.Command, args []string) error {
		formatter := NewFormatter()

		f := GetPathFilter()

		// Build structured output
		type filterInfo struct {
			Active        bool     `json:"active"`
			DenyPatterns  []string `json:"deny_patterns"`
			AllowPatterns []string `json:"allow_patterns"`
			Sources       []string `json:"sources"`
		}

		info := filterInfo{
			Active:        f != nil && !f.Empty(),
			DenyPatterns:  []string{},
			AllowPatterns: []string{},
			Sources:       []string{},
		}

		if f != nil {
			info.DenyPatterns = f.DenyPatterns()
			info.AllowPatterns = f.AllowPatterns()

			// Report sources
			if viper.IsSet("filters.deny") || viper.IsSet("filters.allow") {
				info.Sources = append(info.Sources, "config file")
			}
			if vaultPath := viper.GetString("vault_path"); vaultPath != "" {
				ignorePath := filepath.Join(vaultPath, filter.DefaultIgnoreFileName)
				info.Sources = append(info.Sources, ignorePath)
			}
		}

		// Ensure slices are not nil for JSON output
		if info.DenyPatterns == nil {
			info.DenyPatterns = []string{}
		}
		if info.AllowPatterns == nil {
			info.AllowPatterns = []string{}
		}
		if info.Sources == nil {
			info.Sources = []string{}
		}

		// JSON output
		if GetOutputFormat() == "json" || GetOutputFormat() == "jsonl" {
			return formatter.Output(info)
		}

		// Text output
		if !info.Active {
			formatter.Print("No path filter active")
			if noFilter {
				formatter.Print("  (filtering disabled via --no-filter)")
			}
			return nil
		}

		formatter.Print("Path filter active\n")

		if len(info.DenyPatterns) > 0 {
			formatter.Print("Deny patterns:")
			for _, p := range info.DenyPatterns {
				formatter.Printf("  %s\n", p)
			}
		}

		if len(info.AllowPatterns) > 0 {
			formatter.Print("\nAllow patterns (overrides):")
			for _, p := range info.AllowPatterns {
				formatter.Printf("  %s\n", p)
			}
		}

		if len(info.Sources) > 0 {
			formatter.Print("\nSources:")
			for _, s := range info.Sources {
				formatter.Printf("  %s\n", s)
			}
		}

		return nil
	},
}

func init() {
	filterCmd.AddCommand(filterShowCmd)
}
