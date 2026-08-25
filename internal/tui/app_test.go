package tui

import (
	"context"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/styx-tui/styx/internal/api"
	"github.com/styx-tui/styx/internal/config"
	"github.com/styx-tui/styx/internal/tui/components"
	"github.com/styx-tui/styx/internal/tui/layout"
)

type appTestAPI struct {
	groups  []api.Proxy
	proxies map[string]api.Proxy
	config  api.Config
	version api.Version
	put     []string
	delete  []string
}

func (a *appTestAPI) GetGroups(context.Context) ([]api.Proxy, error)           { return a.groups, nil }
func (a *appTestAPI) GetProxies(context.Context) (map[string]api.Proxy, error) { return a.proxies, nil }
func (a *appTestAPI) SwitchProxy(_ context.Context, group, node string) error {
	a.put = append(a.put, group+"="+node)
	return nil
}
func (a *appTestAPI) ClearFixed(_ context.Context, group string) error {
	a.delete = append(a.delete, group)
	return nil
}
func (a *appTestAPI) TestProxyDelay(context.Context, string, string, string, int) (uint16, error) {
	return 42, nil
}
func (a *appTestAPI) GetConfigs(context.Context) (*api.Config, error) { return &a.config, nil }
func (a *appTestAPI) PatchConfigs(_ context.Context, patch map[string]any) error {
	if mode, ok := patch["mode"].(string); ok {
		a.config.Mode = mode
	}
	return nil
}
func (a *appTestAPI) ReloadConfigs(context.Context) error { return nil }
func (a *appTestAPI) GetProxyProviders(context.Context) (map[string]api.Provider, error) {
	return nil, nil
}
func (a *appTestAPI) UpdateProxyProvider(context.Context, string) error { return nil }
func (a *appTestAPI) CloseAllConnections(context.Context) error         { return nil }
func (a *appTestAPI) CloseConnection(context.Context, string) error     { return nil }
func (a *appTestAPI) GetVersion(context.Context) (*api.Version, error)  { return &a.version, nil }
func (a *appTestAPI) StreamTraffic(context.Context) (<-chan api.TrafficSnapshot, error) {
	ch := make(chan api.TrafficSnapshot)
	close(ch)
	return ch, nil
}
func (a *appTestAPI) StreamConnections(context.Context) (<-chan api.ConnectionsSnapshot, error) {
	ch := make(chan api.ConnectionsSnapshot)
	close(ch)
	return ch, nil
}
func (a *appTestAPI) StreamLogs(context.Context) (<-chan api.LogEntry, error) {
	ch := make(chan api.LogEntry)
	close(ch)
	return ch, nil
}
func testApp() *AppModel {
	cfg := config.Default()
	app := NewAppModel(&cfg, &appTestAPI{config: api.Config{Mode: "rule"}}, nil)
	app.ready = true
	app.width, app.height = 100, 30
	app.setDimensions(layout.Compute(100, 30))
	return app
}

func TestAppModelInit(t *testing.T) {
	app := testApp()
	if app.focus != FocusGroups {
		t.Errorf("initial focus = %v", app.focus)
	}
	app.nextFocus()
	if app.focus != FocusNodes {
		t.Errorf("next focus = %v", app.focus)
	}
	app.nextFocus()
	if app.focus != FocusGroups {
		t.Errorf("cycle focus = %v", app.focus)
	}
}

func TestAppModelView(t *testing.T) {
	app := testApp()
	app.width, app.height = 100, 30
	if app.View().Content == "" {
		t.Fatal("expected non-empty view")
	}
	app.width, app.height = 50, 14
	if app.View().Content == "" {
		t.Fatal("expected refusal view")
	}
}

func TestFilterOwnsKeys(t *testing.T) {
	app := testApp()
	app.filterMode = true
	app.filter = app.filter.Focus()
	_, cmd := app.Update(tea.KeyPressMsg{Text: "q"})
	if cmd != nil {
		t.Fatal("filter key q produced a command; global quit leaked")
	}
	if app.filter.Query() != "q" {
		t.Fatalf("filter query = %q, want q", app.filter.Query())
	}
}

