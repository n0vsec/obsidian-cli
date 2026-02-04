package cmd

import (
	"os"

	"github.com/spf13/cobra"

	"github.com/n0v/obsidian-cli/internal/api"
	"github.com/n0v/obsidian-cli/internal/filter"
)

var (
	readRaw bool
)

var noteReadCmd = &cobra.Command{
	Use:   "read <path>",
	Short: "Read a note from the vault",
	Long: `Retrieve the contents of a note by its path in the vault.

The path should be relative to the vault root. The .md extension is optional.

Examples:
  obsidian-cli note read "Daily/2025-12-03.md"
  obsidian-cli note read "Projects/my-project"
  obsidian-cli --format json note read "Notes/example.md"`,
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

		if readRaw {
			// Get raw content only
			content, err := client.GetNoteContent(notePath)
			if err != nil {
				if api.IsNotFound(err) {
					formatter.Error(err)
					os.Exit(ExitNotFound)
				}
				formatter.Error(err)
				return err
			}
			formatter.Print(content)
			return nil
		}

		// Get note with metadata
		note, err := client.GetNote(notePath)
		if err != nil {
			if api.IsNotFound(err) {
				formatter.Error(err)
				os.Exit(ExitNotFound)
			}
			formatter.Error(err)
			return err
		}

		return formatter.Output(note)
	},
}

func init() {
	noteCmd.AddCommand(noteReadCmd)
	noteReadCmd.Flags().BoolVar(&readRaw, "raw", false, "output raw markdown content only")
}
