package ai

import (
	"context"
	"fmt"
	"time"

	"github.com/synx/synx/pkg/ai"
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
			return message, nil
		}

		lastErr = err

		// Don't retry on client errors (4xx)
		if ai.IsClientError(err) {
			return "", fmt.Errorf("client error: %w", err)
		}
	}

	return "", fmt.Errorf("failed after 5 attempts: %w", lastErr)
}

// SuggestCommand generates command suggestions using AI
func (c *Client) SuggestCommand(ctx context.Context, prompt, model string) (string, error) {
	// Use existing provider with shorter timeout for suggestions
	reqCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	return c.provider.Generate(reqCtx, prompt, model)
}

// buildCommitPrompt constructs the prompt for commit message generation
func buildCommitPrompt(diff string) string {
	return fmt.Sprintf(`You are an expert at writing clear, concise, and semantic git commit messages following the Conventional Commits specification.

Analyze the following git diff and generate a commit message that:
1. Follows the Conventional Commits format: <type>(<scope>): <description>
2. Must be a SINGLE LINE (no line breaks, no body)
3. Maximum 20 words total
4. Has a clear, imperative description
5. Is concise but informative

Common types: feat, fix, docs, style, refactor, perf, test, chore, build, ci

Git diff:
%s

Generate only a single-line commit message (max 20 words), nothing else:`, diff)
}
