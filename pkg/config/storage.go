package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// Storage handles configuration storage
type Storage struct {
	path string
}

// NewStorage creates a new storage instance
func NewStorage(path string) (*Storage, error) {
	// Create directory if it doesn't exist
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, fmt.Errorf("failed to create config directory: %w", err)
	}

	return &Storage{
		path: path,
	}, nil
}

// Save saves data as JSON to disk with restricted permissions
func (s *Storage) Save(data interface{}) error {
	// Marshal to JSON with indentation for readability
	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal data: %w", err)
	}

	// Write with restricted permissions (0600 = read/write for owner only)
	if err := os.WriteFile(s.path, jsonData, 0600); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}

// Load loads and unmarshals JSON data from disk
func (s *Storage) Load(data interface{}) error {
	// Read file
	jsonData, err := os.ReadFile(s.path)
	if err != nil {
		return err
	}

	// Unmarshal JSON
	if err := json.Unmarshal(jsonData, data); err != nil {
		return fmt.Errorf("failed to unmarshal data: %w", err)
	}

	return nil
}

// Remove deletes the configuration file
func (s *Storage) Remove() error {
	if err := os.Remove(s.path); err != nil && !os.IsNotExist(err) {
		return err
	}

	return nil
}
