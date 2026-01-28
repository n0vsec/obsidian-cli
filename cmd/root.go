package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"github.com/n0v/obsidian-cli/internal/api"
	"github.com/n0v/obsidian-cli/internal/filter"
	"github.com/n0v/obsidian-cli/internal/output"
)

// Exit codes
const (
	ExitSuccess      = 0
	ExitError        = 1
	ExitNotFound     = 2
	ExitConfigError  = 3
	ExitAPIError     = 4
	ExitAccessDenied = 5
)

var (
	cfgFile    string
	profile    string
	format     string
	verbose    bool
	noFilter   bool
	apiClient  *api.Client
	pathFilter *filter.PathFilter

	// Version info set at build time
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

// SetVersionInfo sets the version information from main
func SetVersionInfo(v, c, d string) {
	version = v
	commit = c
	date = d
	rootCmd.Version = version
}

var rootCmd = &cobra.Command{
	Use:   "obsidian-cli",
	Short: "CLI for interacting with Obsidian vaults",
	Long: `obsidian-cli is a command-line interface for managing Obsidian notes,
executing searches, running Dataview queries, and more via the Local REST API plugin.

Example usage:
  obsidian-cli note list
  obsidian-cli note read "Daily/2025-12-03.md"
  obsidian-cli note write "Inbox/new.md" --content "# New Note"
  obsidian-cli --format json note list | jq '.[]'`,
	PersistentPreRunE: persistentPreRunE,
	SilenceUsage:      true,
}

func persistentPreRunE(cmd *cobra.Command, args []string) error {
	// Commands that don't need any initialization
	skipAllCommands := map[string]bool{
		"completion": true,
		"help":       true,
		"man":        true,
	}
	if skipAllCommands[cmd.Name()] {
		return nil
	}

	// Also skip for root command with no subcommand (showing help)
	if cmd.Name() == "obsidian-cli" && len(args) == 0 {
		return nil
	}

	// Commands that need filters but not API client
	filterOnlyCommands := map[string]bool{
		"filter": true,
		"check":  true,
		"show":   true,
	}

	// Commands that don't need API client at all
	skipAPICommands := map[string]bool{
		"config": true,
		"init":   true,
	}

	// Check if parent is filter command
	isFilterCmd := filterOnlyCommands[cmd.Name()]
	if cmd.Parent() != nil && cmd.Parent().Name() == "filter" {
		isFilterCmd = true
	}

	// Initialize filters for filter commands
	if isFilterCmd && !noFilter {
		if err := initFilters(); err != nil {
			if verbose {
				fmt.Fprintf(os.Stderr, "Warning: failed to load filters: %v\n", err)
			}
		}
		return nil
	}

	// Skip API client init for config commands
	if skipAPICommands[cmd.Name()] {
		return nil
	}

	return initClient()
}

// Execute runs the root command
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(ExitError)
	}
}

func init() {
	cobra.OnInitialize(initConfig)

	// Global persistent flags
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "",
		"config file (default: ~/.config/obsidian-cli/config.yaml)")
	rootCmd.PersistentFlags().StringVarP(&profile, "profile", "p", "default",
		"profile to use from config")
	rootCmd.PersistentFlags().StringVarP(&format, "format", "f", "text",
		"output format: json, jsonl, text, markdown")
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false,
		"verbose output")

	// API connection flags
	rootCmd.PersistentFlags().String("host", "127.0.0.1", "API host")
	rootCmd.PersistentFlags().Int("port", 27124, "API port")
	rootCmd.PersistentFlags().String("protocol", "https", "API protocol (http/https)")
	rootCmd.PersistentFlags().String("api-key", "", "API key (or use OBSIDIAN_API_KEY env var)")
	rootCmd.PersistentFlags().Bool("verify-ssl", false, "verify SSL certificate")

	// Path filtering flags
	rootCmd.PersistentFlags().BoolVar(&noFilter, "no-filter", false, "disable path filtering")
	rootCmd.PersistentFlags().String("vault-path", "", "vault path for loading .obsidian-cli-ignore")

	// Bind flags to Viper
	viper.BindPFlag("profile", rootCmd.PersistentFlags().Lookup("profile"))
	viper.BindPFlag("output.format", rootCmd.PersistentFlags().Lookup("format"))
	viper.BindPFlag("api.host", rootCmd.PersistentFlags().Lookup("host"))
	viper.BindPFlag("api.port", rootCmd.PersistentFlags().Lookup("port"))
	viper.BindPFlag("api.protocol", rootCmd.PersistentFlags().Lookup("protocol"))
	viper.BindPFlag("api_key", rootCmd.PersistentFlags().Lookup("api-key"))
	viper.BindPFlag("api.verify_ssl", rootCmd.PersistentFlags().Lookup("verify-ssl"))
	viper.BindPFlag("vault_path", rootCmd.PersistentFlags().Lookup("vault-path"))
}

