package cmd

import (
	"github.com/spf13/cobra"

	"github.com/n0v/obsidian-cli/internal/api"
)

var (
	searchContextLength int
)

var searchSimpleCmd = &cobra.Command{
	Use:   "simple <query>",
	Short: "Simple text search across vault",
	Long: `Search for text across all notes in the vault.

Returns matching notes with context snippets around each match.

Note: Queries starting with '-' (like '- [ ]' for checkboxes) require '--'
to prevent flag parsing, or place flags before the query.

Examples:
  obsidian-cli search simple "project idea"
  obsidian-cli search simple "meeting notes" --context 200
  obsidian-cli search simple -- "- [ ]"
  obsidian-cli --format json search simple "todo" | jq '.[] | .filename'`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		query := args[0]
		client := GetAPIClient()
		formatter := NewFormatter()

		results, err := client.SearchSimple(query, searchContextLength)
		if err != nil {
			formatter.Error(err)
			return err
		}

		// Filter results by path
		if pathFilter := GetPathFilter(); pathFilter != nil {
			var filtered []api.SearchResult
			for _, r := range results {
				if pathFilter.IsAllowed(r.Filename) {
					filtered = append(filtered, r)
				}
			}
			results = filtered
		}

		if len(results) == 0 {
			formatter.Print("No results found")
			return nil
		}

		// For JSON output, return full results
		if GetOutputFormat() == "json" || GetOutputFormat() == "jsonl" {
			return formatter.Output(results)
		}

		// Text output - show filename and context snippets
		for _, result := range results {
			formatter.Printf("\n%s (score: %.2f)\n", result.Filename, result.Score)
			for _, match := range result.Matches {
				formatter.Printf("  ...%s...\n", match.Context)
			}
		}

		return nil
	},
}

func init() {
	searchCmd.AddCommand(searchSimpleCmd)
	searchSimpleCmd.Flags().IntVar(&searchContextLength, "context", 100, "context length around matches")
	// Allow queries starting with '-' (like '- [ ]' for checkboxes)
	// SetInterspersed(false) stops flag parsing after first positional arg
	searchSimpleCmd.Flags().SetInterspersed(false)
}
