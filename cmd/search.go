package cmd

import (
	"github.com/spf13/cobra"
)

var searchCmd = &cobra.Command{
	Use:   "search",
	Short: "Search notes in the vault",
	Long: `Commands for searching notes in your Obsidian vault.

Examples:
  obsidian-cli search simple "project idea"
  obsidian-cli search simple "meeting notes" --context 200
  obsidian-cli search omnisearch "relevant context"`,
}

func init() {
	rootCmd.AddCommand(searchCmd)
}
