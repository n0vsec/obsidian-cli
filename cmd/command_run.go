package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var commandRunCmd = &cobra.Command{
	Use:   "run <command-id>",
	Short: "Execute an Obsidian command",
	Long: `Execute an Obsidian command by its ID.

Use 'command list' to see available commands and their IDs.

Examples:
  obsidian-cli command run "daily-notes:goto-today"
  obsidian-cli command run "app:toggle-left-sidebar"
  obsidian-cli command run "editor:toggle-source"`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		commandID := args[0]
		client := GetAPIClient()
		formatter := NewFormatter()

		err := client.ExecuteCommand(commandID)
		if err != nil {
			formatter.Error(err)
			return err
		}

		// JSON output for success
		if GetOutputFormat() == "json" || GetOutputFormat() == "jsonl" {
			return formatter.Output(map[string]interface{}{
				"success":   true,
				"command":   commandID,
				"message":   "Command executed",
			})
		}

		formatter.Print(fmt.Sprintf("Executed: %s", commandID))
		return nil
	},
}

func init() {
	commandCmd.AddCommand(commandRunCmd)
}
