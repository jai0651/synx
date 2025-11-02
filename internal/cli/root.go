package cli

import (
	"github.com/spf13/cobra"
)

// NewRootCmd creates and returns the root command
func NewRootCmd(version, commit, date string) *cobra.Command {
	rootCmd := &cobra.Command{
		Use:   "synx",
		Short: "Synx – your intelligent terminal copilot",
		Long: `Synx is an intelligent CLI companion that helps you with terminal commands,
git commits, and contextual suggestions powered by AI.

It supports multiple LLM providers (OpenAI, Anthropic, OpenRouter)
and securely stores API keys with encryption.`,
		Version: version,
	}

	// Add subcommands
	rootCmd.AddCommand(newInitCmd())
	rootCmd.AddCommand(newConfigCmd())
	rootCmd.AddCommand(newGenerateCmd())
	rootCmd.AddCommand(newCompletionCmd())
	rootCmd.AddCommand(newSuggestCmd())
	rootCmd.AddCommand(newDaemonCmd())
	rootCmd.AddCommand(newVersionCmd(version, commit, date))

	return rootCmd
}
