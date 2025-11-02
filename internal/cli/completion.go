package cli

import (
	"github.com/spf13/cobra"
)

func newCompletionCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "completion [bash|zsh|fish|powershell]",
		Short: "Generate shell completion scripts",
		Long: `Generate shell completion scripts for synx.

To load completions:

Bash:
  $ source <(synx completion bash)

  # To load completions for each session, execute once:
  # Linux:
  $ synx completion bash > /etc/bash_completion.d/synx
  # macOS:
  $ synx completion bash > /usr/local/etc/bash_completion.d/synx

Zsh:
  # If shell completion is not already enabled in your environment,
  # you will need to enable it.  You can execute the following once:
  $ echo "autoload -U compinit; compinit" >> ~/.zshrc

  # To load completions for each session, execute once:
  $ synx completion zsh > "${fpath[1]}/_synx"

  # You will need to start a new shell for this setup to take effect.

Fish:
  $ synx completion fish | source

  # To load completions for each session, execute once:
  $ synx completion fish > ~/.config/fish/completions/synx.fish

PowerShell:
  PS> synx completion powershell | Out-String | Invoke-Expression

  # To load completions for each session, execute once:
  PS> synx completion powershell > synx.ps1
  # and source this file from your PowerShell profile.`,
		DisableFlagsInUseLine: true,
		ValidArgs:             []string{"bash", "zsh", "fish", "powershell"},
		Args:                  cobra.ExactValidArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			switch args[0] {
			case "bash":
				cmd.Root().GenBashCompletion(cmd.OutOrStdout())
			case "zsh":
				cmd.Root().GenZshCompletion(cmd.OutOrStdout())
			case "fish":
				cmd.Root().GenFishCompletion(cmd.OutOrStdout(), true)
			case "powershell":
				cmd.Root().GenPowerShellCompletion(cmd.OutOrStdout())
			}
		},
	}
	return cmd
}

