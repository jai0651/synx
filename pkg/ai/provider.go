package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"
)

// Provider interface for AI providers
type Provider interface {
	Generate(ctx context.Context, prompt, model string) (string, error)
}

// NewProvider creates a provider instance based on provider name
func NewProvider(providerName, apiKey string) (Provider, error) {
	switch strings.ToLower(providerName) {
	case "openai":
		return NewOpenAIProvider(apiKey), nil
	case "anthropic", "claude":
		return NewAnthropicProvider(apiKey), nil
	case "openrouter":
		return NewOpenRouterProvider(apiKey), nil
	default:
		return nil, fmt.Errorf("unsupported provider: %s", providerName)
	}
}

// IsClientError checks if an error is a client error (4xx)
func IsClientError(err error) bool {
	if err == nil {
		return false
	}
	errStr := err.Error()
	return strings.Contains(errStr, "401") ||
		strings.Contains(errStr, "403") ||
		strings.Contains(errStr, "400") ||
		strings.Contains(errStr, "429")
}

// HTTPClient is a shared HTTP client with timeout
var HTTPClient = &http.Client{
	Timeout: 60 * time.Second,
}

// OpenAIProvider implements OpenAI API
type OpenAIProvider struct {
	apiKey  string
	baseURL string
}

// NewOpenAIProvider creates a new OpenAI provider
func NewOpenAIProvider(apiKey string) *OpenAIProvider {
	baseURL := "https://api.openai.com/v1"
	if customURL := getEnvOrDefault("OPENAI_API_BASE", ""); customURL != "" {
		baseURL = customURL
	}
	return &OpenAIProvider{
		apiKey:  apiKey,
		baseURL: baseURL,
	}
}

func (p *OpenAIProvider) Generate(ctx context.Context, prompt, model string) (string, error) {
	if model == "" {
		model = "gpt-3.5-turbo"
	}

	reqBody := map[string]interface{}{
		"model": model,
		"messages": []map[string]string{
			{
				"role":    "user",
				"content": prompt,
			},
		},
		"max_tokens":  200,
		"temperature": 0.7,
	}

	jsonData, _ := json.Marshal(reqBody)
	req, err := http.NewRequestWithContext(ctx, "POST", p.baseURL+"/chat/completions", bytes.NewBuffer(jsonData))
	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+p.apiKey)

	resp, err := HTTPClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("OpenAI API error (status %d): %s", resp.StatusCode, string(body))
	}

	var result struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return "", fmt.Errorf("failed to parse response: %w", err)
	}

	if len(result.Choices) == 0 {
		return "", fmt.Errorf("no choices in response")
	}

	return strings.TrimSpace(result.Choices[0].Message.Content), nil
}

// AnthropicProvider implements Anthropic API
type AnthropicProvider struct {
	apiKey  string
	baseURL string
}

// NewAnthropicProvider creates a new Anthropic provider
func NewAnthropicProvider(apiKey string) *AnthropicProvider {
	baseURL := "https://api.anthropic.com/v1"
	if customURL := getEnvOrDefault("ANTHROPIC_API_BASE", ""); customURL != "" {
		baseURL = customURL
	}
	return &AnthropicProvider{
		apiKey:  apiKey,
		baseURL: baseURL,
	}
}

