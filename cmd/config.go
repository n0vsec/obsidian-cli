package cmd

import (
	"github.com/spf13/cobra"
)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Manage configuration",
	Long: `Manage obsidian-cli configuration files and settings.

Configuration is stored in ~/.config/obsidian-cli/config.yaml by default.
Use --config flag to specify an alternate location.

Environment variables can override config file settings:
  OBSIDIAN_API_KEY    - API key for authentication
  OBSIDIAN_API_HOST   - API host (default: 127.0.0.1)
  OBSIDIAN_API_PORT   - API port (default: 27124)`,
}

func init() {
	rootCmd.AddCommand(configCmd)
}
