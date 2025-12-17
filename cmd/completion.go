package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var completionCmd = &cobra.Command{
	Use:   "completion [bash|zsh|fish|powershell]",
	Short: "Generate shell completion scripts",
	Long: `Generate shell completion scripts for obsidian-cli.

To load completions:

Bash:
  $ source <(obsidian-cli completion bash)
  # To load completions for each session, add to your ~/.bashrc:
  # source <(obsidian-cli completion bash)

Zsh:
  $ source <(obsidian-cli completion zsh)
  # To load completions for each session, add to your ~/.zshrc:
  # source <(obsidian-cli completion zsh)

  # If shell completion is not already enabled in your environment,
  # you may need to enable it by adding this to your ~/.zshrc:
  # autoload -Uz compinit && compinit

Fish:
  $ obsidian-cli completion fish | source
  # To load completions for each session, run:
  # obsidian-cli completion fish > ~/.config/fish/completions/obsidian-cli.fish

PowerShell:
  PS> obsidian-cli completion powershell | Out-String | Invoke-Expression
  # To load completions for every new session, run:
  # obsidian-cli completion powershell >> $PROFILE
`,
	DisableFlagsInUseLine: true,
	ValidArgs:             []string{"bash", "zsh", "fish", "powershell"},
	Args:                  cobra.MatchAll(cobra.ExactArgs(1), cobra.OnlyValidArgs),
	Run: func(cmd *cobra.Command, args []string) {
		switch args[0] {
		case "bash":
			rootCmd.GenBashCompletion(os.Stdout)
		case "zsh":
			rootCmd.GenZshCompletion(os.Stdout)
		case "fish":
			rootCmd.GenFishCompletion(os.Stdout, true)
		case "powershell":
			rootCmd.GenPowerShellCompletionWithDesc(os.Stdout)
		}
	},
}

func init() {
	rootCmd.AddCommand(completionCmd)
}
