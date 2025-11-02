package cli

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/synx/synx/internal/ai"
	"github.com/synx/synx/internal/config"
	"github.com/synx/synx/internal/history"
	"github.com/c-bata/go-prompt"
	"github.com/spf13/cobra"
)

func newSuggestCmd() *cobra.Command {
	var (
		debounceMs int
		maxSuggestions int
	)

	cmd := &cobra.Command{
		Use:   "suggest",
		Short: "Interactive mode with AI-assisted terminal suggestions",
		Long: `Start interactive mode where Synx provides real-time AI-powered suggestions
for your terminal commands based on context, git state, and command history.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, cancel := context.WithCancel(cmd.Context())
			if ctx == nil {
				ctx = context.Background()
			}

			// Handle graceful shutdown
			sigChan := make(chan os.Signal, 1)
			signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
			go func() {
				<-sigChan
				cancel()
			}()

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
			if provider := os.Getenv("SYNX_PROVIDER"); provider != "" {
				cfg.Provider = provider
			}
			if apiKey := os.Getenv("SYNX_API_KEY"); apiKey != "" {
				cfg.APIKey = apiKey
			}
			if model := os.Getenv("SYNX_MODEL"); model != "" {
				cfg.Model = model
			}

			if cfg == nil || cfg.APIKey == "" {
				return fmt.Errorf("configuration not found. Run 'synx config set' first or set SYNX_API_KEY environment variable")
			}

			// Initialize AI client
			client, err := ai.NewClient(cfg.Provider, cfg.APIKey)
			if err != nil {
				return fmt.Errorf("failed to initialize AI client: %w", err)
			}

			// Initialize history manager
			histMgr, err := history.NewManager()
			if err != nil {
				return fmt.Errorf("failed to initialize history manager: %w", err)
			}

			// Create suggestion engine
			engine := newSuggestionEngine(ctx, client, histMgr, cfg.Model, time.Duration(debounceMs)*time.Millisecond, maxSuggestions)

			// Start interactive prompt
			fmt.Println("Synx Interactive Mode - Press Ctrl+C to exit")
			fmt.Println("Type your commands and get AI-powered suggestions (Tab to accept)")
			fmt.Println("Note: Commands will execute in real-time")

			p := prompt.New(
				engine.executor,
				engine.completer,
				prompt.OptionTitle("synx"),
				prompt.OptionPrefix("synx> "),
				prompt.OptionShowCompletionAtStart(),
				prompt.OptionCompletionOnDown(),
				prompt.OptionAddKeyBind(prompt.KeyBind{
					Key: prompt.Tab,
					Fn:  engine.onTabComplete,
				}),
			)

			p.Run()

			return nil
		},
	}

	cmd.Flags().IntVarP(&debounceMs, "debounce", "d", 300, "Debounce delay in milliseconds for AI suggestions")
	cmd.Flags().IntVarP(&maxSuggestions, "max-suggestions", "m", 5, "Maximum number of suggestions to display")

	return cmd
}

