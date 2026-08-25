package components

import (
	"fmt"
	"sort"
	"strings"

	"github.com/sahilm/fuzzy"
	"github.com/styx-tui/styx/internal/api"
	"github.com/styx-tui/styx/internal/i18n"
	"github.com/styx-tui/styx/internal/tui/styles"
)

type nodeRow struct {
	name   string
	meta   api.Proxy
	delay  uint16
	active bool
	fixed  bool
}

type NodesModel struct {
	styles        styles.Styles
	width, height int
	groups        []api.Proxy
	nodes         map[string]api.Proxy
	group         api.Proxy
	rows          []nodeRow
	selected      int
	offset        int
	filter        string
	hideType      bool
	hideStatus    bool
}

func NewNodesModel(st styles.Styles) NodesModel {
	return NodesModel{styles: st, nodes: make(map[string]api.Proxy)}
}
func (m NodesModel) SetSize(w, h int) NodesModel {
	m.width, m.height = maxInt(w, 0), maxInt(h, 0)
	return m
}
func (m NodesModel) SetColumns(hideType, hideStatus bool) NodesModel {
	m.hideType, m.hideStatus = hideType, hideStatus
	return m
}
func (m NodesModel) SetIndex(groups []api.Proxy, nodes map[string]api.Proxy) NodesModel {
	m.groups = append([]api.Proxy(nil), groups...)
	m.nodes = nodes
	if len(m.groups) == 0 {
		m.group = api.Proxy{}
		m.rows = nil
		return m
	}
	if m.group.Name == "" {
		m.group = m.groups[0]
	}
	return m.ShowGroup(m.group.Name)
}
func (m NodesModel) SetProxies(proxies map[string]api.Proxy) NodesModel {
	m.nodes = proxies
	if m.group.Name != "" {
		return m.ShowGroup(m.group.Name)
	}
	return m
}
func (m NodesModel) SetCurrentGroup(name string) NodesModel { return m.ShowGroup(name) }
func (m NodesModel) ShowGroup(name string) NodesModel {
	for _, group := range m.groups {
		if group.Name == name {
			m.group = group
			break
		}
	}
	if m.group.Name == "" {
		if group, ok := m.nodes[name]; ok {
			m.group = group
		}
	}
	rows := make([]nodeRow, 0, len(m.group.All))
	for _, name := range m.group.All {
		meta := m.nodes[name]
		rows = append(rows, nodeRow{name: name, meta: meta, delay: latestDelay(meta), active: name == m.group.Now, fixed: name == m.group.Fixed})
	}
	sort.SliceStable(rows, func(i, j int) bool {
		if rows[i].active != rows[j].active {
			return rows[i].active
		}
		if rows[i].delay == 0 || rows[j].delay == 0 {
			return rows[i].delay != 0 && rows[j].delay == 0
		}
		return rows[i].delay < rows[j].delay
	})
	m.rows = rows
	m.selected, m.offset = 0, 0
	return m
}
func latestDelay(proxy api.Proxy) uint16 {
	if len(proxy.History) == 0 {
		return 0
	}
	return proxy.History[len(proxy.History)-1].Delay
}
func (m NodesModel) CursorUp() NodesModel   { return m.MoveUp() }
func (m NodesModel) CursorDown() NodesModel { return m.MoveDown() }
func (m NodesModel) Top() NodesModel {
	m.selected, m.offset = 0, 0
	return m
}
func (m NodesModel) Bottom() NodesModel {
	rows := m.filteredRows()
	if len(rows) > 0 {
		m.selected = len(rows) - 1
	}
	m.ensureVisible()
	return m
}
func (m NodesModel) MoveUp() NodesModel {
	if m.selected > 0 {
		m.selected--
	}
	m.ensureVisible()
	return m
}
func (m NodesModel) MoveDown() NodesModel {
	if m.selected < len(m.filteredRows())-1 {
		m.selected++
	}
	m.ensureVisible()
	return m
}
func (m NodesModel) ensureVisible() {
	visible := m.height - 4
	if visible < 1 {
		visible = 1
	}
	if m.selected < m.offset {
		m.offset = m.selected
	}
	if m.selected >= m.offset+visible {
		m.offset = m.selected - visible + 1
	}
}
func (m NodesModel) SetFilter(query string) NodesModel {
	m.filter, m.selected, m.offset = query, 0, 0
	return m
}
func (m NodesModel) FilterActive() bool { return strings.TrimSpace(m.filter) != "" }
func (m NodesModel) Query() string      { return m.filter }
func (m NodesModel) filteredRows() []nodeRow {
	if m.filter == "" {
		return m.rows
	}
	out := make([]nodeRow, 0, len(m.rows))
	for _, row := range m.rows {
		if fuzzyMatch(m.filter, row.name) {
			out = append(out, row)
		}
	}
	return out
}
func fuzzyMatch(query, candidate string) bool {
	for _, token := range strings.Fields(strings.ToLower(query)) {
		if len([]rune(token)) == 0 {
			continue
		}
		if len(fuzzy.Find(token, []string{strings.ToLower(candidate)})) == 0 {
			return false
		}
	}
	return true
}
func (m NodesModel) TopMatch() (string, bool) {
	rows := m.filteredRows()
	if len(rows) == 0 {
		return "", false
	}
	return rows[0].name, true
}
func (m NodesModel) SelectName(name string) NodesModel {
	for index, row := range m.filteredRows() {
		if row.name == name {
			m.selected = index
			m.ensureVisible()
			return m
		}
	}
	return m
}
func (m NodesModel) Selected() (string, api.Proxy, bool) {
	rows := m.filteredRows()
	if m.selected < 0 || m.selected >= len(rows) {
		return "", api.Proxy{}, false
	}
	return rows[m.selected].name, rows[m.selected].meta, true
}
func (m NodesModel) SelectedNodeName() string {
	name, _, _ := m.Selected()
	return name
}
func (m NodesModel) SelectedProxy() *api.Proxy {
	_, proxy, ok := m.Selected()
	if !ok {
		return nil
	}
	return &proxy
}
func (m NodesModel) Names() []string {
	rows := m.filteredRows()
	names := make([]string, 0, len(rows))
	for _, row := range rows {
		names = append(names, row.name)
	}
	return names
}

