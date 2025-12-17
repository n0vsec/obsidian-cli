package cmd

import (
	"github.com/spf13/cobra"
)

var commandCmd = &cobra.Command{
	Use:   "command",
	Short: "List and execute Obsidian commands",
	Long: `Commands for listing and executing Obsidian commands.

Examples:
  obsidian-cli command list
  obsidian-cli command list --filter "daily"
  obsidian-cli command run "daily-notes:open-today"`,
}

func init() {
	rootCmd.AddCommand(commandCmd)
}
