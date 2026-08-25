package components

import (
	"fmt"
	"sort"
	"strings"

	"github.com/styx-tui/styx/internal/api"
	"github.com/styx-tui/styx/internal/tui/styles"
)

type SortBy int

const (
	SortByUpload SortBy = iota
	SortByDownload
	SortByHost
)

type ConnectionsModel struct {
	styles        styles.Styles
	width, height int
	cursor        int
	sortBy        SortBy
	snapshot      api.ConnectionsSnapshot
	conns         []api.Connection
}

func NewConnectionsModel(st styles.Styles) ConnectionsModel {
	return ConnectionsModel{styles: st, sortBy: SortByDownload}
}
func (m ConnectionsModel) SetSize(w, h int) ConnectionsModel { m.width, m.height = w, h; return m }
func (m ConnectionsModel) SetSnapshot(s api.ConnectionsSnapshot) ConnectionsModel {
	m.snapshot = s
	m.conns = append([]api.Connection(nil), s.Connections...)
	m.sortConnections()
	return m
}
func (m *ConnectionsModel) sortConnections() {
	sort.SliceStable(m.conns, func(i, j int) bool {
		switch m.sortBy {
		case SortByUpload:
			return m.conns[i].Upload > m.conns[j].Upload
		case SortByHost:
			return m.conns[i].Metadata.Host < m.conns[j].Metadata.Host
		default:
			return m.conns[i].Download > m.conns[j].Download
		}
	})
}
func (m ConnectionsModel) CycleSort() ConnectionsModel {
	m.sortBy = (m.sortBy + 1) % 3
	m.sortConnections()
	return m
}
func (m ConnectionsModel) MoveDown() ConnectionsModel {
	if m.cursor < len(m.conns)-1 {
		m.cursor++
	}
	return m
}
func (m ConnectionsModel) MoveUp() ConnectionsModel {
	if m.cursor > 0 {
		m.cursor--
	}
	return m
}
func (m ConnectionsModel) SelectedConnection() *api.Connection {
	if m.cursor < 0 || m.cursor >= len(m.conns) {
		return nil
	}
	return &m.conns[m.cursor]
}
func formatBytes(n int64) string {
	if n < 1024 {
		return fmt.Sprintf("%dB", n)
	}
	return fmt.Sprintf("%.1fK", float64(n)/1024)
}
func (m ConnectionsModel) View() string {
	var b strings.Builder
	label := []string{"Download", "Upload", "Host"}[m.sortBy]
	b.WriteString(m.styles.SectionTitle.Render(fmt.Sprintf(" Connections (%d active) [Sort: %s] ", len(m.conns), label)) + "\n")
	if len(m.conns) == 0 {
		b.WriteString(m.styles.Dim.Render(" No active connections (waiting for traffic through proxy)"))
		return m.styles.ActivePane.Width(m.width - 2).Height(m.height - 2).Render(b.String())
	}
	b.WriteString(m.styles.Dim.Render(" HOST                         NETWORK  TYPE       RULE             ↓ DOWNLOAD   ↑ UPLOAD\n"))
	maxVisible := m.height - 4
	if maxVisible < 1 {
		maxVisible = 1
	}
	start := 0
	if m.cursor >= maxVisible {
		start = m.cursor - maxVisible + 1
	}
	end := start + maxVisible
	if end > len(m.conns) {
		end = len(m.conns)
	}
	for i := start; i < end; i++ {
		c := m.conns[i]
		host := c.Metadata.Host
		if host == "" {
			host = c.Metadata.Destination
		}
		if c.Metadata.DestPort != "" {
			host += ":" + c.Metadata.DestPort
		}
		line := fmt.Sprintf(" %-28s %-8s %-10s %-15s %10s %10s", host, c.Metadata.Network, c.Metadata.Type, c.Rule, formatBytes(c.Download), formatBytes(c.Upload))
		if i == m.cursor {
			b.WriteString(m.styles.RowSelected.Render(line))
		} else {
			b.WriteString(m.styles.NodeItem.Render(line))
		}
		b.WriteString("\n")
	}
	return m.styles.ActivePane.Width(m.width - 2).Height(m.height - 2).Render(b.String())
}
