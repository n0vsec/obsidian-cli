package cmd

import (
	"github.com/spf13/cobra"
)

var frontmatterCmd = &cobra.Command{
	Use:   "frontmatter",
	Short: "Work with note frontmatter/metadata",
	Long: `Commands for reading and manipulating note frontmatter (YAML metadata).

Examples:
  obsidian-cli frontmatter get "Projects/myproject.md"
  obsidian-cli frontmatter get "Daily/2025-12-03.md" --key "tags"`,
}

func init() {
	rootCmd.AddCommand(frontmatterCmd)
}
