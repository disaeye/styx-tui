package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/styx-tui/styx/internal/api"
	"github.com/styx-tui/styx/internal/config"
	"github.com/styx-tui/styx/internal/tui/layout"
)

func TestNodeSelectionWorkflowAndNavigation(t *testing.T) {
	cfg := config.Default()
	mockAPI := &appTestAPI{
		groups: []api.Proxy{
			{Name: "PROXY", Type: "Selector", Now: "HK-01", All: []string{"HK-01", "US-01"}},
		},
		proxies: map[string]api.Proxy{
			"HK-01": {Name: "HK-01", Type: "Shadowsocks", Alive: true},
			"US-01": {Name: "US-01", Type: "Shadowsocks", Alive: true},
		},
		config: api.Config{Mode: "rule"},
	}
	app := NewAppModel(&cfg, mockAPI, nil)
	app.ready = true
	app.width, app.height = 100, 30
	app.setDimensions(layout.Compute(100, 30))

	app.Update(GroupsLoadedMsg{Groups: mockAPI.groups})
	app.Update(ProxiesFetchedMsg{Proxies: mockAPI.proxies})

	// 1. Initial state is FocusGroups
	if app.focus != FocusGroups {
		t.Fatalf("expected FocusGroups, got %v", app.focus)
	}

	// 2. Pressing Enter / l / Right in Groups pane enters the Nodes pane
	app.Update(tea.KeyPressMsg{Text: "enter"})
	if app.focus != FocusNodes {
		t.Fatalf("expected FocusNodes after Enter on group, got %v", app.focus)
	}

	// 3. Navigate down to US-01
	app.Update(tea.KeyPressMsg{Text: "j"})
	if app.nodes.SelectedNodeName() != "US-01" {
		t.Fatalf("expected selected node US-01, got %s", app.nodes.SelectedNodeName())
	}

	// 4. Press Enter to switch node
	_, cmd := app.Update(tea.KeyPressMsg{Text: "enter"})
	if cmd == nil {
		t.Fatal("expected enter to emit switch command")
	}
	_ = cmd()
	if len(mockAPI.put) == 0 || mockAPI.put[0] != "PROXY=US-01" {
		t.Fatalf("expected PUT PROXY=US-01, got %v", mockAPI.put)
	}

	// 5. Esc / h / Left returns to Groups pane
	app.Update(tea.KeyPressMsg{Text: "esc"})
	if app.focus != FocusGroups {
		t.Fatalf("expected FocusGroups after Esc, got %v", app.focus)
	}

	// 6. Check that footer reflects context-aware guidance
	footerGroups := app.footer.View(0, int(FocusGroups), "", false)
	if !strings.Contains(footerGroups, "Browse Nodes") {
		t.Fatalf("footer for groups should guide user to Browse Nodes: %s", footerGroups)
	}
	footerNodes := app.footer.View(0, int(FocusNodes), "", false)
	if !strings.Contains(footerNodes, "Switch Proxy") || !strings.Contains(footerNodes, "Back to Groups") {
		t.Fatalf("footer for nodes should guide user to Switch Proxy & Back: %s", footerNodes)
	}
}
func TestHealthMatrixCheckWorkflow(t *testing.T) {
	cfg := config.Default()
	mockAPI := &appTestAPI{
		groups: []api.Proxy{
			{Name: "PROXY", Type: "Selector", Now: "HK-01", All: []string{"HK-01", "US-01"}},
		},
		proxies: map[string]api.Proxy{
			"HK-01": {Name: "HK-01", Type: "Shadowsocks", Alive: true},
			"US-01": {Name: "US-01", Type: "Shadowsocks", Alive: true},
		},
	}
	app := NewAppModel(&cfg, mockAPI, nil)
	app.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	app.Update(GroupsLoadedMsg{Groups: mockAPI.groups})
	app.Update(ProxiesFetchedMsg{Proxies: mockAPI.proxies})

	// Switch to Health tab
	app.Update(tea.KeyPressMsg{Text: "2"})
	if app.activeTab != 1 {
		t.Fatalf("expected activeTab 1 (Health), got %d", app.activeTab)
	}

	// Trigger health test for selected target
	_, cmd := app.Update(tea.KeyPressMsg{Text: "t"})
	if cmd == nil {
		t.Fatal("expected 't' key to trigger health check command")
	}

	// Trigger health test for all targets
	_, cmdAll := app.Update(tea.KeyPressMsg{Text: "T"})
	if cmdAll == nil {
		t.Fatal("expected 'T' key to trigger health check all command")
	}
}