func (p *AnthropicProvider) Generate(ctx context.Context, prompt, model string) (string, error) {
	if model == "" {
		model = "claude-3-haiku-20240307"
	}

	reqBody := map[string]interface{}{
		"model":      model,
		"max_tokens": 200,
		"messages": []map[string]string{
			{
				"role":    "user",
				"content": prompt,
			},
		},
	}

	jsonData, _ := json.Marshal(reqBody)
	req, err := http.NewRequestWithContext(ctx, "POST", p.baseURL+"/messages", bytes.NewBuffer(jsonData))
	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", p.apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	resp, err := HTTPClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("Anthropic API error (status %d): %s", resp.StatusCode, string(body))
	}

	var result struct {
		Content []struct {
			Text string `json:"text"`
		} `json:"content"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return "", fmt.Errorf("failed to parse response: %w", err)
	}

	if len(result.Content) == 0 {
		return "", fmt.Errorf("no content in response")
	}

	return strings.TrimSpace(result.Content[0].Text), nil
}

// OpenRouterProvider implements OpenRouter API
type OpenRouterProvider struct {
	apiKey  string
	baseURL string
}

// NewOpenRouterProvider creates a new OpenRouter provider
func NewOpenRouterProvider(apiKey string) *OpenRouterProvider {
	baseURL := "https://openrouter.ai/api/v1"
	if customURL := getEnvOrDefault("OPENROUTER_API_BASE", ""); customURL != "" {
		baseURL = customURL
	}
	return &OpenRouterProvider{
		apiKey:  apiKey,
		baseURL: baseURL,
	}
}

func (p *OpenRouterProvider) Generate(ctx context.Context, prompt, model string) (string, error) {
	if model == "" {
		model = "openai/gpt-3.5-turbo"
	}

	reqBody := map[string]interface{}{
		"model": model,
		"messages": []map[string]string{
			{
				"role":    "user",
				"content": prompt,
			},
		},
		"max_tokens": 1000,
	}

	jsonData, _ := json.Marshal(reqBody)
	req, err := http.NewRequestWithContext(ctx, "POST", p.baseURL+"/chat/completions", bytes.NewBuffer(jsonData))
	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+p.apiKey)
	req.Header.Set("HTTP-Referer", "https://github.com/commitai/commitai")
	req.Header.Set("X-Title", "CommitAI")

	resp, err := HTTPClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("OpenRouter API error (status %d): %s", resp.StatusCode, string(bodyBytes))
	}

	var result struct {
		Choices []struct {
			Message struct {
				Content   string  `json:"content"`
				Reasoning *string `json:"reasoning"`
			} `json:"message"`
			FinishReason string `json:"finish_reason"`
		} `json:"choices"`
		Error *struct {
			Message string `json:"message"`
			Type    string `json:"type"`
		} `json:"error"`
	}

	// Try to parse JSON, handling potential truncation
	if err := json.Unmarshal(bodyBytes, &result); err != nil {
		// If JSON is incomplete, try to extract what we can
		bodyStr := string(bodyBytes)

		// Try to find the reasoning field even if JSON is truncated
		if strings.Contains(bodyStr, `"reasoning"`) {
			// Extract reasoning manually as a last resort
			reasoningStart := strings.Index(bodyStr, `"reasoning":`)
			if reasoningStart > 0 {
				// Try to extract reasoning content even from truncated JSON
				reasoningStr := bodyStr[reasoningStart:]
				// Look for the opening quote after reasoning:
				quoteStart := strings.Index(reasoningStr, `"`)
				if quoteStart > 0 && quoteStart < len(reasoningStr)-1 {
					// This is a simplified extraction - try to get reasoning text
					// We'll still try normal parsing first
				}
			}
		}

		responsePreview := bodyStr
		if len(responsePreview) > 1000 {
			responsePreview = responsePreview[:1000] + "..."
		}
		return "", fmt.Errorf("failed to parse response: %w. Response length: %d bytes. Preview: %s", err, len(bodyBytes), responsePreview)
	}

	if result.Error != nil {
		return "", fmt.Errorf("API error: %s (type: %s)", result.Error.Message, result.Error.Type)
	}

	if len(result.Choices) == 0 {
		// Include response body for debugging
		responsePreview := string(bodyBytes)
		if len(responsePreview) > 500 {
			responsePreview = responsePreview[:500] + "..."
		}
		return "", fmt.Errorf("no choices in response. Response body: %s", responsePreview)
	}
	content := strings.TrimSpace(result.Choices[0].Message.Content)

	// Clean content if it contains reasoning/metadata patterns
	if content != "" {
		content = cleanCommitMessage(content)
	}

	// If content is empty but reasoning exists, use reasoning and extract the commit message
	if content == "" && result.Choices[0].Message.Reasoning != nil {
		reasoning := *result.Choices[0].Message.Reasoning
		if reasoning != "" {
			// Try to extract commit message from reasoning text
			// The reasoning might contain the actual commit message
			content = extractCommitMessageFromReasoning(reasoning)

			// If extraction failed but reasoning exists, try using the end of reasoning
			// (often the model puts the final answer at the end of reasoning)
			if content == "" && len(reasoning) > 0 {
				content = extractFromReasoningEnd(reasoning)
			}
		}
	}

	if content == "" {
		// Include response body and parsed structure for debugging
		responsePreview := string(bodyBytes)
		if len(responsePreview) > 1000 {
			responsePreview = responsePreview[:1000] + "..."
		}
		finishReason := result.Choices[0].FinishReason
		hasReasoning := result.Choices[0].Message.Reasoning != nil
		reasoningLen := 0
		if hasReasoning && result.Choices[0].Message.Reasoning != nil {
			reasoningLen = len(*result.Choices[0].Message.Reasoning)
		}
		return "", fmt.Errorf("empty content in API response (choices: %d, finish_reason: %q, has_reasoning: %v, reasoning_len: %d). Response preview: %s", len(result.Choices), finishReason, hasReasoning, reasoningLen, responsePreview)
	}

	return content, nil
}

