package cmd

import (
	"github.com/spf13/cobra"
)

var queryCmd = &cobra.Command{
	Use:   "query",
	Short: "Execute queries against the vault",
	Long: `Commands for executing queries like Dataview DQL against the vault.

Examples:
  obsidian-cli query dataview 'LIST FROM "Projects" WHERE status = "active"'
  obsidian-cli query dataview 'TABLE file.name, tags FROM "Notes" SORT file.mtime DESC'`,
}

func init() {
	rootCmd.AddCommand(queryCmd)
}
