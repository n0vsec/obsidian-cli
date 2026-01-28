package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var filterCheckCmd = &cobra.Command{
	Use:   "check <path>",
	Short: "Check if a path would be filtered",
	Long: `Check whether a specific path would be allowed or denied by the filter.

Returns ALLOWED or DENIED with the matching pattern if denied.
Exit code is 0 for allowed, 5 for denied.

Examples:
  obsidian-cli filter check "Private/secret.md"
  obsidian-cli filter check "Public/readme.md"
  obsidian-cli --format json filter check "Private/Shareable/doc.md"`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		path := args[0]
		formatter := NewFormatter()

		f := GetPathFilter()

		type checkResult struct {
			Path    string `json:"path"`
			Allowed bool   `json:"allowed"`
			Pattern string `json:"pattern,omitempty"`
		}

		result := checkResult{
			Path:    path,
			Allowed: true,
		}

		if f != nil {
			result.Allowed = f.IsAllowed(path)
			if !result.Allowed {
				result.Pattern = f.WhyDenied(path)
			}
		}

		// JSON output
		if GetOutputFormat() == "json" || GetOutputFormat() == "jsonl" {
			return formatter.Output(result)
		}

		// Text output
		if result.Allowed {
			formatter.Printf("ALLOWED: %s\n", path)
		} else {
			formatter.Printf("DENIED: %s (matches pattern %q)\n", path, result.Pattern)
			os.Exit(ExitAccessDenied)
		}

		return nil
	},
}

func init() {
	filterCmd.AddCommand(filterCheckCmd)
}
