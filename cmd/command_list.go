package cmd

import (
	"strings"

	"github.com/spf13/cobra"
)

var commandListFilter string

var commandListCmd = &cobra.Command{
	Use:   "list",
	Short: "List available Obsidian commands",
	Long: `List all available commands that can be executed in Obsidian.

Use --filter to search for commands by name or ID.

Examples:
  obsidian-cli command list
  obsidian-cli command list --filter "daily"
  obsidian-cli --format json command list | jq '.[].id'`,
	RunE: func(cmd *cobra.Command, args []string) error {
		client := GetAPIClient()
		formatter := NewFormatter()

		commands, err := client.ListCommands()
		if err != nil {
			formatter.Error(err)
			return err
		}

		// Apply filter if specified
		if commandListFilter != "" {
			filter := strings.ToLower(commandListFilter)
			filtered := commands[:0]
			for _, c := range commands {
				if strings.Contains(strings.ToLower(c.ID), filter) ||
					strings.Contains(strings.ToLower(c.Name), filter) {
					filtered = append(filtered, c)
				}
			}
			commands = filtered
		}

		// JSON/JSONL output
		if GetOutputFormat() == "json" || GetOutputFormat() == "jsonl" {
			return formatter.Output(commands)
		}

		// Table output for text/markdown
		if len(commands) == 0 {
			formatter.Print("No commands found")
			return nil
		}

		headers := []string{"ID", "Name"}
		rows := make([][]string, len(commands))
		for i, c := range commands {
			rows[i] = []string{c.ID, c.Name}
		}
		formatter.OutputTable(headers, rows)

		return nil
	},
}

func init() {
	commandCmd.AddCommand(commandListCmd)
	commandListCmd.Flags().StringVar(&commandListFilter, "filter", "",
		"filter commands by name or ID (case-insensitive)")
}
