package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStorage_SaveAndLoad(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "test.encrypted")

	storage, err := NewStorage(configPath)
	if err != nil {
		t.Fatalf("Failed to create storage: %v", err)
	}

	// Test data
	testData := map[string]string{
		"provider": "openai",
		"api_key":  "test-key-12345",
		"model":    "gpt-4",
	}

	// Save
	if err := storage.Save(testData); err != nil {
		t.Fatalf("Failed to save: %v", err)
	}

	// Verify file exists
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		t.Fatal("Config file was not created")
	}

	// Load
	var loadedData map[string]string
	if err := storage.Load(&loadedData); err != nil {
		t.Fatalf("Failed to load: %v", err)
	}

	// Verify data
	if loadedData["provider"] != testData["provider"] {
		t.Errorf("Expected provider %s, got %s", testData["provider"], loadedData["provider"])
	}
	if loadedData["api_key"] != testData["api_key"] {
		t.Errorf("Expected api_key %s, got %s", testData["api_key"], loadedData["api_key"])
	}
	if loadedData["model"] != testData["model"] {
		t.Errorf("Expected model %s, got %s", testData["model"], loadedData["model"])
	}
}

func TestStorage_Remove(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "test.encrypted")

	storage, err := NewStorage(configPath)
	if err != nil {
		t.Fatalf("Failed to create storage: %v", err)
	}

	// Save something first
	testData := map[string]string{"key": "value"}
	if err := storage.Save(testData); err != nil {
		t.Fatalf("Failed to save: %v", err)
	}

	// Remove
	if err := storage.Remove(); err != nil {
		t.Fatalf("Failed to remove: %v", err)
	}

	// Verify file is gone
	if _, err := os.Stat(configPath); !os.IsNotExist(err) {
		t.Fatal("Config file was not removed")
	}
}

func TestStorage_LoadNonExistent(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "nonexistent.encrypted")

	storage, err := NewStorage(configPath)
	if err != nil {
		t.Fatalf("Failed to create storage: %v", err)
	}

	var data map[string]string
	err = storage.Load(&data)
	if err == nil {
		t.Fatal("Expected error when loading non-existent file")
	}
	if !os.IsNotExist(err) {
		t.Errorf("Expected os.IsNotExist error, got: %v", err)
	}
}
