package cmd

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/n0v/obsidian-cli/internal/api"
	"github.com/n0v/obsidian-cli/internal/filter"
)

var noteListCmd = &cobra.Command{
	Use:   "list [path]",
	Short: "List notes in a directory",
	Long: `List files and directories in the vault.

If no path is provided, lists the vault root.
Directories are indicated with a trailing slash.

Examples:
  obsidian-cli note list
  obsidian-cli note list "Projects/"
  obsidian-cli --format json note list "Daily/" | jq '.[]'`,
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		dirPath := ""
		if len(args) > 0 {
			// Normalize path at entry point to prevent bypass attacks
			dirPath = filter.NormalizePath(args[0])
		}

		client := GetAPIClient()
		formatter := NewFormatter()

		entries, err := client.ListDirectory(dirPath)
		if err != nil {
			if api.IsNotFound(err) {
				formatter.Error(err)
				os.Exit(ExitNotFound)
			}
			formatter.Error(err)
			return err
		}

		// Apply path filtering - build full paths for filter check
		if pathFilter := GetPathFilter(); pathFilter != nil {
			var filtered []string
			for _, entry := range entries {
				fullPath := entry
				if dirPath != "" {
					fullPath = filepath.Join(dirPath, entry)
				}
				// Normalize: remove trailing slash for filter check
				checkPath := strings.TrimSuffix(fullPath, "/")
				if pathFilter.IsAllowed(checkPath) {
					filtered = append(filtered, entry)
				}
			}
			entries = filtered
		}

		// For JSON output, return structured data
		if GetOutputFormat() == "json" || GetOutputFormat() == "jsonl" {
			type listEntry struct {
				Name string `json:"name"`
				Path string `json:"path"`
				Type string `json:"type"`
			}

			structured := make([]listEntry, len(entries))
			for i, entry := range entries {
				isDir := strings.HasSuffix(entry, "/")
				name := strings.TrimSuffix(entry, "/")
				entryType := "file"
				if isDir {
					entryType = "directory"
				}

				fullPath := entry
				if dirPath != "" {
					fullPath = filepath.Join(dirPath, entry)
					if isDir {
						fullPath += "/"
					}
				}

				structured[i] = listEntry{
					Name: name,
					Path: fullPath,
					Type: entryType,
				}
			}
			return formatter.Output(structured)
		}

		// Text output - just list entries
		for _, entry := range entries {
			formatter.Print(entry)
		}

		return nil
	},
}

func init() {
	noteCmd.AddCommand(noteListCmd)
}
