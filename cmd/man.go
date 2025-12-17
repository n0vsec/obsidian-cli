package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/cobra/doc"
)

var manCmd = &cobra.Command{
	Use:   "man [output-directory]",
	Short: "Generate man pages",
	Long: `Generate man pages for obsidian-cli and all subcommands.

The generated man pages will be placed in the specified directory.
If no directory is specified, they will be written to ./man/

Example:
  obsidian-cli man /usr/local/share/man/man1/
  obsidian-cli man ./docs/man/`,
	Args: cobra.MaximumNArgs(1),
	RunE: runMan,
}

func init() {
	rootCmd.AddCommand(manCmd)
}

func runMan(cmd *cobra.Command, args []string) error {
	outputDir := "./man"
	if len(args) > 0 {
		outputDir = args[0]
	}

	// Create output directory
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	// Set up man page header
	header := &doc.GenManHeader{
		Title:   "OBSIDIAN-CLI",
		Section: "1",
		Date:    &time.Time{},
		Source:  "obsidian-cli",
		Manual:  "User Commands",
	}

	// Generate man pages
	if err := doc.GenManTree(rootCmd, header, outputDir); err != nil {
		return fmt.Errorf("failed to generate man pages: %w", err)
	}

	// Count generated files
	files, err := filepath.Glob(filepath.Join(outputDir, "*.1"))
	if err != nil {
		return err
	}

	fmt.Printf("Generated %d man page(s) in %s\n", len(files), outputDir)
	fmt.Println("\nTo install system-wide (requires sudo):")
	fmt.Printf("  sudo cp %s/*.1 /usr/local/share/man/man1/\n", outputDir)
	fmt.Println("  sudo mandb")
	fmt.Println("\nThen view with:")
	fmt.Println("  man obsidian-cli")

	return nil
}
