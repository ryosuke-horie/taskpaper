package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var completionCmd = &cobra.Command{
	Use:   "completion [bash|zsh|fish|powershell]",
	Short: "Generate completion script",
	Long: `To load completions:

Bash:

  $ source <(tp completion bash)

  # To load completions for each session, execute once:
  # Linux:
  $ tp completion bash > /etc/bash_completion.d/tp
  # macOS:
  $ tp completion bash > $(brew --prefix)/etc/bash_completion.d/tp

Zsh:

  # If shell completion is not already enabled in your environment,
  # you will need to enable it.  You can execute the following once:

  $ echo "autoload -U compinit; compinit" >> ~/.zshrc

  # To load completions for each session, execute once:
  $ tp completion zsh > "${fpath[1]}/_tp"

  # You will need to start a new shell for this setup to take effect.

Fish:

  $ tp completion fish | source

  # To load completions for each session, execute once:
  $ tp completion fish > ~/.config/fish/completions/tp.fish

PowerShell:

  PS> tp completion powershell | Out-String | Invoke-Expression

  # To load completions for every new session, run:
  PS> tp completion powershell > tp.ps1
  # and source this file from your PowerShell profile.
`,
	DisableFlagsInUseLine: true,
	ValidArgs:             []string{"bash", "zsh", "fish", "powershell"},
	Args:                  cobra.MatchAll(cobra.ExactArgs(1), cobra.OnlyValidArgs),
	Run: func(cmd *cobra.Command, args []string) {
		var err error
		switch args[0] {
		case "bash":
			err = cmd.Root().GenBashCompletion(os.Stdout)
		case "zsh":
			err = cmd.Root().GenZshCompletion(os.Stdout)
		case "fish":
			err = cmd.Root().GenFishCompletion(os.Stdout, true)
		case "powershell":
			err = cmd.Root().GenPowerShellCompletionWithDesc(os.Stdout)
		}
		if err != nil {
			cmd.PrintErrf("Error generating completion script: %v\n", err)
			os.Exit(1)
		}
	},
}

func init() {
	rootCmd.AddCommand(completionCmd)
}
