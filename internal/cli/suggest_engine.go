package cli

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/c-bata/go-prompt"
	"github.com/synx/synx/internal/ai"
	"github.com/synx/synx/internal/history"
)

type suggestionEngine struct {
	ctx            context.Context
	aiClient       *ai.Client
	histMgr        *history.Manager
	model          string
	debounceDelay  time.Duration
	maxSuggestions int

	// Debouncing state
	lastInput          string
	lastInputTime      time.Time
	mu                 sync.Mutex
	suggestionChan     chan []string
	currentSuggestions []string
	primarySuggestion  string // Best suggestion for inline completion
}

func newSuggestionEngine(ctx context.Context, client *ai.Client, histMgr *history.Manager, model string, debounceDelay time.Duration, maxSuggestions int) *suggestionEngine {
	engine := &suggestionEngine{
		ctx:            ctx,
		aiClient:       client,
		histMgr:        histMgr,
		model:          model,
		debounceDelay:  debounceDelay,
		maxSuggestions: maxSuggestions,
		suggestionChan: make(chan []string, 1),
	}

	// Start suggestion goroutine
	go engine.suggestionWorker()

	return engine
}

func (e *suggestionEngine) executor(in string) {
	if strings.TrimSpace(in) == "" {
		return
	}

	// Save to history
	if err := e.histMgr.AddCommand(in); err != nil {
		// Log error but don't fail (silently ignore for now)
		_ = err
	}

	// Exit commands
	if in == "exit" || in == "quit" {
		return
	}

	// Actually execute the command
	cmd := exec.Command("sh", "-c", in)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		fmt.Printf("Error: %v\n", err)
	}
}

func (e *suggestionEngine) completer(d prompt.Document) []prompt.Suggest {
	e.mu.Lock()
	lastInput := e.lastInput
	lastInputTime := e.lastInputTime
	primarySuggestion := e.primarySuggestion
	e.mu.Unlock()

	currentInput := d.Text
	currentTime := time.Now()

	// Update input
	e.mu.Lock()
	e.lastInput = currentInput
	e.lastInputTime = currentTime
	e.mu.Unlock()

	// Debounce: only request suggestions if enough time has passed
	if strings.TrimSpace(currentInput) != "" {
		if currentInput != lastInput || currentTime.Sub(lastInputTime) > e.debounceDelay {
			go e.requestSuggestions(currentInput)
		}
	}

	// Return current suggestions immediately (non-blocking)
	e.mu.Lock()
	suggestions := e.currentSuggestions
	e.mu.Unlock()

	result := make([]prompt.Suggest, 0)

	// If we have a primary suggestion that extends the input, add it first
	if primarySuggestion != "" && strings.HasPrefix(primarySuggestion, currentInput) && primarySuggestion != currentInput {
		// Extract the completion part (what comes after current input)
		completion := strings.TrimPrefix(primarySuggestion, currentInput)
		result = append(result, prompt.Suggest{
			Text:        completion, // Return only the completion part
			Description: "🤖 AI (Tab)",
		})
	}

	// Add other suggestions as full commands
	for _, s := range suggestions {
		if len(result) >= e.maxSuggestions {
			break
		}
		// Only add if not already added as primary
		if s != primarySuggestion {
			// If suggestion extends current input, show completion part
			if strings.HasPrefix(s, currentInput) && s != currentInput {
				completion := strings.TrimPrefix(s, currentInput)
				result = append(result, prompt.Suggest{
					Text:        completion,
					Description: "🤖 AI",
				})
			} else {
				result = append(result, prompt.Suggest{
					Text:        s,
					Description: "🤖 AI",
				})
			}
		}
	}

	// Add basic shell completions (only if we have space)
	if len(result) < e.maxSuggestions {
		basics := getBasicCompletions(d)
		for _, b := range basics {
			if len(result) >= e.maxSuggestions {
				break
			}
			result = append(result, b)
		}
	}

	return result
}

