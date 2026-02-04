package cmd

import (
	"bufio"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/n0v/obsidian-cli/internal/filter"
)

var (
	writeContent string
)

var noteWriteCmd = &cobra.Command{
	Use:   "write <path>",
	Short: "Create or replace a note",
	Long: `Create a new note or replace an existing note at the specified path.

Content can be provided via:
  - --content flag
  - stdin (piped input)

If the note already exists, it will be replaced.

Examples:
  obsidian-cli note write "Inbox/new.md" --content "# New Note\n\nContent here."
  echo "# From Stdin" | obsidian-cli note write "Inbox/piped.md"
  cat template.md | obsidian-cli note write "Projects/new-project.md"`,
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

		content := writeContent

		// Check for stdin if no content flag
		if content == "" {
			stat, _ := os.Stdin.Stat()
			if (stat.Mode() & os.ModeCharDevice) == 0 {
				// Data is being piped
				reader := bufio.NewReader(os.Stdin)
				data, err := io.ReadAll(reader)
				if err != nil {
					formatter.Error(err)
					return err
				}
				content = string(data)
			}
		}

		if content == "" {
			formatter.Error(ErrNoContent)
			return ErrNoContent
		}

		// Unescape newlines in content flag
		content = strings.ReplaceAll(content, "\\n", "\n")

		if err := client.CreateNote(notePath, content); err != nil {
			formatter.Error(err)
			return err
		}

		if IsVerbose() {
			formatter.Printf("Created note: %s\n", notePath)
		}

		return nil
	},
}

var ErrNoContent = &contentError{"no content provided: use --content flag or pipe content via stdin"}

type contentError struct {
	msg string
}

func (e *contentError) Error() string {
	return e.msg
}

func init() {
	noteCmd.AddCommand(noteWriteCmd)
	noteWriteCmd.Flags().StringVarP(&writeContent, "content", "c", "", "note content (supports \\n for newlines)")
}
