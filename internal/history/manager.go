package history

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Manager handles command history
type Manager struct {
	historyPath string
	maxHistory  int
}

// NewManager creates a new history manager
func NewManager() (*Manager, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("failed to get home directory: %w", err)
	}

	historyPath := filepath.Join(homeDir, ".synx_history")
	
	// Ensure directory exists
	dir := filepath.Dir(historyPath)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, fmt.Errorf("failed to create history directory: %w", err)
	}

	return &Manager{
		historyPath: historyPath,
		maxHistory:  1000,
	}, nil
}

// AddCommand adds a command to history
func (m *Manager) AddCommand(cmd string) error {
	if strings.TrimSpace(cmd) == "" {
		return nil
	}

	// Append with timestamp
	timestamp := time.Now().Format(time.RFC3339)
	entry := fmt.Sprintf("%s|%s\n", timestamp, strings.TrimSpace(cmd))

	file, err := os.OpenFile(m.historyPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		return fmt.Errorf("failed to open history file: %w", err)
	}
	defer file.Close()

	if _, err := file.WriteString(entry); err != nil {
		return fmt.Errorf("failed to write to history: %w", err)
	}

	return nil
}

// GetRecent returns recent commands (most recent first)
func (m *Manager) GetRecent(n int) ([]string, error) {
	if n <= 0 {
		return nil, nil
	}

	file, err := os.Open(m.historyPath)
	if err != nil {
		if os.IsNotExist(err) {
			return []string{}, nil
		}
		return nil, fmt.Errorf("failed to open history file: %w", err)
	}
	defer file.Close()

	var commands []string
	scanner := bufio.NewScanner(file)

	// Read all lines
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		// Parse: timestamp|command
		parts := strings.SplitN(line, "|", 2)
		if len(parts) == 2 {
			commands = append(commands, parts[1])
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("failed to read history: %w", err)
	}

	// Return last n commands (reverse order)
	if len(commands) > n {
		commands = commands[len(commands)-n:]
	}

	// Reverse to get most recent first
	for i, j := 0, len(commands)-1; i < j; i, j = i+1, j-1 {
		commands[i], commands[j] = commands[j], commands[i]
	}

	return commands, nil
}

// GetAll returns all commands from history
func (m *Manager) GetAll() ([]string, error) {
	return m.GetRecent(m.maxHistory)
}

// Clear clears the history file
func (m *Manager) Clear() error {
	return os.Remove(m.historyPath)
}

