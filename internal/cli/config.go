package cli

import (
	"fmt"

	"github.com/commitai/commitai/internal/config"
	"github.com/rs/zerolog/log"
	"github.com/spf13/cobra"
)

func newConfigCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Manage CommitAI configuration",
		Long: `Manage CommitAI configuration including API keys and provider settings.
Configuration is stored locally with restricted file permissions.`,
	}

	cmd.AddCommand(newConfigSetCmd())
	cmd.AddCommand(newConfigGetCmd())
	cmd.AddCommand(newConfigRemoveCmd())

	return cmd
}

func newConfigSetCmd() *cobra.Command {
	var provider, apiKey, model string

	cmd := &cobra.Command{
		Use:   "set",
		Short: "Set configuration values",
		Long: `Set configuration values. API keys are encrypted before storage.
You can also use environment variables COMMITAI_PROVIDER, COMMITAI_API_KEY, and COMMITAI_MODEL.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfgMgr, err := config.NewManager()
			if err != nil {
				return fmt.Errorf("failed to initialize config manager: %w", err)
			}

			if apiKey == "" {
				return fmt.Errorf("API key is required")
			}

			if provider == "" {
				return fmt.Errorf("provider is required")
			}

			cfg := &config.Config{
				Provider: provider,
				APIKey:   apiKey,
				Model:    model,
			}

			if err := cfgMgr.Save(cfg); err != nil {
				return fmt.Errorf("failed to save configuration: %w", err)
			}

			log.Info().Str("provider", provider).Msg("Configuration saved successfully")
			fmt.Println("✓ Configuration saved successfully")

			return nil
		},
	}

	cmd.Flags().StringVarP(&provider, "provider", "p", "", "LLM provider (openai, anthropic, openrouter, etc.)")
	cmd.Flags().StringVarP(&apiKey, "api-key", "k", "", "API key for the provider")
	cmd.Flags().StringVarP(&model, "model", "m", "", "Model name to use (e.g., gpt-4, claude-3-opus)")

	cmd.MarkFlagRequired("provider")
	cmd.MarkFlagRequired("api-key")

	return cmd
}

func newConfigGetCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "get",
		Short: "Get current configuration",
		Long:  "Display current configuration (sensitive data is masked).",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfgMgr, err := config.NewManager()
			if err != nil {
				return fmt.Errorf("failed to initialize config manager: %w", err)
			}

			cfg, err := cfgMgr.Load()
			if err != nil {
				return fmt.Errorf("failed to load configuration: %w", err)
			}

			if cfg == nil {
				fmt.Println("No configuration found. Use 'commitai config set' to configure.")
				return nil
			}

			fmt.Println("Current Configuration:")
			fmt.Printf("  Provider: %s\n", cfg.Provider)
			fmt.Printf("  Model: %s\n", cfg.Model)

			// Safely mask API key
			keyMask := "****"
			if len(cfg.APIKey) > 8 {
				keyMask = cfg.APIKey[:4] + "..." + cfg.APIKey[len(cfg.APIKey)-4:]
			} else if len(cfg.APIKey) > 0 {
				keyMask = "****" + cfg.APIKey[len(cfg.APIKey)-4:]
			}
			fmt.Printf("  API Key: %s\n", keyMask)

			return nil
		},
	}

	return cmd
}

func newConfigRemoveCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "remove",
		Short: "Remove configuration",
		Long:  "Remove stored configuration (encrypted file will be deleted).",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfgMgr, err := config.NewManager()
			if err != nil {
				return fmt.Errorf("failed to initialize config manager: %w", err)
			}

			if err := cfgMgr.Remove(); err != nil {
				return fmt.Errorf("failed to remove configuration: %w", err)
			}

			log.Info().Msg("Configuration removed successfully")
			fmt.Println("✓ Configuration removed successfully")

			return nil
		},
	}

	return cmd
}
