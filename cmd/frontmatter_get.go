package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/n0v/obsidian-cli/internal/api"
	"github.com/n0v/obsidian-cli/internal/filter"
)

var frontmatterGetKey string

var frontmatterGetCmd = &cobra.Command{
	Use:   "get <path>",
	Short: "Get frontmatter from a note",
	Long: `Extract frontmatter (YAML metadata) from a note.

Returns the full frontmatter as JSON, or a specific key if --key is specified.

Examples:
  obsidian-cli frontmatter get "Projects/myproject.md"
  obsidian-cli frontmatter get "Daily/2025-12-03.md" --key "tags"
  obsidian-cli --format json frontmatter get "Notes/idea.md" | jq '.status'`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		notePath := args[0]
		client := GetAPIClient()
		formatter := NewFormatter()

		// Check path filter
		if err := CheckPathAllowed(notePath); err != nil {
			if filter.IsAccessDenied(err) {
				formatter.Error(err)
				os.Exit(ExitAccessDenied)
			}
			formatter.Error(err)
			return err
		}

		note, err := client.GetNote(notePath)
		if err != nil {
			if api.IsNotFound(err) {
				formatter.Error(err)
				os.Exit(ExitNotFound)
			}
			formatter.Error(err)
			return err
		}

		// No frontmatter found
		if note.Frontmatter == nil || len(note.Frontmatter) == 0 {
			if GetOutputFormat() == "json" || GetOutputFormat() == "jsonl" {
				return formatter.Output(map[string]interface{}{})
			}
			formatter.Print("No frontmatter found")
			return nil
		}

		// If a specific key is requested
		if frontmatterGetKey != "" {
			val, exists := note.Frontmatter[frontmatterGetKey]
			if !exists {
				if GetOutputFormat() == "json" || GetOutputFormat() == "jsonl" {
					return formatter.Output(nil)
				}
				formatter.Print(fmt.Sprintf("Key '%s' not found in frontmatter", frontmatterGetKey))
				os.Exit(ExitNotFound)
			}

			if GetOutputFormat() == "json" || GetOutputFormat() == "jsonl" {
				return formatter.Output(val)
			}

			// Text output - format based on type
			switch v := val.(type) {
			case []interface{}:
				for _, item := range v {
					formatter.Print(fmt.Sprintf("%v", item))
				}
			default:
				formatter.Print(fmt.Sprintf("%v", v))
			}
			return nil
		}

		// Return full frontmatter
		if GetOutputFormat() == "json" || GetOutputFormat() == "jsonl" {
			return formatter.Output(note.Frontmatter)
		}

		// Text output - show as key: value pairs
		for k, v := range note.Frontmatter {
			formatter.Print(fmt.Sprintf("%s: %v", k, v))
		}
		return nil
	},
}

func init() {
	frontmatterCmd.AddCommand(frontmatterGetCmd)
	frontmatterGetCmd.Flags().StringVarP(&frontmatterGetKey, "key", "k", "",
		"get a specific frontmatter key")
}
