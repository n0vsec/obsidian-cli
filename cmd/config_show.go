package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	showSecrets bool
)

var configShowCmd = &cobra.Command{
	Use:   "show",
	Short: "Display current configuration",
	Long: `Display the current configuration settings.

Shows merged configuration from config file, environment variables, and flags.
API keys are masked by default; use --show-secrets to reveal them.`,
	RunE: runConfigShow,
}

func init() {
	configCmd.AddCommand(configShowCmd)
	configShowCmd.Flags().BoolVar(&showSecrets, "show-secrets", false, "show API keys in output")
}

func runConfigShow(cmd *cobra.Command, args []string) error {
	formatter := NewFormatter()

	// Build config map
	config := map[string]interface{}{
		"config_file": viper.ConfigFileUsed(),
		"profile":     viper.GetString("profile"),
		"api": map[string]interface{}{
			"host":       viper.GetString("api.host"),
			"port":       viper.GetInt("api.port"),
			"protocol":   viper.GetString("api.protocol"),
			"verify_ssl": viper.GetBool("api.verify_ssl"),
		},
		"output": map[string]interface{}{
			"format": viper.GetString("output.format"),
			"color":  viper.GetBool("output.color"),
		},
	}

	// Handle API key (mask unless --show-secrets)
	apiKey := viper.GetString("api_key")
	if apiKey != "" {
		if showSecrets {
			config["api_key"] = apiKey
		} else {
			config["api_key"] = maskString(apiKey)
		}
	} else {
		config["api_key"] = "(not set)"
	}

	// Check for environment overrides
	envOverrides := []string{}
	if os.Getenv("OBSIDIAN_API_KEY") != "" {
		envOverrides = append(envOverrides, "OBSIDIAN_API_KEY")
	}
	if os.Getenv("OBSIDIAN_API_HOST") != "" {
		envOverrides = append(envOverrides, "OBSIDIAN_API_HOST")
	}
	if os.Getenv("OBSIDIAN_API_PORT") != "" {
		envOverrides = append(envOverrides, "OBSIDIAN_API_PORT")
	}
	if len(envOverrides) > 0 {
		config["env_overrides"] = envOverrides
	}

	format := GetOutputFormat()
	if format == "json" || format == "jsonl" {
		return formatter.Output(config)
	}

	// Text output
	fmt.Println("obsidian-cli configuration")
	fmt.Println(strings.Repeat("=", 40))

	if configFile := viper.ConfigFileUsed(); configFile != "" {
		fmt.Printf("Config file: %s\n", configFile)
	} else {
		fmt.Println("Config file: (none found)")
	}

	fmt.Printf("Profile: %s\n", viper.GetString("profile"))
	fmt.Println()

	fmt.Println("API Settings:")
	fmt.Printf("  Host:       %s\n", viper.GetString("api.host"))
	fmt.Printf("  Port:       %d\n", viper.GetInt("api.port"))
	fmt.Printf("  Protocol:   %s\n", viper.GetString("api.protocol"))
	fmt.Printf("  Verify SSL: %v\n", viper.GetBool("api.verify_ssl"))
	fmt.Printf("  API Key:    %s\n", config["api_key"])
	fmt.Println()

	fmt.Println("Output Settings:")
	fmt.Printf("  Format: %s\n", viper.GetString("output.format"))
	fmt.Printf("  Color:  %v\n", viper.GetBool("output.color"))

	if len(envOverrides) > 0 {
		fmt.Println()
		fmt.Printf("Environment overrides: %s\n", strings.Join(envOverrides, ", "))
	}

	return nil
}

// maskString masks all but the first 4 characters of a string
func maskString(s string) string {
	if len(s) <= 4 {
		return strings.Repeat("*", len(s))
	}
	return s[:4] + strings.Repeat("*", len(s)-4)
}