func (m NodesModel) View(focused bool) string {
	t := i18n.T()
	rows := m.filteredRows()
	innerWidth := paneContentWidth(m.width)
	var b strings.Builder
	title := t.Proxies.NodesTitle
	if m.group.Name != "" {
		title += ": " + m.group.Name
	}
	if m.FilterActive() {
		title += "  /" + m.filter
	}
	b.WriteString(padStyled(m.styles.Primary.Bold(true).Render(title), innerWidth) + "\n")
	if len(rows) == 0 {
		b.WriteString(padStyled(m.styles.Dim.Render(t.Proxies.NoNodes), innerWidth))
	} else {
		visible := m.height - 4
		if visible < 1 {
			visible = 1
		}
		end := m.offset + visible
		if end > len(rows) {
			end = len(rows)
		}
		for i := m.offset; i < end; i++ {
			row := rows[i]
			status := "○"
			if row.active {
				status = "●"
			} else if !row.meta.Alive || row.delay == 0 {
				status = "✕"
			}
			name := row.name
			if row.fixed {
				name = "[" + t.Proxies.Fixed + "] " + name
			}
			delay := t.Proxies.Timeout
			if row.delay > 0 {
				delay = fmt.Sprintf("%d%s", row.delay, t.Proxies.LatencyMs)
			}
			// Reserve the status marker, delay, optional type, selection marker,
			// and their separators before truncating the variable-width name.
			nameWidth := innerWidth - 6 - 7
			if !m.hideType {
				nameWidth -= 11
			}
			if nameWidth < 1 {
				nameWidth = 1
			}
			line := status + " " + padDisplay(name, nameWidth) + " " + padDisplay(delay, 7)
			if !m.hideType {
				line += " " + padDisplay(row.meta.Type, 10)
			}
			line = padDisplay(line, innerWidth-2)
			if i == m.selected {
				line = m.styles.NodeItemSelected.Render("▶ " + line)
			} else {
				line = m.styles.NodeItem.Render("  " + line)
			}
			b.WriteString(padStyled(line, innerWidth) + "\n")
		}
	}
	pane := m.styles.PaneInactive
	if focused {
		pane = m.styles.PaneActive
	}
	return pane.Width(m.width).Height(m.height).Render(strings.TrimSuffix(b.String(), "\n"))
}
