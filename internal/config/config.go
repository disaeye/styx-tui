package config

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

var (
	// Mihomo expected-status syntax: one code, one optional range, then zero or more single-code alternatives.
	expectedRegex = regexp.MustCompile(`^\d{3}(-\d{3})?(/\d{3})*$`)
)

type Config struct {
	Core     CoreConfig   `yaml:"core"`
	Proxy    ProxyConfig  `yaml:"proxy"`
	Language string       `yaml:"language"`
	Health   HealthConfig `yaml:"health"`
	Delay    DelayConfig  `yaml:"delay"`
}

type CoreConfig struct {
	API    string `yaml:"api"`
	Secret string `yaml:"secret"`
}

type ProxyConfig struct {
	HTTP   string `yaml:"http"`
	Socks5 string `yaml:"socks5"`
}

type HealthConfig struct {
	Timeout     int            `yaml:"timeout"`
	Concurrency int            `yaml:"concurrency"`
	Nodes       []string       `yaml:"nodes"`
	Targets     []HealthTarget `yaml:"targets"`
}

type HealthTarget struct {
	Name     string `yaml:"name"`
	URL      string `yaml:"url"`
	Expected string `yaml:"expected"` // required — loader rejects targets without it
	Group    string `yaml:"group"`    // optional apply-to Selector
}

type DelayConfig struct {
	URL      string `yaml:"url"`
	Expected string `yaml:"expected"`
	Timeout  int    `yaml:"timeout"`
}

// DefaultPath returns the default configuration file path following XDG spec.
func DefaultPath() string {
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		return filepath.Join(xdg, "styx", "config.yaml")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(".", "config.yaml")
	}
	return filepath.Join(home, ".config", "styx", "config.yaml")
}

// Load reads and strictly decodes a YAML configuration file.
// If the file does not exist, it returns Default() without error.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			cfg := Default()
			return &cfg, nil
		}
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true) // strict decoding: reject unknown fields

	cfg := Default()
	if err := decoder.Decode(&cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return &cfg, nil
}

// Save writes the configuration to disk with mode 0600, creating parent directories if needed.
func (c *Config) Save(path string) error {
	if err := c.Validate(); err != nil {
		return err
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	var buf bytes.Buffer
	encoder := yaml.NewEncoder(&buf)
	encoder.SetIndent(2)
	if err := encoder.Encode(c); err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return fmt.Errorf("failed to open config file for writing: %w", err)
	}
	defer f.Close()

	if _, err := f.Write(buf.Bytes()); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}

// Validate checks the configuration for semantic errors according to §8.3.
func (c *Config) Validate() error {
	if strings.TrimSpace(c.Core.API) == "" {
		return errors.New("config: core.api must not be empty")
	}

	if c.Delay.Expected != "" && !expectedRegex.MatchString(c.Delay.Expected) {
		return fmt.Errorf("config: delay.expected '%s' does not match syntax ^\\d{3}(-\\d{3})?(/\\d{3}(-\\d{3})?)*$", c.Delay.Expected)
	}

	for i, target := range c.Health.Targets {
		if strings.TrimSpace(target.Name) == "" {
			return fmt.Errorf("config: health.targets[%d].name must not be empty", i)
		}
		if strings.TrimSpace(target.URL) == "" {
			return fmt.Errorf("config: health.targets[%d].url must not be empty", i)
		}
		if strings.TrimSpace(target.Expected) == "" {
			return fmt.Errorf("config: health.targets[%d].expected is required", i)
		}
		if !expectedRegex.MatchString(target.Expected) {
			return fmt.Errorf("config: health.targets[%d].expected '%s' does not match syntax ^\\d{3}(-\\d{3})?(/\\d{3}(-\\d{3})?)*$", i, target.Expected)
		}
	}

	return nil
}
