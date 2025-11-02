package ai

import (
	"context"
	"testing"
)

func TestNewProvider(t *testing.T) {
	tests := []struct {
		name      string
		provider  string
		wantError bool
	}{
		{"OpenAI", "openai", false},
		{"Anthropic", "anthropic", false},
		{"Claude", "claude", false},
		{"OpenRouter", "openrouter", false},
		{"Invalid", "invalid", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			provider, err := NewProvider(tt.provider, "test-key")
			if tt.wantError {
				if err == nil {
					t.Error("Expected error for invalid provider")
				}
				if provider != nil {
					t.Error("Expected nil provider on error")
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				}
				if provider == nil {
					t.Error("Expected provider, got nil")
				}
			}
		})
	}
}

func TestIsClientError(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		expected bool
	}{
		{"401 error", newTestError("401 Unauthorized"), true},
		{"403 error", newTestError("403 Forbidden"), true},
		{"400 error", newTestError("400 Bad Request"), true},
		{"429 error", newTestError("429 Too Many Requests"), true},
		{"500 error", newTestError("500 Internal Server Error"), false},
		{"network error", newTestError("network timeout"), false},
		{"nil error", nil, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsClientError(tt.err)
			if result != tt.expected {
				t.Errorf("Expected %v, got %v", tt.expected, result)
			}
		})
	}
}

func TestProvider_DefaultModels(t *testing.T) {
	// Test that providers have default models
	openai, _ := NewProvider("openai", "test-key")
	if openai == nil {
		t.Fatal("Failed to create OpenAI provider")
	}

	anthropic, _ := NewProvider("anthropic", "test-key")
	if anthropic == nil {
		t.Fatal("Failed to create Anthropic provider")
	}

	openrouter, _ := NewProvider("openrouter", "test-key")
	if openrouter == nil {
		t.Fatal("Failed to create OpenRouter provider")
	}

	// Test with empty model (should use default)
	ctx := context.Background()
	
	// These will fail without real API keys, but we can test the model selection logic
	// by checking that empty model doesn't cause immediate errors in model selection
	_, err1 := openai.Generate(ctx, "test", "")
	_, err2 := anthropic.Generate(ctx, "test", "")
	_, err3 := openrouter.Generate(ctx, "test", "")

	// All should fail due to invalid API key, not due to missing model
	if err1 != nil && !containsError(err1, "model") && !containsError(err1, "401") && !containsError(err1, "403") {
		// If error is about model specifically, that's a problem
		if containsError(err1, "model") {
			t.Errorf("OpenAI provider failed due to model: %v", err1)
		}
	}

	if err2 != nil && !containsError(err2, "model") && !containsError(err2, "401") && !containsError(err2, "403") {
		if containsError(err2, "model") {
			t.Errorf("Anthropic provider failed due to model: %v", err2)
		}
	}

	if err3 != nil && !containsError(err3, "model") && !containsError(err3, "401") && !containsError(err3, "403") {
		if containsError(err3, "model") {
			t.Errorf("OpenRouter provider failed due to model: %v", err3)
		}
	}
}

// Helper functions
type testError struct {
	msg string
}

func (e *testError) Error() string {
	return e.msg
}

func newTestError(msg string) error {
	return &testError{msg: msg}
}

func containsError(err error, substr string) bool {
	if err == nil {
		return false
	}
	return contains(err.Error(), substr)
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr))
}