// cleanCommitMessage removes reasoning/metadata patterns from the commit message
func cleanCommitMessage(message string) string {
	message = strings.TrimSpace(message)
	if message == "" {
		return ""
	}

	lines := strings.Split(message, "\n")
	var cleanedLines []string

	// Patterns that indicate reasoning/metadata that should be removed
	reasoningPatterns := []string{
		"**",
		"I want to",
		"I need to",
		"I think",
		"I've got",
		"That seems",
		"Considering",
		"In the body",
		"Let me",
		"should I",
	}

	commitPattern := regexp.MustCompile(`^(feat|fix|docs|style|refactor|perf|test|chore|build|ci)(\(.+\))?:\s+.+`)
	foundCommitLine := false

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		// If we find a proper commit message line, start collecting
		if commitPattern.MatchString(line) {
			foundCommitLine = true
			cleanedLines = append(cleanedLines, line)
			continue
		}

		// Once we've found the commit message, stop at reasoning/metadata
		if foundCommitLine {
			// Stop if we hit reasoning patterns
			shouldStop := false
			lowerLine := strings.ToLower(line)
			for _, pattern := range reasoningPatterns {
				if strings.Contains(lowerLine, strings.ToLower(pattern)) {
					shouldStop = true
					break
				}
			}
			if shouldStop {
				break
			}

			// Stop if line starts with special markers
			if strings.HasPrefix(line, "**") || strings.HasPrefix(line, "#") {
				break
			}

			// Include body lines that are part of the commit message
			cleanedLines = append(cleanedLines, line)
		} else {
			// Before finding commit message, check if this is a commit message pattern
			if commitPattern.MatchString(line) {
				foundCommitLine = true
				cleanedLines = append(cleanedLines, line)
			}
		}
	}

	// If we found a commit message, return cleaned version
	if len(cleanedLines) > 0 {
		return strings.Join(cleanedLines, "\n")
	}

	// If no commit pattern found, try to extract first meaningful line
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		// Skip obvious reasoning lines
		lowerLine := strings.ToLower(line)
		isReasoning := false
		for _, pattern := range reasoningPatterns {
			if strings.Contains(lowerLine, strings.ToLower(pattern)) {
				isReasoning = true
				break
			}
		}
		if !isReasoning && !strings.HasPrefix(line, "**") && !strings.HasPrefix(line, "#") {
			return line
		}
	}

	return message
}

