package git

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// FindGitDir finds the .git directory for the current repository
func FindGitDir() (string, error) {
	cmd := exec.Command("git", "rev-parse", "--git-dir")
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("not a git repository: %w", err)
	}

	gitDir := strings.TrimSpace(string(output))
	
	// Handle relative paths
	if !filepath.IsAbs(gitDir) {
		cwd, err := os.Getwd()
		if err != nil {
			return "", fmt.Errorf("failed to get current directory: %w", err)
		}
		gitDir = filepath.Join(cwd, gitDir)
	}

	return gitDir, nil
}

// InstallHook installs the prepare-commit-msg hook
func InstallHook(hookPath string) error {
	// Create hooks directory if it doesn't exist
	hookDir := filepath.Dir(hookPath)
	if err := os.MkdirAll(hookDir, 0755); err != nil {
		return fmt.Errorf("failed to create hooks directory: %w", err)
	}

	// Generate hook script
	hookScript := `#!/bin/sh
# CommitAI hook - Auto-generate commit messages

COMMIT_MSG_FILE=$1
COMMIT_SOURCE=$2
SHA1=$3

# Skip if commit message is already provided
if [ "$COMMIT_SOURCE" != "message" ] && [ -z "$SHA1" ]; then
  # Check if there are staged changes
  if git diff --cached --quiet; then
    exit 0
  fi

  # Generate commit message using commitai
  commitai generate --insert --file "$COMMIT_MSG_FILE" 2>/dev/null || true
fi
`

	// Write hook file
	if err := os.WriteFile(hookPath, []byte(hookScript), 0755); err != nil {
		return fmt.Errorf("failed to write hook file: %w", err)
	}

	return nil
}

// GetStagedDiff returns the diff of staged changes
func GetStagedDiff() (string, error) {
	cmd := exec.Command("git", "diff", "--cached", "--no-color")
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("failed to get staged diff: %w", err)
	}

	return string(output), nil
}

// InsertCommitMessage inserts a commit message into a commit message file
func InsertCommitMessage(commitMsgFile, message string) error {
	// Read existing content if file exists
	existingContent := ""
	if data, err := os.ReadFile(commitMsgFile); err == nil {
		existingContent = string(data)
	}

	// If file already has content and doesn't start with the generated message,
	// prepend the generated message
	var finalContent string
	if existingContent != "" && !strings.HasPrefix(existingContent, message) {
		// Check if there are comment lines (starting with #)
		lines := strings.Split(existingContent, "\n")
		commentLines := []string{}
		contentLines := []string{}

		for _, line := range lines {
			if strings.HasPrefix(strings.TrimSpace(line), "#") {
				commentLines = append(commentLines, line)
			} else if strings.TrimSpace(line) != "" {
				contentLines = append(contentLines, line)
			}
		}

		// Reconstruct: comments, generated message, existing content
		finalContent = strings.Join(commentLines, "\n")
		if finalContent != "" {
			finalContent += "\n"
		}
		finalContent += message
		if len(contentLines) > 0 {
			finalContent += "\n\n" + strings.Join(contentLines, "\n")
		}
	} else {
		finalContent = message
	}

	// Write to file
	if err := os.WriteFile(commitMsgFile, []byte(finalContent), 0644); err != nil {
		return fmt.Errorf("failed to write commit message file: %w", err)
	}

	return nil
}
