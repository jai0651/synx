package cli

import (
	"github.com/spf13/cobra"
)

// NewRootCmd creates and returns the root command
func NewRootCmd(version, commit, date string) *cobra.Command {
	rootCmd := &cobra.Command{
		Use:   "commitai",
		Short: "AI-powered semantic commit message generator",
		Long: `CommitAI is a secure CLI tool that integrates with Git hooks
to auto-generate semantic commit messages using AI.

It supports multiple LLM providers (OpenAI, Anthropic, OpenRouter)
and securely stores API keys with encryption.`,
		Version: version,
	}

	// Add subcommands
	rootCmd.AddCommand(newInitCmd())
	rootCmd.AddCommand(newConfigCmd())
	rootCmd.AddCommand(newGenerateCmd())
	rootCmd.AddCommand(newVersionCmd(version, commit, date))

	return rootCmd
}
