package components

import (
	"fmt"
	"strconv"

	"github.com/styx-tui/styx/internal/api"
	"github.com/styx-tui/styx/internal/i18n"
	"github.com/styx-tui/styx/internal/tui/styles"
)

type PreviewModel struct {
	styles  styles.Styles
	width   int
	height  int
	visible bool
	proxy   *api.Proxy
}

func NewPreviewModel(st styles.Styles) PreviewModel { return PreviewModel{styles: st, visible: true} }
func (m PreviewModel) SetSize(w, h int) PreviewModel {
	m.width, m.height = maxInt(w, 0), maxInt(h, 0)
	return m
}
func (m PreviewModel) SetWidth(w int) PreviewModel        { m.width = maxInt(w, 0); return m }
func (m PreviewModel) SetVisible(v bool) PreviewModel     { m.visible = v; return m }
func (m PreviewModel) SetNode(p api.Proxy) PreviewModel   { m.proxy = &p; return m }
func (m PreviewModel) SetProxy(p *api.Proxy) PreviewModel { m.proxy = p; return m }
func (m PreviewModel) Height() int {
	if !m.visible {
		return 0
	}
	return 3
}
func (m PreviewModel) View() string {
	if !m.visible {
		return ""
	}
	t := i18n.T()
	innerWidth := paneContentWidth(m.width)
	content := t.Proxies.NoNodes
	if m.proxy != nil {
		average, last := historyMetrics(m.proxy.History)
		content = fmt.Sprintf("%s │ %s │ UDP %s │ Avg %s │ History %d", m.proxy.Name, m.proxy.Type, boolMark(m.proxy.UDP), average, len(m.proxy.History))
		if last != "" {
			content += " │ Last test " + last
		}
	}
	content = padStyled(m.styles.PreviewContent.Render(content), innerWidth)
	return m.styles.PaneInactive.Width(m.width).Height(m.height).Render(content)
}
func historyMetrics(history []api.DelayEntry) (average, last string) {
	if len(history) == 0 {
		return "T/O", ""
	}
	start := len(history) - 5
	if start < 0 {
		start = 0
	}
	var total uint64
	var samples int
	for _, entry := range history[start:] {
		if entry.Delay == 0 {
			continue
		}
		total += uint64(entry.Delay)
		samples++
	}
	if samples == 0 {
		average = "T/O"
	} else {
		average = strconv.FormatUint(total/uint64(samples), 10) + "ms"
	}
	return average, history[len(history)-1].Time
}
func boolMark(v bool) string {
	if v {
		return "✓"
	}
	return "✕"
}
