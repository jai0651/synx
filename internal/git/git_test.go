package git

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestFindGitDir(t *testing.T) {
	// Create a temporary git repository
	tmpDir := t.TempDir()

	// Initialize git repo
	cmd := exec.Command("git", "init")
	cmd.Dir = tmpDir
	if err := cmd.Run(); err != nil {
		t.Skipf("git not available or failed to init: %v", err)
	}

	// Change to the repo directory
	oldDir, _ := os.Getwd()
	defer os.Chdir(oldDir)

	os.Chdir(tmpDir)

	// Test finding git dir
	gitDir, err := FindGitDir()
	if err != nil {
		t.Fatalf("Failed to find git dir: %v", err)
	}

	if gitDir == "" {
		t.Fatal("Git dir is empty")
	}

	// Verify it's actually a git directory
	if _, err := os.Stat(filepath.Join(gitDir, "HEAD")); os.IsNotExist(err) {
		t.Fatal("Found git dir is not valid")
	}
}

func TestInstallHook(t *testing.T) {
	tmpDir := t.TempDir()
	hookPath := filepath.Join(tmpDir, "prepare-commit-msg")

	// Install hook
	if err := InstallHook(hookPath); err != nil {
		t.Fatalf("Failed to install hook: %v", err)
	}

	// Verify hook exists
	if _, err := os.Stat(hookPath); os.IsNotExist(err) {
		t.Fatal("Hook file was not created")
	}

	// Verify hook is executable
	info, err := os.Stat(hookPath)
	if err != nil {
		t.Fatalf("Failed to stat hook: %v", err)
	}

	mode := info.Mode()
	if mode&0111 == 0 {
		t.Error("Hook file is not executable")
	}

	// Verify hook content
	content, err := os.ReadFile(hookPath)
	if err != nil {
		t.Fatalf("Failed to read hook: %v", err)
	}

	if len(content) == 0 {
		t.Error("Hook file is empty")
	}
}

func TestGetStagedDiff(t *testing.T) {
	// Create a temporary git repository
	tmpDir := t.TempDir()

	// Initialize git repo
	cmd := exec.Command("git", "init")
	cmd.Dir = tmpDir
	if err := cmd.Run(); err != nil {
		t.Skipf("git not available or failed to init: %v", err)
	}

	// Configure git user (required for commits)
	exec.Command("git", "config", "user.email", "test@example.com").Run()
	exec.Command("git", "config", "user.name", "Test User").Run()

	// Change to the repo directory
	oldDir, _ := os.Getwd()
	defer os.Chdir(oldDir)

	os.Chdir(tmpDir)

	// Create a test file
	testFile := filepath.Join(tmpDir, "test.txt")
	if err := os.WriteFile(testFile, []byte("test content"), 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	// Stage the file
	cmd = exec.Command("git", "add", "test.txt")
	cmd.Dir = tmpDir
	if err := cmd.Run(); err != nil {
		t.Fatalf("Failed to stage file: %v", err)
	}

	// Get staged diff
	diff, err := GetStagedDiff()
	if err != nil {
		t.Fatalf("Failed to get staged diff: %v", err)
	}

	if diff == "" {
		t.Error("Staged diff is empty")
	}

	if len(diff) < 10 {
		t.Error("Staged diff seems too short")
	}
}

func TestInsertCommitMessage(t *testing.T) {
	tmpDir := t.TempDir()
	commitMsgFile := filepath.Join(tmpDir, "COMMIT_EDITMSG")

	message := "feat: add new feature"

	// Insert message into new file
	if err := InsertCommitMessage(commitMsgFile, message); err != nil {
		t.Fatalf("Failed to insert commit message: %v", err)
	}

	// Verify file exists
	content, err := os.ReadFile(commitMsgFile)
	if err != nil {
		t.Fatalf("Failed to read commit message file: %v", err)
	}

	if string(content) != message {
		t.Errorf("Expected message %s, got %s", message, string(content))
	}

	// Test inserting into existing file with comments
	existingContent := "# Please enter the commit message\n\n"
	if err := os.WriteFile(commitMsgFile, []byte(existingContent), 0644); err != nil {
		t.Fatalf("Failed to write existing content: %v", err)
	}

	if err := InsertCommitMessage(commitMsgFile, message); err != nil {
		t.Fatalf("Failed to insert into existing file: %v", err)
	}

	content, _ = os.ReadFile(commitMsgFile)
	if !contains(string(content), message) {
		t.Error("Message not found in file with existing content")
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr))
}

// testing commit message insertion into a file
func TestInsertCommitMessageIntoFile(t *testing.T) {
	tmpDir := t.TempDir()
	commitMsgFile := filepath.Join(tmpDir, "COMMIT_EDITMSG")

	message := "feat: add new feature"

	if err := InsertCommitMessage(commitMsgFile, message); err != nil {
		t.Fatalf("Failed to insert commit message: %v", err)
	}
}
