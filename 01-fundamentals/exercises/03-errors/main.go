package main

import (
	"errors"
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// ErrNotFound indicates the config file doesn't exist.
var ErrNotFound = errors.New("config file not found")

// ErrParse indicates the config file has invalid YAML.
var ErrParse = errors.New("config parse error")

type Config struct {
	ListenAddr string `yaml:"listen_addr"`
}

func loadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("%w: %s", ErrNotFound, path)
		}
		return nil, fmt.Errorf("reading file: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrParse, err)
	}

	return &cfg, nil
}

func main() {
	// Try loading a file that doesn't exist
	_, err := loadConfig("nonexistent.yaml")
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			fmt.Println("[HANDLED] File not found:", err)
		} else if errors.Is(err, ErrParse) {
			fmt.Println("[HANDLED] Parse error:", err)
		} else {
			fmt.Println("[UNHANDLED] Unexpected error:", err)
		}
	}

	// Try loading a file with invalid YAML
	os.WriteFile("bad.yaml", []byte("{{{{not yaml"), 0644)
	defer os.Remove("bad.yaml")

	_, err = loadConfig("bad.yaml")
	if err != nil {
		if errors.Is(err, ErrParse) {
			fmt.Println("[HANDLED] Parse error:", err)
		} else {
			fmt.Println("[UNHANDLED]", err)
		}
	}
}
