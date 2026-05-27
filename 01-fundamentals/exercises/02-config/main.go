package main

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// ProxyRule defines a credential injection rule for a single host.
type ProxyRule struct {
	Host         string `yaml:"host"`
	HeaderName   string `yaml:"header_name"`
	HeaderPrefix string `yaml:"header_prefix,omitempty"`
	SecretRef    string `yaml:"secret_ref"`
}

// Config is the top-level proxy configuration.
type Config struct {
	ListenAddr string      `yaml:"listen_addr"`
	Rules      []ProxyRule `yaml:"rules"`
}

func loadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading config file: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parsing config YAML: %w", err)
	}

	return &cfg, nil
}

func main() {
	cfg, err := loadConfig("config.yaml")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Proxy will listen on: %s\n", cfg.ListenAddr)
	fmt.Printf("Rules configured: %d\n\n", len(cfg.Rules))

	for i, rule := range cfg.Rules {
		fmt.Printf("Rule %d:\n", i+1)
		fmt.Printf("  Host:       %s\n", rule.Host)
		fmt.Printf("  Header:     %s\n", rule.HeaderName)
		fmt.Printf("  Prefix:     %q\n", rule.HeaderPrefix)
		fmt.Printf("  Secret Ref: %s\n\n", rule.SecretRef)
	}
}
