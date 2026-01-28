package cmd

import (
	"crypto/tls"
	"encoding/json"
	"fmt"
	"time"

	"github.com/go-resty/resty/v2"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// OmnisearchResult represents a result from Omnisearch
type OmnisearchResult struct {
	Score      float64  `json:"score"`
	Path       string   `json:"path"`
	Basename   string   `json:"basename"`
	FoundWords []string `json:"foundWords"`
	Content    string   `json:"content,omitempty"`
}

var searchOmnisearchCmd = &cobra.Command{
	Use:   "omnisearch <query>",
	Short: "Semantic search via Omnisearch",
	Long: `Search using Omnisearch's semantic search capabilities.

Requires the Omnisearch plugin with HTTP server enabled (port 51736 by default).

To enable Omnisearch HTTP server:
  1. Open Obsidian Settings
  2. Go to Omnisearch settings
  3. Enable "HTTP server"

Examples:
  obsidian-cli search omnisearch "relevant context for project"
  obsidian-cli search omnisearch "memory vault patterns"`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		query := args[0]
		formatter := NewFormatter()

		// Get Omnisearch configuration
		host := viper.GetString("omnisearch.host")
		if host == "" {
			host = "127.0.0.1"
		}
		port := viper.GetInt("omnisearch.port")
		if port == 0 {
			port = 51736
		}

		// Create a client for Omnisearch
		client := resty.New().
			SetBaseURL(fmt.Sprintf("http://%s:%d", host, port)).
			SetTimeout(10 * time.Second).
			SetTLSClientConfig(&tls.Config{InsecureSkipVerify: true})

		var results []OmnisearchResult
		resp, err := client.R().
			SetQueryParam("q", query).
			SetResult(&results).
			Get("/search")

		if err != nil {
			formatter.Error(fmt.Errorf("omnisearch not available: %w (ensure HTTP server is enabled in Omnisearch settings)", err))
			return err
		}

		if resp.IsError() {
			var errMsg map[string]interface{}
			if json.Unmarshal(resp.Body(), &errMsg) == nil {
				formatter.Error(fmt.Errorf("omnisearch error: %v", errMsg))
			} else {
				formatter.Error(fmt.Errorf("omnisearch error: %s", resp.Status()))
			}
			return fmt.Errorf("omnisearch request failed")
		}

		// Filter results by path
		if pathFilter := GetPathFilter(); pathFilter != nil {
			var filtered []OmnisearchResult
			for _, r := range results {
				if pathFilter.IsAllowed(r.Path) {
					filtered = append(filtered, r)
				}
			}
			results = filtered
		}

		if len(results) == 0 {
			formatter.Print("No results found")
			return nil
		}

		// For JSON output, return full results
		if GetOutputFormat() == "json" || GetOutputFormat() == "jsonl" {
			return formatter.Output(results)
		}

		// Text output
		for _, result := range results {
			formatter.Printf("\n%s (score: %.2f)\n", result.Path, result.Score)
			if len(result.FoundWords) > 0 {
				formatter.Printf("  Found: %v\n", result.FoundWords)
			}
		}

		return nil
	},
}

func init() {
	searchCmd.AddCommand(searchOmnisearchCmd)
	// Allow queries starting with '-'
	searchOmnisearchCmd.Flags().SetInterspersed(false)

	// Omnisearch connection flags
	searchOmnisearchCmd.Flags().String("omnisearch-host", "", "Omnisearch host (default: 127.0.0.1, use [::1] for IPv6)")
	searchOmnisearchCmd.Flags().Int("omnisearch-port", 0, "Omnisearch port (default: 51736)")
	viper.BindPFlag("omnisearch.host", searchOmnisearchCmd.Flags().Lookup("omnisearch-host"))
	viper.BindPFlag("omnisearch.port", searchOmnisearchCmd.Flags().Lookup("omnisearch-port"))
}
