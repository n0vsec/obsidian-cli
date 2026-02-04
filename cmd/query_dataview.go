package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/n0v/obsidian-cli/internal/filter"
)

var queryDataviewCmd = &cobra.Command{
	Use:   "dataview <dql>",
	Short: "Execute a Dataview DQL query",
	Long: `Execute a Dataview DQL query against the vault.

Note: Only TABLE queries are supported by the API. TASK, LIST, and CALENDAR
queries are not supported.

For tasks, use TABLE with file.tasks and filter with jq:
  obsidian-cli --format json query dataview 'TABLE file.tasks WHERE file.tasks' | \
    jq '[.[] | {file: .filename, tasks: [.result."file.tasks"[]? | select(.completed == false) | .text]}]'

The Dataview plugin must be installed in Obsidian for this to work.

Examples:
  obsidian-cli query dataview 'TABLE file.name FROM "" LIMIT 10'
  obsidian-cli query dataview 'TABLE file.name, tags FROM "Projects" WHERE status = "active"'
  obsidian-cli query dataview 'TABLE file.mtime FROM "" SORT file.mtime DESC LIMIT 5'`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		dql := args[0]
		client := GetAPIClient()
		formatter := NewFormatter()

		// Check for unsupported query types and provide helpful error
		dqlUpper := strings.ToUpper(strings.TrimSpace(dql))
		if strings.HasPrefix(dqlUpper, "TASK") {
			return fmt.Errorf("TASK queries are not supported by the API (only TABLE queries work)\n\nFor tasks, try:\n  obsidian-cli --format json query dataview 'TABLE file.tasks WHERE file.tasks' | \\\n    jq '[.[] | {file: .filename, tasks: [.result.\"file.tasks\"[]? | select(.completed == false) | .text]}]'")
		}
		if strings.HasPrefix(dqlUpper, "LIST") {
			return fmt.Errorf("LIST queries are not supported by the API (only TABLE queries work)\n\nTry converting to TABLE:\n  obsidian-cli query dataview 'TABLE file.name FROM \"Projects\"'")
		}
		if strings.HasPrefix(dqlUpper, "CALENDAR") {
			return fmt.Errorf("CALENDAR queries are not supported by the API (only TABLE queries work)")
		}

		results, err := client.QueryDataview(dql)
		if err != nil {
			formatter.Error(err)
			return err
		}

		// Apply path filtering to results
		if pathFilter := GetPathFilter(); pathFilter != nil {
			results = filterDataviewResults(results, pathFilter)
		}

		return formatter.Output(results)
	},
}

// filterDataviewResults filters Dataview query results by path.
// It extracts the filename from each result and only keeps results
// where the path is allowed by the filter. Items without a filename
// are excluded (fail-closed for security).
func filterDataviewResults(results interface{}, pathFilter *filter.PathFilter) interface{} {
	// Type assert to slice - if not an array, return as-is
	// (might be nil, empty, or error response)
	arr, ok := results.([]interface{})
	if !ok {
		return results
	}

	var filtered []interface{}
	for _, item := range arr {
		obj, ok := item.(map[string]interface{})
		if !ok {
			// Not an object, skip (fail-closed)
			continue
		}

		filename, ok := obj["filename"].(string)
		if !ok || filename == "" {
			// No filename field or empty, skip (fail-closed)
			continue
		}

		if pathFilter.IsAllowed(filename) {
			filtered = append(filtered, item)
		}
	}

	return filtered
}

func init() {
	queryCmd.AddCommand(queryDataviewCmd)
}
