package components

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/styx-tui/styx/internal/api"
	"github.com/styx-tui/styx/internal/tui/styles"
)

func TestHeaderFooterAndTabsUseExactFrameSize(t *testing.T) {
	st := styles.DefaultStyles()
	header := NewHeaderModel(st).SetSize(80).SetCore(true, "http://127.0.0.1:9090", "fake")
	if got := lipgloss.Width(header.View()); got != 80 {
		t.Fatalf("header width = %d, want 80", got)
	}
	if got := lipgloss.Height(header.View()); got != 2 {
		t.Fatalf("header height = %d, want 2", got)
	}
	footer := NewFooterModel(st).SetSize(80)
	if got := lipgloss.Width(footer.View(0, 0, "", false)); got != 80 {
		t.Fatalf("footer width = %d, want 80", got)
	}
	if got := lipgloss.Height(footer.View(0, 0, "", false)); got != 2 {
		t.Fatalf("footer height = %d, want 2", got)
	}
	tabs := RenderTabs(0, 80)
	if got := lipgloss.Width(tabs); got != 80 {
		t.Fatalf("tabs width = %d, want 80", got)
	}
	if got := lipgloss.Height(tabs); got != 1 {
		t.Fatalf("tabs height = %d, want 1", got)
	}
}

func TestProxyPanesKeepLabelsReadable(t *testing.T) {
	st := styles.DefaultStyles()
	groups := NewGroupsModel(st).SetSize(22, 19).SetGroups([]api.Proxy{{Name: "PROXY", Type: "Selector"}, {Name: "AI-Services", Type: "Selector"}})
	groupText := ansi.Strip(groups.View())
	if !strings.Contains(groupText, "Outbound Groups") {
		t.Fatalf("group title was clipped or wrapped: %q", groupText)
	}
	nodes := NewNodesModel(st).SetSize(57, 19).SetColumns(true, true).SetIndex(
		[]api.Proxy{{Name: "PROXY", Type: "Selector", Now: "HK-BGP-01", All: []string{"HK-BGP-01"}}},
		map[string]api.Proxy{"HK-BGP-01": {Name: "HK-BGP-01", Type: "Shadowsocks", Alive: true}},
	)
	nodeText := ansi.Strip(nodes.View(true))
	if !strings.Contains(nodeText, "HK-BGP-01") {
		t.Fatalf("node row was clipped or wrapped: %q", nodeText)
	}
	if got := lipgloss.Width(nodes.View(true)); got != 57 {
		t.Fatalf("nodes width = %d, want 57", got)
	}
}
