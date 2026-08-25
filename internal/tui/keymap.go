package tui

import "charm.land/bubbles/v2/key"

type KeyMap struct {
	Up       key.Binding
	Down     key.Binding
	Left     key.Binding
	Right    key.Binding
	Top      key.Binding
	Bottom   key.Binding
	Enter    key.Binding
	Tab      key.Binding
	BackTab  key.Binding
	Space    key.Binding
	Filter   key.Binding
	Test     key.Binding
	Group    key.Binding
	Mode     key.Binding
	Subshell key.Binding
	Language key.Binding
	Help     key.Binding
	Quit     key.Binding
	Esc      key.Binding
}

func DefaultKeyMap() KeyMap {
	return KeyMap{
		Up:       key.NewBinding(key.WithKeys("k", "up"), key.WithHelp("k/↑", "up")),
		Down:     key.NewBinding(key.WithKeys("j", "down"), key.WithHelp("j/↓", "down")),
		Left:     key.NewBinding(key.WithKeys("h", "left"), key.WithHelp("h/←", "left")),
		Right:    key.NewBinding(key.WithKeys("l", "right"), key.WithHelp("l/→", "right")),
		Top:      key.NewBinding(key.WithKeys("g"), key.WithHelp("g", "top")),
		Bottom:   key.NewBinding(key.WithKeys("G"), key.WithHelp("G", "bottom")),
		Enter:    key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "select")),
		Tab:      key.NewBinding(key.WithKeys("tab"), key.WithHelp("tab", "switch pane")),
		BackTab:  key.NewBinding(key.WithKeys("shift+tab"), key.WithHelp("shift+tab", "prev pane")),
		Space:    key.NewBinding(key.WithKeys("space"), key.WithHelp("space", "select")),
		Filter:   key.NewBinding(key.WithKeys("/"), key.WithHelp("/", "filter")),
		Test:     key.NewBinding(key.WithKeys("t"), key.WithHelp("t", "test delay")),
		Group:    key.NewBinding(key.WithKeys("T"), key.WithHelp("T", "test group")),
		Mode:     key.NewBinding(key.WithKeys("m"), key.WithHelp("m", "cycle mode")),
		Subshell: key.NewBinding(key.WithKeys("S"), key.WithHelp("S", "spawn subshell")),
		Language: key.NewBinding(key.WithKeys("L"), key.WithHelp("L", "toggle language")),
		Help:     key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "help")),
		Quit:     key.NewBinding(key.WithKeys("q", "ctrl+c"), key.WithHelp("q", "quit")),
		Esc:      key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "back / dismiss")),
	}
}
