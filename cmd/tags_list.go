package cmd

import (
	"fmt"
	"sort"
	"strings"

	"github.com/spf13/cobra"
)

var tagsListSort string

var tagsListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all tags in the vault",
	Long: `List all tags found in the vault by scanning note frontmatter.

Note: This scans all markdown files and extracts tags from frontmatter.
For large vaults, this may take a moment.

Examples:
  obsidian-cli tags list
  obsidian-cli tags list --sort count
  obsidian-cli --format json tags list | jq '.[] | select(.count > 5)'`,
	RunE: func(cmd *cobra.Command, args []string) error {
		client := GetAPIClient()
		formatter := NewFormatter()

		// Get all files in vault
		files, err := client.ListDirectory("")
		if err != nil {
			formatter.Error(err)
			return err
		}

		// Apply path filter to respect deny rules
		files = FilterPaths(files)

		// Collect tags from all markdown files
		tagCounts := make(map[string]int)

		for _, file := range files {
			if !strings.HasSuffix(file, ".md") {
				continue
			}

			note, err := client.GetNote(file)
			if err != nil {
				// Skip files we can't read
				continue
			}

			// Extract tags from frontmatter
			if note.Frontmatter != nil {
				if tags, ok := note.Frontmatter["tags"]; ok {
					switch t := tags.(type) {
					case []interface{}:
						for _, tag := range t {
							if s, ok := tag.(string); ok {
								// Normalize: remove leading # if present
								s = strings.TrimPrefix(s, "#")
								tagCounts[s]++
							}
						}
					case string:
						// Single tag as string, normalize
						t = strings.TrimPrefix(t, "#")
						tagCounts[t]++
					}
				}
			}

			// Also check inline tags from the note tags field
			for _, tag := range note.Tags {
				// Normalize: remove leading # if present
				tag = strings.TrimPrefix(tag, "#")
				tagCounts[tag]++
			}
		}

		if len(tagCounts) == 0 {
			if GetOutputFormat() == "json" || GetOutputFormat() == "jsonl" {
				return formatter.Output([]interface{}{})
			}
			formatter.Print("No tags found")
			return nil
		}

		// Build sorted result
		type tagEntry struct {
			Tag   string `json:"tag"`
			Count int    `json:"count"`
		}

		entries := make([]tagEntry, 0, len(tagCounts))
		for tag, count := range tagCounts {
			entries = append(entries, tagEntry{Tag: tag, Count: count})
		}

		// Sort based on flag
		switch tagsListSort {
		case "count":
			sort.Slice(entries, func(i, j int) bool {
				if entries[i].Count != entries[j].Count {
					return entries[i].Count > entries[j].Count
				}
				return entries[i].Tag < entries[j].Tag
			})
		default: // alphabetical
			sort.Slice(entries, func(i, j int) bool {
				return entries[i].Tag < entries[j].Tag
			})
		}

		// JSON/JSONL output
		if GetOutputFormat() == "json" || GetOutputFormat() == "jsonl" {
			return formatter.Output(entries)
		}

		// Table output
		headers := []string{"Tag", "Count"}
		rows := make([][]string, len(entries))
		for i, e := range entries {
			rows[i] = []string{e.Tag, fmt.Sprintf("%d", e.Count)}
		}
		formatter.OutputTable(headers, rows)

		return nil
	},
}

func init() {
	tagsCmd.AddCommand(tagsListCmd)
	tagsListCmd.Flags().StringVar(&tagsListSort, "sort", "alpha",
		"sort order: alpha (alphabetical) or count (by usage)")
}
