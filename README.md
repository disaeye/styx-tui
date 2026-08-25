# ⚡ Styx (styx-tui)

> **The Bridge Across Networks** — A modern, developer-first TUI dashboard for Mihomo (Clash.Meta) & terminal proxy environments, built with Go & Bubble Tea.

---

## ✨ Features

- 🎨 **Modern & Aesthetic TUI**: Clean, responsive terminal UI powered by Charm's [Bubble Tea](https://github.com/charmbracelet/bubbletea) and [Lip Gloss](https://github.com/charmbracelet/lipgloss).
- 🔄 **Two-Way Shell Synchronization**: Visual indicator for `http_proxy` / `https_proxy` / `all_proxy` with seamless toggle and subshell spawning.
- 🎯 **Target-based Health Checks**: Real-time connectivity matrix for GitHub, OpenAI, Claude, Docker Hub, and package registries.
- ⚡ **Lightning Fast & Concurrent**: Low memory footprint (~15-20MB), instant switching, and smart latency ranking.
- 🔍 **Fuzzy Search & Selector**: Quickly filter proxy groups and nodes with instant preview.

---

## 🛠️ Installation & Usage

*(Work in progress)*

```bash
# Launch TUI dashboard
styx

# Quick shell environment proxy toggle
styx on
styx off

# Execute a single command with proxy enabled
styx run git clone https://github.com/...
```

---

## 📄 License

MIT License.