func (e *suggestionEngine) requestSuggestions(input string) {
	if strings.TrimSpace(input) == "" {
		return
	}

	// Get context
	ctxText, err := e.buildContext()
	if err != nil {
		// Continue without context
		ctxText = ""
	}

	// Build prompt
	prompt := e.buildSuggestionPrompt(input, ctxText)

	// Request suggestion from AI (non-blocking, debounced)
	// Wait for debounce delay
	time.Sleep(e.debounceDelay)

	// Check if still relevant (input hasn't changed)
	e.mu.Lock()
	if e.lastInput != input {
		e.mu.Unlock()
		return
	}
	e.mu.Unlock()

	// Call AI (with timeout) - use background context to avoid cancellation
	suggestionCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	suggestion, err := e.aiClient.SuggestCommand(suggestionCtx, prompt, e.model)
	if err != nil {
		// Log error for debugging
		fmt.Fprintf(os.Stderr, "\n[Synx] API error: %v\n", err)
		return
	}

	if suggestion == "" {
		fmt.Fprintf(os.Stderr, "\n[Synx] Empty response from API\n")
		return
	}

	// Clean the suggestion (remove any reasoning/metadata)
	suggestion = cleanSuggestion(suggestion)
	if suggestion == "" {
		fmt.Fprintf(os.Stderr, "\n[Synx] Suggestion cleaned to empty\n")
		return
	}

	// Debug: show raw response (only first 100 chars to avoid spam)
	debugResp := suggestion
	if len(debugResp) > 100 {
		debugResp = debugResp[:100] + "..."
	}
	fmt.Fprintf(os.Stderr, "\n[Synx] Got suggestion: %q\n", debugResp)

	// Parse suggestions (could be multiple, comma-separated)
	suggestions := parseSuggestions(suggestion)

	// Debug: log what we got
	fmt.Fprintf(os.Stderr, "[Synx] Parsed %d suggestions\n", len(suggestions))

	if len(suggestions) == 0 {
		fmt.Fprintf(os.Stderr, "[Synx] No suggestions after parsing\n")
		return
	}

	// Find the best suggestion that extends the current input
	var bestSuggestion string
	for _, s := range suggestions {
		// Prefer suggestions that start with the input
		if strings.HasPrefix(s, input) && s != input {
			bestSuggestion = s
			break
		}
	}
	// If no extending suggestion, use the first one
	if bestSuggestion == "" && len(suggestions) > 0 {
		bestSuggestion = suggestions[0]
	}

	e.mu.Lock()
	e.primarySuggestion = bestSuggestion
	e.currentSuggestions = suggestions
	e.mu.Unlock()

	fmt.Fprintf(os.Stderr, "[Synx] Primary suggestion: %q\n", bestSuggestion)

	select {
	case e.suggestionChan <- suggestions:
	default:
		// Channel full, skip
	}
}

func (e *suggestionEngine) suggestionWorker() {
	for {
		select {
		case <-e.ctx.Done():
			return
		case suggestions := <-e.suggestionChan:
			e.mu.Lock()
			e.currentSuggestions = suggestions
			e.mu.Unlock()
		}
	}
}

func (e *suggestionEngine) buildContext() (string, error) {
	var parts []string

	// Add recent command history
	recent, err := e.histMgr.GetRecent(5)
	if err == nil && len(recent) > 0 {
		parts = append(parts, "Recent commands:")
		for _, cmd := range recent {
			parts = append(parts, fmt.Sprintf("  %s", cmd))
		}
	}

	// Add git context (if in git repo)
	// TODO: integrate with git package for repo state

	return strings.Join(parts, "\n"), nil
}

func (e *suggestionEngine) buildSuggestionPrompt(input, ctxText string) string {
	var prompt strings.Builder

	prompt.WriteString("You are a terminal command assistant. The user has typed a partial command and needs a completion.\n\n")

	if ctxText != "" {
		prompt.WriteString("Context:\n")
		prompt.WriteString(ctxText)
		prompt.WriteString("\n\n")
	}

	prompt.WriteString("User typed: ")
	prompt.WriteString(input)
	prompt.WriteString("\n\n")
	prompt.WriteString("Return a single complete command that extends what the user typed. ")
	prompt.WriteString("Do NOT include explanations, markdown, or any other text. ")
	prompt.WriteString("Only return the complete command. ")
	prompt.WriteString("Example: If user types 'build', return 'build ./cmd/synx' or 'go build ./cmd/synx'")

	return prompt.String()
}

