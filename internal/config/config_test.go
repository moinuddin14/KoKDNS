package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefault(t *testing.T) {
	cfg := Default()

	if cfg.Listen.Port != 15353 {
		t.Errorf("expected default port 15353, got %d", cfg.Listen.Port)
	}

	if len(cfg.Upstream.Servers) == 0 {
		t.Error("expected default upstream servers")
	}

	if err := cfg.Validate(); err != nil {
		t.Errorf("default config should be valid: %v", err)
	}
}

func TestLoadFromFile(t *testing.T) {
	// Create a temp config file
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "test.yaml")

	content := `
listen:
  address: "127.0.0.1"
  port: 5454
  protocols:
    - udp
upstream:
  servers:
    - "8.8.8.8:53"
  timeout: 3s
cache:
  enabled: true
  max_entries: 500
  default_ttl: 60s
logging:
  level: "debug"
  format: "json"
`
	if err := os.WriteFile(configPath, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write test config: %v", err)
	}

	cfg, err := Load(configPath)
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	if cfg.Listen.Address != "127.0.0.1" {
		t.Errorf("expected address 127.0.0.1, got %s", cfg.Listen.Address)
	}

	if cfg.Listen.Port != 5454 {
		t.Errorf("expected port 5454, got %d", cfg.Listen.Port)
	}

	if cfg.Logging.Level != "debug" {
		t.Errorf("expected log level debug, got %s", cfg.Logging.Level)
	}
}

func TestValidation(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(*Config)
		wantErr bool
	}{
		{
			name:    "valid default",
			mutate:  func(c *Config) {},
			wantErr: false,
		},
		{
			name:    "invalid port",
			mutate:  func(c *Config) { c.Listen.Port = 0 },
			wantErr: true,
		},
		{
			name:    "no protocols",
			mutate:  func(c *Config) { c.Listen.Protocols = nil },
			wantErr: true,
		},
		{
			name:    "invalid protocol",
			mutate:  func(c *Config) { c.Listen.Protocols = []string{"http"} },
			wantErr: true,
		},
		{
			name:    "no upstream servers",
			mutate:  func(c *Config) { c.Upstream.Servers = nil },
			wantErr: true,
		},
		{
			name:    "invalid log level",
			mutate:  func(c *Config) { c.Logging.Level = "invalid" },
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := Default()
			tt.mutate(cfg)
			err := cfg.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestListenAddr(t *testing.T) {
	cfg := Default()
	cfg.Listen.Address = "192.168.1.1"
	cfg.Listen.Port = 1234

	expected := "192.168.1.1:1234"
	if got := cfg.ListenAddr(); got != expected {
		t.Errorf("expected %s, got %s", expected, got)
	}
}
