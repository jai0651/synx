package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestManager_SaveAndLoad(t *testing.T) {
	tmpDir := t.TempDir()
	os.Setenv("COMMITAI_CONFIG_PATH", filepath.Join(tmpDir, "test.encrypted"))
	defer os.Unsetenv("COMMITAI_CONFIG_PATH")

	cfgMgr, err := NewManager()
	if err != nil {
		t.Fatalf("Failed to create manager: %v", err)
	}

	cfg := &Config{
		Provider: "openai",
		APIKey:   "test-key-12345",
		Model:    "gpt-4",
	}

	// Save
	if err := cfgMgr.Save(cfg); err != nil {
		t.Fatalf("Failed to save: %v", err)
	}

	// Load
	loadedCfg, err := cfgMgr.Load()
	if err != nil {
		t.Fatalf("Failed to load: %v", err)
	}

	if loadedCfg == nil {
		t.Fatal("Loaded config is nil")
	}

	// Verify
	if loadedCfg.Provider != cfg.Provider {
		t.Errorf("Expected provider %s, got %s", cfg.Provider, loadedCfg.Provider)
	}
	if loadedCfg.APIKey != cfg.APIKey {
		t.Errorf("Expected api key %s, got %s", cfg.APIKey, loadedCfg.APIKey)
	}
	if loadedCfg.Model != cfg.Model {
		t.Errorf("Expected model %s, got %s", cfg.Model, loadedCfg.Model)
	}
}

func TestManager_LoadNonExistent(t *testing.T) {
	tmpDir := t.TempDir()
	os.Setenv("COMMITAI_CONFIG_PATH", filepath.Join(tmpDir, "nonexistent.encrypted"))
	defer os.Unsetenv("COMMITAI_CONFIG_PATH")

	cfgMgr, err := NewManager()
	if err != nil {
		t.Fatalf("Failed to create manager: %v", err)
	}

	cfg, err := cfgMgr.Load()
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if cfg != nil {
		t.Error("Expected nil config for non-existent file")
	}
}

func TestManager_Remove(t *testing.T) {
	tmpDir := t.TempDir()
	os.Setenv("COMMITAI_CONFIG_PATH", filepath.Join(tmpDir, "test.encrypted"))
	defer os.Unsetenv("COMMITAI_CONFIG_PATH")

	cfgMgr, err := NewManager()
	if err != nil {
		t.Fatalf("Failed to create manager: %v", err)
	}

	// Save something first
	cfg := &Config{
		Provider: "openai",
		APIKey:   "test-key",
		Model:    "gpt-4",
	}
	if err := cfgMgr.Save(cfg); err != nil {
		t.Fatalf("Failed to save: %v", err)
	}

	// Remove
	if err := cfgMgr.Remove(); err != nil {
		t.Fatalf("Failed to remove: %v", err)
	}

	// Verify it's gone
	cfg, err = cfgMgr.Load()
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if cfg != nil {
		t.Error("Config should be nil after removal")
	}
}
