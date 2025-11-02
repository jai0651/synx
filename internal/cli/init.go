package cli

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/commitai/commitai/internal/git"
	"github.com/rs/zerolog/log"
	"github.com/spf13/cobra"
)

func newInitCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "init",
		Short: "Initialize CommitAI Git hooks",
		Long: `Initialize CommitAI by setting up a Git prepare-commit-msg hook
that automatically generates commit messages from staged changes.`,
		RunE: runInit,
	}

	return cmd
}

func runInit(cmd *cobra.Command, args []string) error {
	log.Info().Msg("Initializing CommitAI Git hooks")

	// Check if we're in a git repository
	gitDir, err := git.FindGitDir()
	if err != nil {
		return fmt.Errorf("not in a git repository: %w", err)
	}

	hookPath := filepath.Join(gitDir, "hooks", "prepare-commit-msg")

	// Check if hook already exists
	if _, err := os.Stat(hookPath); err == nil {
		log.Warn().Str("path", hookPath).Msg("Hook already exists")
		return fmt.Errorf("Git hook already exists at %s. Remove it first or edit it manually", hookPath)
	}

	// Create the hook
	if err := git.InstallHook(hookPath); err != nil {
		return fmt.Errorf("failed to install hook: %w", err)
	}

	log.Info().Str("path", hookPath).Msg("Git hook installed successfully")
	fmt.Printf("✓ CommitAI hook installed at %s\n", hookPath)
	fmt.Println("Now you can use 'git commit' (without -m) to auto-generate commit messages!")

	return nil
}
