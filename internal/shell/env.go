package shell

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"

	tea "charm.land/bubbletea/v2"
	"github.com/styx-tui/styx/internal/api"
	"github.com/styx-tui/styx/internal/config"
)

var (
	ErrNotSupported = errors.New("shell integration is not supported on Windows")
	ErrUnresolvable = errors.New("cannot resolve proxy address: core offline and no fallback configured")
)

type ResolvedEnv struct {
	HTTPProxy    string
	HTTPSProxy   string
	AllProxy     string
	NoProxy      string
	IsConfigured bool
}

func ResolveProxyAddr(ctx context.Context, client api.API, cfg *config.Config) (string, error) {
	if client != nil {
		coreCfg, err := client.GetConfigs(ctx)
		if err == nil && coreCfg != nil {
			if coreCfg.MixedPort > 0 {
				return fmt.Sprintf("http://127.0.0.1:%d", coreCfg.MixedPort), nil
			}
			if coreCfg.Port > 0 {
				return fmt.Sprintf("http://127.0.0.1:%d", coreCfg.Port), nil
			}
			if coreCfg.SocksPort > 0 {
				return fmt.Sprintf("socks5://127.0.0.1:%d", coreCfg.SocksPort), nil
			}
		}
	}

	if cfg != nil {
		if cfg.Proxy.HTTP != "" {
			return cfg.Proxy.HTTP, nil
		}
		if cfg.Proxy.Socks5 != "" {
			return cfg.Proxy.Socks5, nil
		}
	}

	return "", ErrUnresolvable
}

func DetectInheritedEnv() ResolvedEnv {
	httpP := os.Getenv("http_proxy")
	if httpP == "" {
		httpP = os.Getenv("HTTP_PROXY")
	}
	httpsP := os.Getenv("https_proxy")
	if httpsP == "" {
		httpsP = os.Getenv("HTTPS_PROXY")
	}
	allP := os.Getenv("all_proxy")
	if allP == "" {
		allP = os.Getenv("ALL_PROXY")
	}
	noP := os.Getenv("no_proxy")
	if noP == "" {
		noP = os.Getenv("NO_PROXY")
	}

	isConf := httpP != "" || httpsP != "" || allP != ""

	return ResolvedEnv{
		HTTPProxy:    httpP,
		HTTPSProxy:   httpsP,
		AllProxy:     allP,
		NoProxy:      noP,
		IsConfigured: isConf,
	}
}

func FormatExport(addr string) string {
	noProxy := "localhost,127.0.0.1,::1"
	return fmt.Sprintf("export http_proxy=%q\nexport https_proxy=%q\nexport all_proxy=%q\nexport HTTP_PROXY=%q\nexport HTTPS_PROXY=%q\nexport ALL_PROXY=%q\nexport no_proxy=%q\nexport NO_PROXY=%q\n",
		addr, addr, addr, addr, addr, addr, noProxy, noProxy)
}

func FormatExportFish(addr string) string {
	noProxy := "localhost,127.0.0.1,::1"
	return fmt.Sprintf("set -gx http_proxy %q\nset -gx https_proxy %q\nset -gx all_proxy %q\nset -gx HTTP_PROXY %q\nset -gx HTTPS_PROXY %q\nset -gx ALL_PROXY %q\nset -gx no_proxy %q\nset -gx NO_PROXY %q\n",
		addr, addr, addr, addr, addr, addr, noProxy, noProxy)
}

func FormatUnset() string {
	return "unset http_proxy https_proxy all_proxy HTTP_PROXY HTTPS_PROXY ALL_PROXY no_proxy NO_PROXY\n"
}

func FormatUnsetFish() string {
	return "set -e http_proxy\nset -e https_proxy\nset -e all_proxy\nset -e HTTP_PROXY\nset -e HTTPS_PROXY\nset -e ALL_PROXY\nset -e no_proxy\nset -e NO_PROXY\n"
}

type SubshellExitedMsg struct{ Err error }

func SpawnSubshell(addr string) tea.Cmd {
	if runtime.GOOS == "windows" {
		return func() tea.Msg {
			return SubshellExitedMsg{Err: ErrNotSupported}
		}
	}

	shell := os.Getenv("SHELL")
	if shell == "" {
		shell = "/bin/sh"
	}

	c := exec.Command(shell, "-i")
	c.Env = append(os.Environ(),
		"http_proxy="+addr,
		"https_proxy="+addr,
		"all_proxy="+addr,
		"HTTP_PROXY="+addr,
		"HTTPS_PROXY="+addr,
		"ALL_PROXY="+addr,
		"STYX_SUBSHELL=1",
	)

	return tea.ExecProcess(c, func(err error) tea.Msg {
		return SubshellExitedMsg{Err: err}
	})
}

func RunWithProxy(ctx context.Context, addr string, args []string) error {
	if runtime.GOOS == "windows" {
		return ErrNotSupported
	}
	if len(args) == 0 {
		return errors.New("no command specified")
	}
	cmd := exec.CommandContext(ctx, args[0], args[1:]...)
	cmd.Env = append(os.Environ(),
		"http_proxy="+addr,
		"https_proxy="+addr,
		"all_proxy="+addr,
		"HTTP_PROXY="+addr,
		"HTTPS_PROXY="+addr,
		"ALL_PROXY="+addr,
		"STYX_SUBSHELL=1",
	)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
