package components

import (
	"fmt"
	"strings"

	"github.com/styx-tui/styx/internal/api"
	"github.com/styx-tui/styx/internal/i18n"
	"github.com/styx-tui/styx/internal/tui/styles"
)

type GroupsModel struct {
	styles   styles.Styles
	width    int
	height   int
	focused  bool
	groups   []api.Proxy
	raw      []api.Proxy
	mode     string
	selected int
	offset   int
}

func NewGroupsModel(st styles.Styles) GroupsModel { return GroupsModel{styles: st} }

func (m GroupsModel) SetSize(w, h int) GroupsModel {
	m.width, m.height = maxInt(w, 0), maxInt(h, 0)
	m.ensureVisible()
	return m
}
func (m GroupsModel) SetFocused(v bool) GroupsModel { m.focused = v; return m }
func (m GroupsModel) SetGroups(groups []api.Proxy) GroupsModel {
	m.raw = append([]api.Proxy(nil), groups...)
	return m.refilter()
}
func (m GroupsModel) SetProxies(proxies map[string]api.Proxy) GroupsModel {
	if len(m.raw) > 0 {
		return m
	}
	groups := make([]api.Proxy, 0, len(proxies))
	for _, proxy := range proxies {
		groups = append(groups, proxy)
	}
	return m.SetGroups(groups)
}
func (m GroupsModel) SetMode(mode string) GroupsModel {
	m.mode = strings.ToLower(mode)
	return m.refilter()
}
func (m GroupsModel) UpdateNow(group, node string) GroupsModel {
	for i, g := range m.raw {
		if g.Name == group {
			m.raw[i].Now = node
		}
	}
	return m.refilter()
}
func (m GroupsModel) UpdateFixed(group, node string) GroupsModel {
	for i, g := range m.raw {
		if g.Name == group {
			m.raw[i].Fixed = node
		}
	}
	return m.refilter()
}
func (m GroupsModel) refilter() GroupsModel {
	filtered := make([]api.Proxy, 0, len(m.raw)+1)
	if m.mode == "global" {
		for _, p := range m.raw {
			if strings.EqualFold(p.Name, "GLOBAL") {
				filtered = append(filtered, p)
				break
			}
		}
	}
	for _, p := range m.raw {
		if p.Hidden || strings.EqualFold(p.Name, "GLOBAL") {
			continue
		}
		switch strings.ToLower(p.Type) {
		case "selector", "urltest", "fallback", "loadbalance":
			filtered = append(filtered, p)
		}
	}
	m.groups = filtered
	if len(m.groups) == 0 {
		m.selected, m.offset = 0, 0
	} else if m.selected >= len(m.groups) {
		m.selected = len(m.groups) - 1
	}
	m.ensureVisible()
	return m
}
func (m GroupsModel) ensureVisible() {
	visible := m.height - 3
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
func (m GroupsModel) CursorUp() GroupsModel   { return m.MoveUp() }
func (m GroupsModel) CursorDown() GroupsModel { return m.MoveDown() }
func (m GroupsModel) Top() GroupsModel        { m.selected, m.offset = 0, 0; return m }
func (m GroupsModel) Bottom() GroupsModel {
	if len(m.groups) > 0 {
		m.selected = len(m.groups) - 1
	}
	m.ensureVisible()
	return m
}
func (m GroupsModel) MoveUp() GroupsModel {
	if m.selected > 0 {
		m.selected--
	}
	m.ensureVisible()
	return m
}
func (m GroupsModel) MoveDown() GroupsModel {
	if m.selected < len(m.groups)-1 {
		m.selected++
	}
	m.ensureVisible()
	return m
}
func (m GroupsModel) Selected() (api.Proxy, bool) {
	if m.selected < 0 || m.selected >= len(m.groups) {
		return api.Proxy{}, false
	}
	return m.groups[m.selected], true
}
func (m GroupsModel) SelectedGroup() string {
	p, ok := m.Selected()
	if !ok {
		return ""
	}
	return p.Name
}
func (m GroupsModel) SelectGroup(name string) GroupsModel {
	for i, group := range m.groups {
		if group.Name == name {
			m.selected = i
			m.ensureVisible()
			break
		}
	}
	return m
}
func (m GroupsModel) HasGroup(name string) bool {
	for _, group := range m.groups {
		if group.Name == name {
			return true
		}
	}
	return false
}
func (m GroupsModel) Groups() []api.Proxy                      { return append([]api.Proxy(nil), m.groups...) }
func (m GroupsModel) Update(msg any) (GroupsModel, func() any) { return m, nil }

func (m GroupsModel) View() string {
	t := i18n.T()
	innerWidth := paneContentWidth(m.width)
	var b strings.Builder
	b.WriteString(padStyled(m.styles.Primary.Bold(true).Render(t.Proxies.GroupsTitle), innerWidth) + "\n")
	if len(m.groups) == 0 {
		b.WriteString(padStyled(m.styles.Dim.Render(t.Proxies.NoGroups), innerWidth))
	} else {
		visible := m.height - 3
		if visible < 1 {
			visible = 1
		}
		end := m.offset + visible
		if end > len(m.groups) {
			end = len(m.groups)
		}
		for i := m.offset; i < end; i++ {
			g := m.groups[i]
			name := g.Name
			if strings.EqualFold(g.Name, "GLOBAL") {
				name = "🌐 GLOBAL"
			}
			badge := fmt.Sprintf("[%s]", g.Type)
			if g.Fixed != "" {
				badge += " [" + t.Proxies.Fixed + "]"
			}
			prefix := "  "
			if i == m.selected {
				prefix = "▶ "
			}
			nameWidth := (innerWidth - 2) * 2 / 3
			if nameWidth < 1 {
				nameWidth = 1
			}
			badgeWidth := innerWidth - 2 - nameWidth - 1
			if badgeWidth < 1 {
				badgeWidth = 1
			}
			line := prefix + padDisplay(name, nameWidth) + " " + padDisplay(badge, badgeWidth)
			line = padDisplay(line, innerWidth)
			if i == m.selected {
				if m.focused {
					line = m.styles.GroupSelected.Render(line)
				} else {
					line = m.styles.RowSelectedUnfocused.Render(line)
				}
			} else {
				line = m.styles.GroupItem.Render(line)
			}
			b.WriteString(line + "\n")
		}
	}
	pane := m.styles.PaneInactive
	if m.focused {
		pane = m.styles.PaneActive
	}
	return pane.Width(m.width).Height(m.height).Render(strings.TrimSuffix(b.String(), "\n"))
}
