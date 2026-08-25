package shell

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/styx-tui/styx/internal/api"
	"github.com/styx-tui/styx/internal/config"
)

type mockShellAPI struct {
	api.API
	cfg *api.Config
}

func (m *mockShellAPI) GetConfigs(ctx context.Context) (*api.Config, error) {
	return m.cfg, nil
}

func TestResolveProxyAddr(t *testing.T) {
	apiMock := &mockShellAPI{
		cfg: &api.Config{MixedPort: 7890},
	}
	cfg := &config.Config{
		Proxy: config.ProxyConfig{
			HTTP: "http://127.0.0.1:8888",
		},
	}

	// 1. Live query takes precedence
	addr, err := ResolveProxyAddr(context.Background(), apiMock, cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if addr != "http://127.0.0.1:7890" {
		t.Fatalf("expected http://127.0.0.1:7890, got %s", addr)
	}

	// 2. Fallback to config when API nil or returns 0 ports
	apiEmpty := &mockShellAPI{cfg: &api.Config{}}
	addr2, err := ResolveProxyAddr(context.Background(), apiEmpty, cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if addr2 != "http://127.0.0.1:8888" {
		t.Fatalf("expected http://127.0.0.1:8888, got %s", addr2)
	}
}

func TestDetectInheritedEnv(t *testing.T) {
	os.Setenv("http_proxy", "http://127.0.0.1:7890")
	defer os.Unsetenv("http_proxy")

	env := DetectInheritedEnv()
	if !env.IsConfigured || env.HTTPProxy != "http://127.0.0.1:7890" {
		t.Fatalf("failed to detect inherited env: %+v", env)
	}
}

func TestShellInit(t *testing.T) {
	bash, err := ShellInit("bash")
	if err != nil || !strings.Contains(bash, "styx()") {
		t.Fatalf("invalid bash init: %v", err)
	}

	zsh, err := ShellInit("zsh")
	if err != nil || !strings.Contains(zsh, "styx()") {
		t.Fatalf("invalid zsh init: %v", err)
	}

	fish, err := ShellInit("fish")
	if err != nil || !strings.Contains(fish, "function styx") {
		t.Fatalf("invalid fish init: %v", err)
	}

	_, err = ShellInit("unknown")
	if err == nil {
		t.Fatalf("expected error for unknown shell")
	}
}
