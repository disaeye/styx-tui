# Styx TUI

<div align="center">

```
  ███████╗████████╗██╗   ██╗██╗  ██╗
  ██╔════╝╚══██╔══╝╚██╗ ██╔╝╚██╗██╔╝
  ███████╗   ██║    ╚████╔╝  ╚███╔╝ 
  ╚════██║   ██║     ╚██╔╝   ██╔██╗ 
  ███████║   ██║      ██║   ██╔╝ ██╗
  ╚══════╝   ╚═╝      ╚═╝   ╚═╝  ╚═╝
```

**A modern, keyboard-driven, developer-first TUI dashboard for Mihomo (Clash.Meta) and terminal proxies.**

[![CI](https://github.com/styx-tui/styx/actions/workflows/ci.yml/badge.svg)](https://github.com/styx-tui/styx/actions)
[![Release](https://img.shields.io/github/v/release/styx-tui/styx?style=flat&color=7aa2f7)](https://github.com/styx-tui/styx/releases)
[![Go Version](https://img.shields.io/badge/go-1.25%2B-blue.svg)](https://golang.org)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

[Quickstart](#quickstart) • [Installation](#installation) • [Screenshots & Tabs](#screenshots--tabs) • [Keybindings](#keybindings) • [Configuration](#configuration) • [Shell Integration](#shell-integration)

</div>

---

## ⚡ Quickstart (Zero Install)

Run directly in your terminal without installing Go, Git, or downloading manually:

```bash
curl -fsSL https://raw.githubusercontent.com/styx-tui/styx/main/scripts/run.sh | bash
```

---

## 📸 Screenshots & Tabs

### 1. Proxies Tab (`1`) — Outbound Groups & Node Switching

Browse outbound proxy groups, view live delays, select nodes with instant feedback, toggle auto-group pins, and fuzzy filter nodes.

<div align="center">
  <img src="assets/demo-proxies.svg" alt="Styx Proxies Tab" width="100%"/>
</div>

---

### 2. Health Tab (`2`) — Developer Services Health Matrix

Concurrent latency probing against critical developer registries and APIs (GitHub, OpenAI, Anthropic, Docker Hub, NPM, PyPI, Crates.io, Go Proxy). Supports single-target test (`t`), full-matrix test (`T`/`r`), and auto-selecting the fastest node (`Enter`).

<div align="center">
  <img src="assets/demo-health.svg" alt="Styx Health Matrix Tab" width="100%"/>
</div>

---

## 📦 Installation

### Option 1: One-Line Install (Recommended)

Installs the standalone pre-compiled binary directly to `/usr/local/bin` (or `~/.local/bin`):

```bash
curl -fsSL https://raw.githubusercontent.com/styx-tui/styx/main/scripts/install.sh | bash
```

### Option 2: Go Install

```bash
go install github.com/styx-tui/styx/cmd/styx@latest
```

### Option 3: Manual Binary Download

Download pre-built binaries for macOS (Apple Silicon / Intel), Linux (x86_64 / arm64), and Windows from [GitHub Releases](https://github.com/styx-tui/styx/releases).

### Option 4: Build from Source

```bash
git clone https://github.com/styx-tui/styx.git
cd styx-tui
make build
# Binary is produced at bin/styx
```

---

## ⌨️ Keybindings

### Global

| Key | Action |
|:---|:---|
| `1` - `4` | Switch Tab: `1` Proxies, `2` Health, `3` Connections, `4` Logs |
| `m` | Cycle routing mode: `Rule` → `Global` → `Direct` |
| `L` | Toggle language (`English` / `简体中文`) |
| `/` | Open fuzzy filter search |
| `S` | Spawn interactive subshell with proxy env exported |
| `?` | Open Help modal popup |
| `q` / `Ctrl+C` | Quit Styx |

### Proxies Tab (`1`)

| Key | Action |
|:---|:---|
| `Enter` / `l` / `→` / `Tab` | Enter right nodes pane from groups list |
| `Enter` | **Switch selected proxy node immediately** (when in nodes pane) |
| `Esc` / `h` / `←` / `Shift+Tab`| Return to outbound groups list |
| `j` / `k` or `↑` / `↓` | Navigate items in active pane |
| `Space` | Pin / unpin node (URLTest / Fallback groups) |
| `t` | Test delay of selected node |
| `T` | Test delay of all nodes in selected group |

### Health Tab (`2`)

| Key | Action |
|:---|:---|
| `h` / `j` / `k` / `l` or `Arrows` | Navigate matrix grid (Nodes × Targets) |
| `t` | Test latency of selected developer service target |
| `T` / `r` | Run full health check matrix across all targets and nodes |
| `Enter` | Auto-switch group to the lowest latency node for current target |

---

## ⚙️ Configuration

Styx looks for its YAML configuration file in the following order:

1. `--config <path>` command-line flag
2. `$STYX_CONFIG` environment variable
3. `$XDG_CONFIG_HOME/styx/config.yaml`
4. `~/.config/styx/config.yaml`

If no file is found, Styx uses sensible defaults (`http://127.0.0.1:9090`).

### Example `config.yaml`

```yaml
core:
  api: "http://127.0.0.1:9090"
  secret: "" # Mihomo external controller secret

proxy:
  http: "http://127.0.0.1:7890"
  socks5: "socks5://127.0.0.1:7891"

language: "auto" # "auto", "zh-CN", "en"

health:
  timeout: 5000     # ms
  concurrency: 8    # concurrent probes
  nodes: []         # specific nodes to probe (empty = all in current group)
  targets:
    - name: "GitHub"
      url: "https://api.github.com"
      expected: "200"
    - name: "OpenAI"
      url: "https://api.openai.com/v1/models"
      expected: "401"

delay:
  url: "https://www.gstatic.com/generate_204"
  expected: "204"
  timeout: 5000
```

---

## 🐚 Shell Proxy Integration

### Export proxy variables into current shell

```bash
# Bash / Zsh
eval "$(styx env --export)"

# Fish
styx env --fish | source
```

### Run single command through proxy

```bash
styx run -- curl -I https://api.github.com
```

### Unset / Turn off proxy

```bash
eval "$(styx off)"
```

---

## 📄 License

MIT License. See [LICENSE](LICENSE) for details.
