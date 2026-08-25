package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultConfig(t *testing.T) {
	cfg := Default()
	if err := cfg.Validate(); err != nil {
		t.Fatalf("Default() should be valid, got: %v", err)
	}

	if cfg.Core.API != "http://127.0.0.1:9090" {
		t.Errorf("expected default Core.API http://127.0.0.1:9090, got %s", cfg.Core.API)
	}
	if len(cfg.Health.Targets) != 8 {
		t.Errorf("expected 8 default health targets, got %d", len(cfg.Health.Targets))
	}
	if cfg.Language != "auto" {
		t.Errorf("expected default Language 'auto', got %s", cfg.Language)
	}
}

func TestLoadSave(t *testing.T) {
	tmpDir := t.TempDir()
	cfgPath := filepath.Join(tmpDir, "sub", "config.yaml")

	cfg := Default()
	cfg.Core.Secret = "super-secret"
	cfg.Language = "zh"

	if err := cfg.Save(cfgPath); err != nil {
		t.Fatalf("failed to save config: %v", err)
	}

	// Verify file permission is 0600
	info, err := os.Stat(cfgPath)
	if err != nil {
		t.Fatalf("failed to stat config file: %v", err)
	}
	perm := info.Mode().Perm()
	if perm != 0o600 {
		t.Errorf("expected file mode 0600, got %o", perm)
	}

	loaded, err := Load(cfgPath)
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	if loaded.Core.Secret != "super-secret" {
		t.Errorf("expected secret 'super-secret', got '%s'", loaded.Core.Secret)
	}
	if loaded.Language != "zh" {
		t.Errorf("expected language 'zh', got '%s'", loaded.Language)
	}
}

func TestLoadNonExistentReturnsDefault(t *testing.T) {
	cfg, err := Load("/path/that/does/not/exist/config.yaml")
	if err != nil {
		t.Fatalf("expected nil error on non-existent path, got: %v", err)
	}
	if cfg.Core.API != "http://127.0.0.1:9090" {
		t.Errorf("expected default Core.API, got %s", cfg.Core.API)
	}
}

func TestStrictDecodingRejectsUnknownFields(t *testing.T) {
	tmpDir := t.TempDir()
	cfgPath := filepath.Join(tmpDir, "config.yaml")

	yamlContent := `
core:
  api: "http://127.0.0.1:9090"
  secret: ""
unknown_field: "invalid"
`
	if err := os.WriteFile(cfgPath, []byte(yamlContent), 0o600); err != nil {
		t.Fatalf("failed to write yaml: %v", err)
	}

	_, err := Load(cfgPath)
	if err == nil {
		t.Fatal("expected error when decoding unknown field, got nil")
	}
}

func TestValidation(t *testing.T) {
	tests := []struct {
		name    string
		modify  func(*Config)
		wantErr bool
	}{
		{
			name: "empty core api",
			modify: func(c *Config) {
				c.Core.API = ""
			},
			wantErr: true,
		},
		{
			name: "invalid delay expected format",
			modify: func(c *Config) {
				c.Delay.Expected = "invalid_status"
			},
			wantErr: true,
		},
		{
			name: "valid delay expected range",
			modify: func(c *Config) {
				c.Delay.Expected = "200-299/301/302"
			},
			wantErr: false,
		},
		{
			name: "missing target expected",
			modify: func(c *Config) {
				c.Health.Targets = []HealthTarget{
					{Name: "Target1", URL: "https://example.com", Expected: ""},
				}
			},
			wantErr: true,
		},
		{
			name: "missing target name",
			modify: func(c *Config) {
				c.Health.Targets = []HealthTarget{
					{Name: "", URL: "https://example.com", Expected: "200"},
				}
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := Default()
			tt.modify(&cfg)
			err := cfg.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
