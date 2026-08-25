package components

import (
	"charm.land/lipgloss/v2"
	"github.com/styx-tui/styx/internal/i18n"
	"github.com/styx-tui/styx/internal/tui/styles"
)

type ModalType int

const (
	ModalNone ModalType = iota
	ModalHelp
	ModalConfirm
	ModalSelectLanguage
	ModalHealthDetail
)

type ModalModel struct {
	styles styles.Styles
	width  int
	height int
	open   bool
	mType  ModalType
	title  string
	body   string
}

func NewModalModel(st styles.Styles) ModalModel {
	return ModalModel{
		styles: st,
		mType:  ModalNone,
	}
}

func (m ModalModel) SetSize(w, h int) ModalModel {
	m.width = w
	m.height = h
	return m
}

func (m ModalModel) OpenHelp() ModalModel {
	m.open = true
	m.mType = ModalHelp
	m.title = " " + i18n.T().Common.HelpTitle + " "

	k := func(key, desc string) string {
		keyStyle := lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#1a1b26")).
			Background(lipgloss.Color("#7aa2f7")).
			Padding(0, 1)
		descStyle := lipgloss.NewStyle().
			Foreground(lipgloss.Color("#c0caf5"))
		return keyStyle.Render(key) + "  " + descStyle.Render(desc)
	}
	sec := func(name string) string {
		return lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#bb9af7")).
			Render("▸ " + name)
	}

	m.body = sec("Global Shortcuts") + "\n" +
		"  " + k("?", "Toggle help modal") + "\n" +
		"  " + k("q", "Quit Styx dashboard") + "\n" +
		"  " + k("L", "Toggle language (EN / 中文)") + "\n" +
		"  " + k("1-4", "Switch tabs (Proxies, Health, Conns, Logs)") + "\n" +
		"  " + k("Tab", "Cycle focus between left/right panes") + "\n\n" +
		sec("Proxies Tab") + "\n" +
		"  " + k("j/k", "Navigate groups / nodes") + "\n" +
		"  " + k("Enter", "Select active node (or browse group)") + "\n" +
		"  " + k("Space", "Pin node for URLTest/Fallback group") + "\n" +
		"  " + k("Esc/h", "Return focus to groups pane") + "\n" +
		"  " + k("t / T", "Test node delay / Test all in group") + "\n" +
		"  " + k("/", "Fuzzy search nodes") + "\n" +
		"  " + k("m", "Cycle mode (Rule ➔ Global ➔ Direct)") + "\n\n" +
		sec("Health Tab") + "\n" +
		"  " + k("h/j/k/l", "Navigate health check matrix") + "\n" +
		"  " + k("t", "Test selected service target") + "\n" +
		"  " + k("T / r", "Run full health check matrix") + "\n" +
		"  " + k("Enter", "Switch to best node for target") + "\n\n" +
		sec("Connections & Logs") + "\n" +
		"  " + k("x / X", "Close selected / Close all connections") + "\n" +
		"  " + k("P / l", "Pause logs / Cycle log level filter")
	return m
}

func (m ModalModel) Close() ModalModel {
	m.open = false
	m.mType = ModalNone
	return m
}

func (m ModalModel) IsOpen() bool {
	return m.open
}

func (m ModalModel) View(background string) string {
	if !m.open {
		return background
	}

	boxWidth := 62
	if m.width < 66 {
		boxWidth = m.width - 4
	}

	content := m.styles.ModalTitle.Render(m.title) + "\n\n" +
		m.styles.ModalContent.Render(m.body) + "\n\n" +
		m.styles.ModalHelp.Render(i18n.T().Common.Close)

	modalBox := m.styles.ModalBox.Width(boxWidth).Render(content)

	return lipgloss.Place(
		m.width,
		m.height,
		lipgloss.Center,
		lipgloss.Center,
		modalBox,
	)
}