func initConfig() {
	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else {
		home, err := os.UserHomeDir()
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error finding home directory:", err)
			os.Exit(ExitConfigError)
		}

		configPath := filepath.Join(home, ".config", "obsidian-cli")

		// Create config directory if needed
		if err := os.MkdirAll(configPath, 0755); err != nil {
			fmt.Fprintln(os.Stderr, "Error creating config directory:", err)
			os.Exit(ExitConfigError)
		}

		viper.AddConfigPath(configPath)
		viper.SetConfigType("yaml")
		viper.SetConfigName("config")
	}

	// Environment variable binding
	viper.SetEnvPrefix("OBSIDIAN")
	viper.AutomaticEnv()
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	// Set defaults
	viper.SetDefault("api.host", "127.0.0.1")
	viper.SetDefault("api.port", 27124)
	viper.SetDefault("api.protocol", "https")
	viper.SetDefault("api.verify_ssl", false)
	viper.SetDefault("output.format", "text")
	viper.SetDefault("output.color", true)

	// Read config file (ignore not found)
	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			if verbose {
				fmt.Fprintln(os.Stderr, "Warning: error reading config:", err)
			}
		}
	} else if verbose {
		fmt.Fprintln(os.Stderr, "Using config file:", viper.ConfigFileUsed())
	}

	// Apply profile-specific settings
	profileName := viper.GetString("profile")
	if sub := viper.Sub(profileName); sub != nil {
		for k, v := range sub.AllSettings() {
			viper.Set(k, v)
		}
	}
}

func initClient() error {
	apiKey := viper.GetString("api_key")
	if apiKey == "" {
		return fmt.Errorf("API key required: set OBSIDIAN_API_KEY environment variable or use --api-key flag")
	}

	host := viper.GetString("api.host")
	port := viper.GetInt("api.port")
	protocol := viper.GetString("api.protocol")
	verifySSL := viper.GetBool("api.verify_ssl")

	apiClient = api.NewClient(host, port, protocol, apiKey, verifySSL)

	if verbose {
		fmt.Fprintf(os.Stderr, "Connecting to %s://%s:%d\n", protocol, host, port)
	}

	// Load path filters unless disabled
	if !noFilter {
		if err := initFilters(); err != nil {
			if verbose {
				fmt.Fprintf(os.Stderr, "Warning: failed to load filters: %v\n", err)
			}
			// Non-fatal - continue without filters
		}
	}

	return nil
}

func initFilters() error {
	// Load filter config from viper
	var cfg *filter.Config
	if viper.IsSet("filters") {
		cfg = &filter.Config{
			Deny:  viper.GetStringSlice("filters.deny"),
			Allow: viper.GetStringSlice("filters.allow"),
		}
	}

	// Get vault path for loading .obsidian-cli-ignore
	vaultPath := viper.GetString("vault_path")

	// Load and merge filters
	f, err := filter.LoadFilters(cfg, vaultPath)
	if err != nil {
		return err
	}

	pathFilter = f

	if verbose && pathFilter != nil && !pathFilter.Empty() {
		fmt.Fprintf(os.Stderr, "Path filter active: %d deny, %d allow patterns\n",
			len(pathFilter.DenyPatterns()), len(pathFilter.AllowPatterns()))
	}

	return nil
}

// GetAPIClient returns the initialized API client
func GetAPIClient() *api.Client {
	return apiClient
}

// GetOutputFormat returns the configured output format
func GetOutputFormat() string {
	return viper.GetString("output.format")
}

// NewFormatter creates a new output formatter with the configured format
func NewFormatter() *output.Formatter {
	return output.NewFormatter(GetOutputFormat())
}

// IsVerbose returns whether verbose mode is enabled
func IsVerbose() bool {
	return verbose
}

// GetPathFilter returns the initialized path filter (may be nil)
func GetPathFilter() *filter.PathFilter {
	return pathFilter
}

// CheckPathAllowed returns an error if the path is denied by filters.
// Returns nil if allowed or if no filter is active.
func CheckPathAllowed(path string) error {
	if pathFilter == nil {
		return nil
	}
	if pathFilter.IsAllowed(path) {
		return nil
	}
	pattern := pathFilter.WhyDenied(path)
	return &filter.AccessDeniedError{Path: path, Pattern: pattern}
}

// FilterPaths filters a slice of paths, returning only allowed paths.
// If no filter is active, returns the input unchanged.
func FilterPaths(paths []string) []string {
	if pathFilter == nil {
		return paths
	}

	var allowed []string
	for _, p := range paths {
		if pathFilter.IsAllowed(p) {
			allowed = append(allowed, p)
		}
	}
	return allowed
}
