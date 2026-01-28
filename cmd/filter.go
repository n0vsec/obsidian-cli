package cmd

import (
	"github.com/spf13/cobra"
)

var filterCmd = &cobra.Command{
	Use:   "filter",
	Short: "Manage path filtering",
	Long: `Manage path filtering for vault access control.

Path filtering uses gitignore-style patterns to block access to sensitive notes.
Configuration can come from:
  - Config file: filters.deny and filters.allow sections
  - Vault ignore file: .obsidian-cli-ignore in vault root

Use --no-filter flag to bypass filtering for trusted operations.`,
}

func init() {
	rootCmd.AddCommand(filterCmd)
}
