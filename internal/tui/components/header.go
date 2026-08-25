package components

import (
	"fmt"
	"strings"

	"github.com/styx-tui/styx/internal/api"
	"github.com/styx-tui/styx/internal/i18n"
	"github.com/styx-tui/styx/internal/tui/styles"
)

type HeaderModel struct {
	styles     styles.Styles
	width      int
	compact    bool
	coreAddr   string
	coreOnline bool
	version    string
	envAddr    string
	mode       string
	up, down   int64
}

func NewHeaderModel(st styles.Styles) HeaderModel   { return HeaderModel{styles: st, mode: "rule"} }
func (m HeaderModel) SetSize(w int) HeaderModel     { m.width = maxInt(w, 0); return m }
func (m HeaderModel) SetWidth(w int) HeaderModel    { return m.SetSize(w) }
func (m HeaderModel) SetCompact(v bool) HeaderModel { m.compact = v; return m }
func (m HeaderModel) SetTraffic(s api.TrafficSnapshot) HeaderModel {
	m.up, m.down = s.Up, s.Down
	return m
}
func (m HeaderModel) SetCore(online bool, addr, version string) HeaderModel {
	m.coreOnline, m.coreAddr, m.version = online, addr, version
	return m
}
func (m HeaderModel) SetCoreStatus(online bool, version string) HeaderModel {
	return m.SetCore(online, m.coreAddr, version)
}
func (m HeaderModel) SetEnv(addr string) HeaderModel { m.envAddr = addr; return m }
func (m HeaderModel) SetEnvProxy(active bool) HeaderModel {
	if active {
		m.envAddr = "on"
	} else {
		m.envAddr = "off"
	}
	return m
}
func (m HeaderModel) SetMode(mode string) HeaderModel    { m.mode = strings.ToLower(mode); return m }
func (m HeaderModel) SetConfig(c api.Config) HeaderModel { return m.SetMode(c.Mode) }
func (m HeaderModel) Mode() string                       { return m.mode }
func (m HeaderModel) Height() int {
	if m.compact {
		return 2
	}
	return 3
}

func (m HeaderModel) View() string {
	t := i18n.T()
	status := m.styles.Danger.Render("○ " + t.Header.CoreOffline)
	if m.coreOnline {
		status = m.styles.Success.Render("● " + t.Header.CoreOnline)
	}
	addr := m.coreAddr
	if addr == "" {
		addr = "127.0.0.1:9090"
	}
	line := fmt.Sprintf("%s %s │ Core: %s %s │ Mode: [%s]", m.styles.Logo.Render("⚡ STYX"), m.version, status, addr, m.mode)
	if !m.compact {
		env := m.envAddr
		if env == "" {
			env = "off"
		}
		line += fmt.Sprintf(" │ Env: %s │ ↑ %dB/s ↓ %dB/s", env, m.up, m.down)
	}
	innerWidth := maxInt(m.width-2, 0)
	line = padStyled(line, innerWidth)
	if m.compact {
		return m.styles.Header.Width(m.width).Render(line)
	}
	separator := padStyled(m.styles.Border.Render(strings.Repeat("━", innerWidth)), innerWidth)
	return m.styles.Header.Width(m.width).Render(line + "\n" + separator)
}

func RenderTabs[T ~int](active T, width int) string {
	t := i18n.T()
	labels := []string{t.Tabs.Proxies, t.Tabs.Health, t.Tabs.Connections, t.Tabs.Logs}
	var out []string
	for i, label := range labels {
		text := "  " + label
		if i == int(active) {
			text = "▸ " + label
			out = append(out, styles.DefaultStyles().ActiveTab.Render(text))
		} else {
			out = append(out, styles.DefaultStyles().InactiveTab.Render(text))
		}
	}
	return padStyled(strings.Join(out, "  "), width)
}
