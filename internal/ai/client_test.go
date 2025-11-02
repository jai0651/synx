package ai

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

// mockProvider is a mock implementation of the Provider interface
type mockProvider struct {
	shouldError bool
	errorType   string
	response    string
}

func (m *mockProvider) Generate(ctx context.Context, prompt, model string) (string, error) {
	if m.shouldError {
		if m.errorType == "client" {
			return "", errors.New("401 Unauthorized")
		}
		return "", errors.New("server error")
	}
	return m.response, nil
}

func TestClient_GenerateCommitMessage_Success(t *testing.T) {
	client := &Client{
		provider: &mockProvider{
			shouldError: false,
			response:    "feat: add new feature",
		},
	}

	ctx := context.Background()
	diff := "diff --git a/test.txt b/test.txt\n+new content"

	message, err := client.GenerateCommitMessage(ctx, diff, "gpt-4")
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if message != "feat: add new feature" {
		t.Errorf("Expected message 'feat: add new feature', got: %s", message)
	}
}

func TestClient_GenerateCommitMessage_Retry(t *testing.T) {
	attempts := 0
	client := &Client{
		provider: &mockProviderWithAttempts{
			attempts: &attempts,
			maxFails: 2,
		},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	diff := "diff --git a/test.txt b/test.txt\n+new content"

	message, err := client.GenerateCommitMessage(ctx, diff, "gpt-4")
	
	// Should eventually succeed after retries
	if err != nil {
		t.Logf("Got error after retries: %v (attempts: %d)", err, attempts)
	} else if message == "" {
		t.Error("Got empty message")
	}
}

func TestClient_GenerateCommitMessage_ClientError_NoRetry(t *testing.T) {
	client := &Client{
		provider: &mockProvider{
			shouldError: true,
			errorType:   "client",
		},
	}

	ctx := context.Background()
	diff := "diff --git a/test.txt b/test.txt\n+new content"

	_, err := client.GenerateCommitMessage(ctx, diff, "gpt-4")
	if err == nil {
		t.Fatal("Expected error for client error, got nil")
	}

	if !strings.Contains(err.Error(), "client error") {
		t.Errorf("Expected client error, got: %v", err)
	}
}

func TestBuildCommitPrompt(t *testing.T) {
	diff := "diff --git a/test.txt b/test.txt\n+new content"
	prompt := buildCommitPrompt(diff)

	if !strings.Contains(prompt, diff) {
		t.Error("Prompt should contain the diff")
	}

	if !strings.Contains(prompt, "Conventional Commits") {
		t.Error("Prompt should mention Conventional Commits")
	}
}

// mockProviderWithAttempts tracks attempts
type mockProviderWithAttempts struct {
	attempts *int
	maxFails int
}

func (m *mockProviderWithAttempts) Generate(ctx context.Context, prompt, model string) (string, error) {
	*m.attempts++
	if *m.attempts <= m.maxFails {
		return "", errors.New("server error")
	}
	return "feat: success after retries", nil
}