// extractCommitMessageFromReasoning tries to extract a commit message from reasoning text
// The reasoning might contain the actual commit message or a draft that we need to extract
func extractCommitMessageFromReasoning(reasoning string) string {
	reasoning = strings.TrimSpace(reasoning)
	if reasoning == "" {
		return ""
	}

	// Look for patterns that indicate a commit message
	// Common patterns:
	// - Lines starting with type(scope): or type:
	// - Text after "commit message:" or "message:"
	// - Text in code blocks or quotes

	lines := strings.Split(reasoning, "\n")

	// Look for Conventional Commits pattern: type(scope): description
	// This regex matches: feat, fix, docs, etc. followed by optional (scope) and :
	commitPattern := regexp.MustCompile(`^(feat|fix|docs|style|refactor|perf|test|chore|build|ci)(\(.+\))?:\s+.+`)

	for _, line := range lines {
		line = strings.TrimSpace(line)
		// Check if line matches commit message pattern
		if commitPattern.MatchString(line) {
			// Return the line and any following non-empty lines as the commit message
			var msgLines []string
			foundIndex := -1
			for i, l := range lines {
				l = strings.TrimSpace(l)
				if commitPattern.MatchString(l) {
					foundIndex = i
					msgLines = append(msgLines, l)
					break
				}
			}

			// Collect subsequent lines that aren't empty and don't start with special markers
			if foundIndex >= 0 {
				for i := foundIndex + 1; i < len(lines); i++ {
					l := strings.TrimSpace(lines[i])
					if l == "" {
						break
					}
					// Stop if we hit another commit-like pattern or special markers
					if strings.HasPrefix(l, "**") || strings.HasPrefix(l, "#") {
						break
					}
					msgLines = append(msgLines, l)
				}
				return strings.Join(msgLines, "\n")
			}
		}
	}

	// If no pattern match, try to find text after "commit message:" or similar
	for i, line := range lines {
		lowerLine := strings.ToLower(line)
		if strings.Contains(lowerLine, "commit message:") ||
			strings.Contains(lowerLine, "message:") ||
			strings.Contains(lowerLine, "commit:") {
			// Extract text after the marker
			parts := strings.SplitN(line, ":", 2)
			if len(parts) > 1 {
				return strings.TrimSpace(parts[1])
			}
			// Or get the next non-empty line
			if i+1 < len(lines) {
				nextLine := strings.TrimSpace(lines[i+1])
				if nextLine != "" && !strings.HasPrefix(nextLine, "**") {
					return nextLine
				}
			}
		}
	}

	// Last resort: return the reasoning text as-is (might need manual cleanup)
	// But only if it's reasonably short and looks like it could be a commit message
	if len(reasoning) < 500 {
		return reasoning
	}

	return ""
}

// extractFromReasoningEnd tries to extract a commit message from the end of reasoning text
// Often models put the final answer at the end of their reasoning
func extractFromReasoningEnd(reasoning string) string {
	reasoning = strings.TrimSpace(reasoning)
	if reasoning == "" {
		return ""
	}

	lines := strings.Split(reasoning, "\n")

	// Look at the last 10 lines for a commit message pattern
	commitPattern := regexp.MustCompile(`^(feat|fix|docs|style|refactor|perf|test|chore|build|ci)(\(.+\))?:\s+.+`)

	startIdx := len(lines) - 10
	if startIdx < 0 {
		startIdx = 0
	}

	for i := len(lines) - 1; i >= startIdx; i-- {
		line := strings.TrimSpace(lines[i])
		if line == "" {
			continue
		}

		// Check if this line looks like a commit message
		if commitPattern.MatchString(line) {
			// Found a commit message, collect it and following lines
			var msgLines []string
			msgLines = append(msgLines, line)

			// Collect subsequent lines in the original reasoning
			for j := i + 1; j < len(lines); j++ {
				nextLine := strings.TrimSpace(lines[j])
				if nextLine == "" {
					break
				}
				if strings.HasPrefix(nextLine, "**") || strings.HasPrefix(nextLine, "#") {
					break
				}
				msgLines = append(msgLines, nextLine)
			}

			if len(msgLines) > 0 {
				return strings.Join(msgLines, "\n")
			}
		}

		// Also check for simple patterns like "feat:", "fix:" etc. at the start
		lowerLine := strings.ToLower(line)
		if strings.HasPrefix(lowerLine, "feat:") ||
			strings.HasPrefix(lowerLine, "fix:") ||
			strings.HasPrefix(lowerLine, "docs:") ||
			strings.HasPrefix(lowerLine, "refactor:") ||
			strings.HasPrefix(lowerLine, "test:") ||
			strings.HasPrefix(lowerLine, "chore:") {
			return line
		}
	}

	// If we find a short line at the end that might be a commit message, return it
	if len(lines) > 0 {
		lastLine := strings.TrimSpace(lines[len(lines)-1])
		if len(lastLine) > 0 && len(lastLine) < 200 && !strings.HasPrefix(lastLine, "**") {
			// Might be a commit message, return it
			return lastLine
		}
	}

	return ""
}

// getEnvOrDefault gets an environment variable or returns a default
func getEnvOrDefault(key, defaultValue string) string {
	if value := getEnv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnv is a helper to get environment variables (can be overridden for testing)
var getEnv = os.Getenv
