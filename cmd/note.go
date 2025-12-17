package cmd

import (
	"github.com/spf13/cobra"
)

var noteCmd = &cobra.Command{
	Use:   "note",
	Short: "Manage notes in the vault",
	Long: `Commands for reading, writing, and managing notes in your Obsidian vault.

Examples:
  obsidian-cli note list
  obsidian-cli note list "Projects/"
  obsidian-cli note read "Daily/2025-12-03.md"
  obsidian-cli note write "Inbox/new.md" --content "# New Note"
  obsidian-cli note append "Daily/2025-12-03.md" --content "- New item"
  obsidian-cli note delete "Archive/old.md"`,
}

func init() {
	rootCmd.AddCommand(noteCmd)
}
