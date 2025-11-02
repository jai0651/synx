package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/commitai/commitai/pkg/config"
)

// Config represents the application configuration
type Config struct {
	Provider string `json:"provider"`
	APIKey   string `json:"api_key"`
	Model    string `json:"model"`
}

// Manager handles configuration storage and retrieval
type Manager struct {
	storage *config.Storage
}

// NewManager creates a new configuration manager
func NewManager() (*Manager, error) {
	configPath := os.Getenv("COMMITAI_CONFIG_PATH")
	if configPath == "" {
		homeDir, err := os.UserHomeDir()
		if err != nil {
			return nil, fmt.Errorf("failed to get home directory: %w", err)
		}
		configPath = filepath.Join(homeDir, ".commitai", "config.json")
	}

	storage, err := config.NewStorage(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize storage: %w", err)
	}

	return &Manager{storage: storage}, nil
}

// Save saves the configuration
func (m *Manager) Save(cfg *Config) error {
	return m.storage.Save(cfg)
}

// Load loads the configuration
func (m *Manager) Load() (*Config, error) {
	var cfg Config
	if err := m.storage.Load(&cfg); err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	return &cfg, nil
}

// Remove deletes the configuration file
func (m *Manager) Remove() error {
	return m.storage.Remove()
}
