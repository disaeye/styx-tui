package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/styx-tui/styx/internal/api"
	"github.com/styx-tui/styx/internal/config"
)

func TestViewHasExactTerminalGeometry(t *testing.T) {
	cfg := config.Default()
	app := NewAppModel(&cfg, nil, nil)
	app.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	app.Update(GroupsLoadedMsg{Groups: []api.Proxy{{Name: "PROXY", Type: "Selector", Now: "HK", All: []string{"HK"}}}})
	app.Update(ProxiesFetchedMsg{Proxies: map[string]api.Proxy{"HK": {Name: "HK", Type: "Shadowsocks", Alive: true}}})

	view := app.View().Content
	if got := lipgloss.Width(view); got != 80 {
		t.Fatalf("view width = %d, want 80", got)
	}
	if got := lipgloss.Height(view); got != 24 {
		t.Fatalf("view height = %d, want 24", got)
	}
	for i, line := range strings.Split(view, "\n") {
		if got := lipgloss.Width(line); got != 80 {
			t.Errorf("line %d width = %d, want 80: %q", i, got, ansi.Strip(line))
		}
	}
}

func TestJoinColumnsKeepsPaneBoundaries(t *testing.T) {
	got := joinColumns("left\nrow2", "right\nrow2", 10, 20)
	lines := strings.Split(got, "\n")
	if len(lines) != 2 {
		t.Fatalf("line count = %d, want 2", len(lines))
	}
	for i, line := range lines {
		if width := lipgloss.Width(line); width != 31 {
			t.Errorf("line %d width = %d, want 31", i, width)
		}
		if !strings.Contains(ansi.Strip(line), "left") && i == 0 {
			t.Errorf("left pane missing from %q", ansi.Strip(line))
		}
	}
}