func TestGlobalRevealAndOrdering(t *testing.T) {
	groups := []api.Proxy{{Name: "PROXY", Type: "Selector", All: []string{"HK"}}, {Name: "GLOBAL", Type: "Selector", All: []string{"HK"}}, {Name: "Hidden", Type: "Selector", Hidden: true}, {Name: "DIRECT", Type: "Direct"}}
	model := components.NewGroupsModel(testApp().styles).SetGroups(groups)
	if got := model.Groups()[0].Name; got != "PROXY" {
		t.Fatalf("rule order = %q", got)
	}
	model = model.SetMode("global")
	if got := model.Groups()[0].Name; got != "GLOBAL" {
		t.Fatalf("global first = %q", got)
	}
	model = model.SetMode("rule")
	if got := model.Groups()[0].Name; got != "PROXY" {
		t.Fatalf("rule first = %q", got)
	}
}

func TestGroupOrdering(t *testing.T) {
	groups := []api.Proxy{{Name: "z", Type: "Selector"}, {Name: "a", Type: "URLTest"}}
	model := components.NewGroupsModel(testApp().styles).SetGroups(groups)
	got := model.Groups()
	if got[0].Name != "z" || got[1].Name != "a" {
		t.Fatalf("ordering changed: %+v", got)
	}
}

func TestOrderedGroupsPopulateNodes(t *testing.T) {
	apiMock := &appTestAPI{
		groups:  []api.Proxy{{Name: "SECOND", Type: "Selector", All: []string{"node-b"}}, {Name: "FIRST", Type: "Selector", Now: "node-a", All: []string{"node-a"}}},
		proxies: map[string]api.Proxy{"node-a": {Name: "node-a", Type: "SS", Alive: true}, "node-b": {Name: "node-b", Type: "VMess", Alive: true}},
		config:  api.Config{Mode: "rule"},
		version: api.Version{Version: "fake"},
	}
	app := NewAppModel(func() *config.Config { c := config.Default(); return &c }(), apiMock, nil)
	app.Update(GroupsLoadedMsg{Groups: apiMock.groups})
	app.Update(ProxiesFetchedMsg{Proxies: apiMock.proxies})
	if app.currentGroup != "SECOND" || app.nodes.SelectedNodeName() != "node-b" {
		t.Fatalf("group/node state = %q/%q", app.currentGroup, app.nodes.SelectedNodeName())
	}
	_, cmd := app.Update(tea.KeyPressMsg{Text: "tab"})
	if cmd != nil {
		t.Fatal("focus change should not issue a command")
	}
	_, cmd = app.Update(tea.KeyPressMsg{Text: "enter"})
	if cmd == nil {
		t.Fatal("expected switch command")
	}
	message := cmd().(ProxySwitchMsg)
	if message.Group != "SECOND" || message.Node != "node-b" {
		t.Fatalf("unexpected switch message: %#v", message)
	}
	if len(apiMock.put) != 1 || apiMock.put[0] != "SECOND=node-b" {
		t.Fatalf("switch request = %v", apiMock.put)
	}
}

func TestAutoGroupEnterTogglesPin(t *testing.T) {
	apiMock := &appTestAPI{
		groups:  []api.Proxy{{Name: "AUTO", Type: "URLTest", Fixed: "node-a", All: []string{"node-a"}}},
		proxies: map[string]api.Proxy{"node-a": {Name: "node-a", Alive: true}},
		config:  api.Config{Mode: "rule"},
	}
	app := NewAppModel(func() *config.Config { c := config.Default(); return &c }(), apiMock, nil)
	app.Update(GroupsLoadedMsg{Groups: apiMock.groups})
	app.Update(ProxiesFetchedMsg{Proxies: apiMock.proxies})
	app.ready = true
	app.setDimensions(layout.Compute(100, 30))
	app.focus = FocusNodes
	cmd := app.switchSelectedCmd()
	if cmd == nil {
		t.Fatal("expected unpin command")
	}
	if msg := cmd(); msg.(ProxyUnpinMsg).Group != "AUTO" {
		t.Fatalf("unexpected unpin message: %#v", msg)
	}
}

func TestStaleSwitchIgnored(t *testing.T) {
	app := testApp()
	app.switchSeq = 2
	_, cmd := app.Update(ProxySwitchMsg{Group: "PROXY", Node: "HK", Seq: 1})
	if cmd != nil {
		t.Fatal("stale switch produced command")
	}
	if app.toastMsg != "" {
		t.Fatalf("stale switch changed toast: %q", app.toastMsg)
	}
}