func parseSuggestions(text string) []string {
	text = strings.TrimSpace(text)
	if text == "" {
		return []string{}
	}

	// Remove markdown code blocks if present
	text = strings.TrimPrefix(text, "```")
	text = strings.TrimPrefix(text, "```bash")
	text = strings.TrimPrefix(text, "```sh")
	text = strings.TrimSuffix(text, "```")
	text = strings.TrimSpace(text)

	// Remove quotes
	text = strings.Trim(text, `"'`)

	// Split by comma, newline, or semicolon
	parts := strings.FieldsFunc(text, func(r rune) bool {
		return r == ',' || r == '\n' || r == ';'
	})

	suggestions := make([]string, 0, len(parts))
	for _, part := range parts {
		s := strings.TrimSpace(part)
		s = strings.Trim(s, `"'`)
		// Filter out empty or too long suggestions
		if s != "" && len(s) > 0 && len(s) < 500 {
			// Remove any explanation text after the command
			if idx := strings.Index(s, " - "); idx > 0 {
				s = s[:idx]
			}
			if idx := strings.Index(s, " #"); idx > 0 {
				s = s[:idx]
			}
			suggestions = append(suggestions, strings.TrimSpace(s))
		}
	}

	// If no suggestions found but text exists, use the whole text
	if len(suggestions) == 0 && text != "" {
		// Try to extract just the command part
		lines := strings.Split(text, "\n")
		for _, line := range lines {
			line = strings.TrimSpace(line)
			if line != "" && !strings.HasPrefix(line, "#") && !strings.HasPrefix(line, "//") {
				// Take first non-comment line
				if len(line) < 500 {
					suggestions = append(suggestions, line)
					break
				}
			}
		}
		// If still nothing, use the whole text (truncated)
		if len(suggestions) == 0 && len(text) < 500 {
			suggestions = append(suggestions, text)
		}
	}

	return suggestions
}

// onTabComplete handles Tab key to accept inline suggestion
func (e *suggestionEngine) onTabComplete(buffer *prompt.Buffer) {
	e.mu.Lock()
	primarySuggestion := e.primarySuggestion
	e.mu.Unlock()

	currentInput := buffer.Text()

	if primarySuggestion != "" && strings.HasPrefix(primarySuggestion, currentInput) {
		// Accept the suggestion - append the completion part
		completion := primarySuggestion[len(currentInput):]
		buffer.InsertText(completion, false, true)
	}
}

// livePrefix returns the inline suggestion to display after the cursor
func (e *suggestionEngine) livePrefix() (string, bool) {
	e.mu.Lock()
	defer e.mu.Unlock()

	currentInput := e.lastInput
	if e.primarySuggestion == "" || currentInput == "" {
		return "", false
	}

	// Only show if suggestion extends the input
	if strings.HasPrefix(e.primarySuggestion, currentInput) && e.primarySuggestion != currentInput {
		// Return the completion part (what comes after current input) as ghost text
		return e.primarySuggestion[len(currentInput):], true
	}

	return "", false
}

// cleanSuggestion removes reasoning/metadata from suggestion text
func cleanSuggestion(text string) string {
	text = strings.TrimSpace(text)
	if text == "" {
		return ""
	}

	// Remove common reasoning patterns
	lines := strings.Split(text, "\n")
	var cleaned []string

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		lower := strings.ToLower(line)
		// Skip reasoning lines
		if strings.Contains(lower, "i want to") ||
			strings.Contains(lower, "i think") ||
			strings.Contains(lower, "i should") ||
			strings.Contains(lower, "considering") ||
			strings.HasPrefix(line, "**") ||
			strings.HasPrefix(line, "#") {
			break // Stop at first reasoning line
		}

		cleaned = append(cleaned, line)
	}

	if len(cleaned) > 0 {
		return strings.Join(cleaned, " ")
	}

	return text
}

func getBasicCompletions(d prompt.Document) []prompt.Suggest {
	// Basic shell command completions
	basic := []prompt.Suggest{
		{Text: "ls", Description: "List directory contents"},
		{Text: "cd", Description: "Change directory"},
		{Text: "git", Description: "Git command"},
		{Text: "exit", Description: "Exit interactive mode"},
	}

	return basic
}
