package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/n0v/obsidian-cli/internal/api"
	"github.com/n0v/obsidian-cli/internal/filter"
)

var (
	deleteForce bool
)

var noteDeleteCmd = &cobra.Command{
	Use:   "delete <path>",
	Short: "Delete a note",
	Long: `Delete a note from the vault. The note will be moved to the Obsidian trash.

By default, confirmation is required. Use --force to skip confirmation.

Examples:
  obsidian-cli note delete "Archive/old-note.md"
  obsidian-cli note delete "Temp/scratch.md" --force`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		// Normalize path at entry point to prevent bypass attacks
		notePath := filter.NormalizePath(args[0])
		client := GetAPIClient()
		formatter := NewFormatter()

		// Check path filter
		if err := CheckPathAllowed(notePath); err != nil {
			if filter.IsAccessDenied(err) {
				formatter.Error(err)
				os.Exit(ExitAccessDenied)
			}
			formatter.Error(err)
			return err
		}

		// Confirm unless --force
		if !deleteForce {
			fmt.Fprintf(os.Stderr, "Delete note '%s'? [y/N]: ", notePath)
			reader := bufio.NewReader(os.Stdin)
			response, _ := reader.ReadString('\n')
			response = strings.ToLower(strings.TrimSpace(response))

			if response != "y" && response != "yes" {
				formatter.Print("Cancelled")
				return nil
			}
		}

		if err := client.DeleteNote(notePath); err != nil {
			if api.IsNotFound(err) {
				formatter.Error(err)
				os.Exit(ExitNotFound)
			}
			formatter.Error(err)
			return err
		}

		if IsVerbose() {
			formatter.Printf("Deleted note: %s\n", notePath)
		}

		return nil
	},
}

func init() {
	noteCmd.AddCommand(noteDeleteCmd)
	noteDeleteCmd.Flags().BoolVar(&deleteForce, "force", false, "skip confirmation prompt")
}
