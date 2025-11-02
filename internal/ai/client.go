package ai

import (
	"context"
	"fmt"
	"time"

	"github.com/commitai/commitai/pkg/ai"
	"github.com/rs/zerolog/log"
)

// Client wraps AI provider clients with retry logic
type Client struct {
	provider ai.Provider
}

// NewClient creates a new AI client for the specified provider
func NewClient(providerName, apiKey string) (*Client, error) {
	provider, err := ai.NewProvider(providerName, apiKey)
	if err != nil {
		return nil, fmt.Errorf("failed to create provider: %w", err)
	}

	return &Client{
		provider: provider,
	}, nil
}

// GenerateCommitMessage generates a commit message from a git diff
func (c *Client) GenerateCommitMessage(ctx context.Context, diff, model string) (string, error) {
	// Build prompt
	prompt := buildCommitPrompt(diff)

	// Retry with exponential backoff
	var lastErr error
	backoff := time.Second

	for attempt := 0; attempt < 5; attempt++ {
		if attempt > 0 {
			log.Info().Int("attempt", attempt+1).Dur("backoff", backoff).Msg("Retrying AI request")
			
			select {
			case <-ctx.Done():
				return "", ctx.Err()
			case <-time.After(backoff):
			}

			backoff *= 2 // Exponential backoff
		}

		// Create context with timeout
		reqCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
		defer cancel()

		message, err := c.provider.Generate(reqCtx, prompt, model)
		if err == nil {
			log.Info().Msg("Successfully generated commit message")
			return message, nil
		}

		lastErr = err
		log.Warn().Err(err).Int("attempt", attempt+1).Msg("AI request failed")

		// Don't retry on client errors (4xx)
		if ai.IsClientError(err) {
			return "", fmt.Errorf("client error: %w", err)
		}
	}

	return "", fmt.Errorf("failed after 5 attempts: %w", lastErr)
}

// buildCommitPrompt constructs the prompt for commit message generation
func buildCommitPrompt(diff string) string {
	return fmt.Sprintf(`You are an expert at writing clear, concise, and semantic git commit messages following the Conventional Commits specification.

Analyze the following git diff and generate a commit message that:
1. Follows the Conventional Commits format: <type>(<scope>): <description>
2. Has a clear, imperative description
3. Optionally includes a body explaining the "what" and "why"
4. Is concise but informative

Common types: feat, fix, docs, style, refactor, perf, test, chore, build, ci

Git diff:
%s

Generate only the commit message, nothing else:`, diff)
}
