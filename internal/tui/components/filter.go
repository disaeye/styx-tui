package components

import (
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/styx-tui/styx/internal/tui/styles"
)

type FilterCommittedMsg struct{}
type FilterCancelledMsg struct{}

type FilterModel struct {
	styles styles.Styles
	input  textinput.Model
	width  int
	active bool
}

func NewFilterModel(st styles.Styles) FilterModel {
	in := textinput.New()
	in.Prompt = "/"
	in.Placeholder = "filter"
	in.CharLimit = 128
	return FilterModel{styles: st, input: in}
}
func (m FilterModel) SetSize(w int) FilterModel {
	m.width = w
	m.input.SetWidth(maxInt(1, w-6))
	return m
}
func (m FilterModel) Open() (FilterModel, tea.Cmd) { m.active = true; return m, m.input.Focus() }
func (m FilterModel) Focus() FilterModel           { m.active = true; m.input.Focus(); return m }
func (m FilterModel) Close() FilterModel           { m.active = false; m.input.Blur(); return m }
func (m FilterModel) Reset() FilterModel           { m.active = false; m.input.Reset(); m.input.Blur(); return m }
func (m FilterModel) Query() string                { return m.input.Value() }
func (m FilterModel) Value() string                { return m.input.Value() }
func (m FilterModel) IsActive() bool               { return m.active }
func (m FilterModel) FilterActive() bool           { return m.active }
func (m FilterModel) Update(msg tea.Msg) (FilterModel, tea.Cmd) {
	if !m.active {
		return m, nil
	}
	if k, ok := msg.(tea.KeyPressMsg); ok {
		switch k.String() {
		case "esc":
			return m.Close(), nil
		case "enter":
			return m.Close(), nil
		}
	}
	m.input, _ = m.input.Update(msg)
	return m, nil
}
func (m FilterModel) View() string {
	if !m.active {
		return ""
	}
	return m.styles.PaneActive.Width(m.width).Render(m.input.View())
}
func FilterMatches(query, candidate string) bool {
	query = strings.TrimSpace(strings.ToLower(query))
	if query == "" {
		return true
	}
	candidate = strings.ToLower(candidate)
	for _, token := range strings.Fields(query) {
		if !strings.Contains(candidate, token) {
			return false
		}
	}
	return true
}
func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
