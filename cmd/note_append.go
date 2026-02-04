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
	appendContent string
)

var noteAppendCmd = &cobra.Command{
	Use:   "append <path>",
	Short: "Append content to a note",
	Long: `Append content to an existing note. If the note doesn't exist, it will be created.

Content can be provided via:
  - --content flag
  - stdin (piped input)

Examples:
  obsidian-cli note append "Daily/2025-12-03.md" --content "- New task"
  echo "- Another item" | obsidian-cli note append "Inbox/tasks.md"`,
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

		content := appendContent

		// Check for stdin if no content flag
		if content == "" {
			stat, _ := os.Stdin.Stat()
			if (stat.Mode() & os.ModeCharDevice) == 0 {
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

		if err := client.AppendNote(notePath, content); err != nil {
			formatter.Error(err)
			return err
		}

		if IsVerbose() {
			formatter.Printf("Appended to note: %s\n", notePath)
		}

		return nil
	},
}

func init() {
	noteCmd.AddCommand(noteAppendCmd)
	noteAppendCmd.Flags().StringVarP(&appendContent, "content", "c", "", "content to append (supports \\n for newlines)")
}
