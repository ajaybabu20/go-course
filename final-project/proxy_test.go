package main

import (
	"net"
	"testing"
)

func TestIsPrivateIP(t *testing.T) {
	tests := []struct {
		name string
		ip   string
		want bool
	}{
		{"RFC1918 10.x", "10.0.0.1", true},
		{"RFC1918 172.16.x", "172.16.0.1", true},
		{"RFC1918 192.168.x", "192.168.1.1", true},
		{"Loopback", "127.0.0.1", true},
		{"AWS Metadata", "169.254.169.254", true},
		{"Link-local", "169.254.1.1", true},
		{"CGN", "100.64.0.1", true},
		{"Public IP", "1.1.1.1", false},
		{"Anthropic (example)", "104.18.0.1", false},
		{"Google DNS", "8.8.8.8", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ip := net.ParseIP(tt.ip)
			got := isPrivateIP(ip)
			if got != tt.want {
				t.Errorf("isPrivateIP(%s) = %v, want %v", tt.ip, got, tt.want)
			}
		})
	}
}

func TestLoadConfig(t *testing.T) {
	cfg, err := LoadConfig("config.yaml")
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}

	if cfg.ListenAddr != ":14322" {
		t.Errorf("expected :14322, got %s", cfg.ListenAddr)
	}

	if len(cfg.Rules) == 0 {
		t.Error("expected rules, got none")
	}

	// Check that anthropic rule exists
	found := false
	for _, r := range cfg.Rules {
		if r.Host == "api.anthropic.com" {
			found = true
			if r.AuthType != AuthTypeAPIKey {
				t.Errorf("expected api-key auth, got %s", r.AuthType)
			}
		}
	}
	if !found {
		t.Error("expected api.anthropic.com rule")
	}
}

func TestAllowlist(t *testing.T) {
	cfg := &Config{
		DefaultPolicy: "deny",
		Rules: []Rule{
			{Host: "api.anthropic.com", AuthType: AuthTypeAPIKey},
			{Host: "api.github.com", AuthType: AuthTypeBearer},
		},
	}

	proxy, err := NewProxy(cfg)
	if err != nil {
		t.Fatal(err)
	}

	// Allowed hosts
	if _, ok := proxy.rules["api.anthropic.com"]; !ok {
		t.Error("expected api.anthropic.com to be allowed")
	}

	// Denied hosts
	if _, ok := proxy.rules["evil.com"]; ok {
		t.Error("expected evil.com to be denied")
	}
}
