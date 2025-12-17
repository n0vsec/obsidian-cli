package cmd

import (
	"github.com/spf13/cobra"
)

var tagsCmd = &cobra.Command{
	Use:   "tags",
	Short: "Work with vault tags",
	Long: `Commands for listing and searching tags in the vault.

Examples:
  obsidian-cli tags list
  obsidian-cli tags list --sort count`,
}

func init() {
	rootCmd.AddCommand(tagsCmd)
}
