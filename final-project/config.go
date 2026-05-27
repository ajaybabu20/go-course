package main

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type AuthType string

const (
	AuthTypeBearer      AuthType = "bearer"
	AuthTypeAPIKey      AuthType = "api-key"
	AuthTypeAWSSigV4    AuthType = "aws-sigv4"
	AuthTypePassthrough AuthType = "passthrough"
)

type Rule struct {
	Host         string   `yaml:"host"`
	AuthType     AuthType `yaml:"auth_type"`
	HeaderName   string   `yaml:"header_name,omitempty"`
	HeaderPrefix string   `yaml:"header_prefix,omitempty"`
	SecretEnv    string   `yaml:"secret_env,omitempty"`
	AWSService   string   `yaml:"aws_service,omitempty"`
	AWSRegion    string   `yaml:"aws_region,omitempty"`
}

type Config struct {
	ListenAddr      string `yaml:"listen_addr"`
	HealthAddr      string `yaml:"health_addr"`
	DefaultPolicy   string `yaml:"default_policy"`
	BlockPrivateIPs bool   `yaml:"block_private_ips"`
	Rules           []Rule `yaml:"rules"`
}

func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading config: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parsing config: %w", err)
	}

	// Defaults
	if cfg.ListenAddr == "" {
		cfg.ListenAddr = ":14322"
	}
	if cfg.HealthAddr == "" {
		cfg.HealthAddr = ":14323"
	}
	if cfg.DefaultPolicy == "" {
		cfg.DefaultPolicy = "deny"
	}

	return &cfg, nil
}
