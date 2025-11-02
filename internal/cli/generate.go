package cli

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/commitai/commitai/internal/ai"
	"github.com/commitai/commitai/internal/config"
	"github.com/commitai/commitai/internal/git"
	"github.com/spf13/cobra"
)

func newGenerateCmd() *cobra.Command {
	var (
		insert        bool
		commitMsgFile string
	)

	cmd := &cobra.Command{
		Use:   "generate",
		Short: "Generate commit message from staged changes",
		Long: `Generate a semantic commit message from staged git changes using AI.
The message can be printed to stdout or inserted into a commit message file.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			if ctx == nil {
				ctx = context.Background()
			}

			// Load configuration
			cfgMgr, err := config.NewManager()
			if err != nil {
				return fmt.Errorf("failed to initialize config manager: %w", err)
			}

			cfg, err := cfgMgr.Load()
			if err != nil {
				return fmt.Errorf("failed to load configuration: %w", err)
			}

			// Check environment variable overrides
			if provider := os.Getenv("COMMITAI_PROVIDER"); provider != "" {
				cfg.Provider = provider
			}
			if apiKey := os.Getenv("COMMITAI_API_KEY"); apiKey != "" {
				cfg.APIKey = apiKey
			}
			if model := os.Getenv("COMMITAI_MODEL"); model != "" {
				cfg.Model = model
			}

			if cfg == nil || cfg.APIKey == "" {
				return fmt.Errorf("configuration not found. Run 'commitai config set' first or set COMMITAI_API_KEY environment variable")
			}

			// Get staged diff
			diff, err := git.GetStagedDiff()
			if err != nil {
				return fmt.Errorf("failed to get staged diff: %w", err)
			}

			if diff == "" {
				return fmt.Errorf("no staged changes found. Use 'git add' to stage files first")
			}

			// Initialize AI client
			client, err := ai.NewClient(cfg.Provider, cfg.APIKey)
			if err != nil {
				return fmt.Errorf("failed to initialize AI client: %w", err)
			}

			// Generate commit message
			message, err := client.GenerateCommitMessage(ctx, diff, cfg.Model)
			if err != nil {
				return fmt.Errorf("failed to generate commit message: %w", err)
			}

			message = strings.TrimSpace(message)

			// Validate that we got a message
			if message == "" {
				return fmt.Errorf("generated commit message is empty")
			}

			// Ensure single line and limit to 20 words
			message = ensureSingleLine(message)
			message = limitToMaxWords(message, 20)

			// Always print the generated message to stdout
			fmt.Println(message)

			// Insert into commit message file if requested (used by Git hooks)
			if insert && commitMsgFile != "" {
				if err := git.InsertCommitMessage(commitMsgFile, message); err != nil {
					return fmt.Errorf("failed to insert commit message: %w", err)
				}
			}

			return nil
		},
	}

	cmd.Flags().BoolVarP(&insert, "insert", "i", false, "Insert message into commit message file")
	cmd.Flags().StringVarP(&commitMsgFile, "file", "f", "", "Path to commit message file (used with --insert)")

	return cmd
}

// ensureSingleLine converts multi-line message to single line
func ensureSingleLine(message string) string {
	// Replace newlines and multiple spaces with single space
	message = strings.ReplaceAll(message, "\n", " ")
	message = strings.ReplaceAll(message, "\r", " ")
	// Collapse multiple spaces to single space
	for strings.Contains(message, "  ") {
		message = strings.ReplaceAll(message, "  ", " ")
	}
	return strings.TrimSpace(message)
}

// limitToMaxWords truncates message to maximum word count
func limitToMaxWords(message string, maxWords int) string {
	words := strings.Fields(message)
	if len(words) <= maxWords {
		return strings.Join(words, " ")
	}
	// Return first maxWords words
	return strings.Join(words[:maxWords], " ")
}
