package styles

import (
	"charm.land/lipgloss/v2"
)

type Styles struct {
	Header           lipgloss.Style
	HeaderTitle      lipgloss.Style
	HeaderStatus     lipgloss.Style
	HeaderTraffic    lipgloss.Style
	ActivePane       lipgloss.Style
	InactivePane     lipgloss.Style
	PaneActive       lipgloss.Style
	PaneInactive     lipgloss.Style
	SectionTitle     lipgloss.Style
	GroupItem        lipgloss.Style
	GroupSelected    lipgloss.Style
	GroupActive      lipgloss.Style
	NodeItem         lipgloss.Style
	NodeItemSelected lipgloss.Style
	NodeActiveMark   lipgloss.Style
	DelayFast        lipgloss.Style
	DelayMed         lipgloss.Style
	DelaySlow        lipgloss.Style
	DelayFail        lipgloss.Style
	Footer           lipgloss.Style
	FooterKey        lipgloss.Style
	FooterDesc       lipgloss.Style
	FooterFlash      lipgloss.Style
	FooterWarning    lipgloss.Style
	ModalBox         lipgloss.Style
	ModalTitle       lipgloss.Style
	ModalContent     lipgloss.Style
	ModalHelp        lipgloss.Style
	PreviewContent   lipgloss.Style

	Logo                 lipgloss.Style
	ActiveTab            lipgloss.Style
	InactiveTab          lipgloss.Style
	Border               lipgloss.Style
	RowSelected          lipgloss.Style
	RowSelectedUnfocused lipgloss.Style

	// Common utilities
	Primary   lipgloss.Style
	Secondary lipgloss.Style
	Success   lipgloss.Style
	Warning   lipgloss.Style
	Danger    lipgloss.Style
	Dim       lipgloss.Style
}

func DefaultStyles() Styles {
	activeBorder := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#7aa2f7"))

	inactiveBorder := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#3b4261"))

	return Styles{
		Header: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#7aa2f7")).
			Background(lipgloss.Color("#1f2335")).
			Padding(0, 1),

		HeaderTitle: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#7aa2f7")),

		HeaderStatus: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#9ece6a")),

		HeaderTraffic: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#e0af68")),

		ActivePane:   activeBorder,
		InactivePane: inactiveBorder,
		PaneActive:   activeBorder,
		PaneInactive: inactiveBorder,

		SectionTitle: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#bb9af7")).
			Padding(0, 1),

		GroupItem: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#c0caf5")),

		GroupSelected: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#1a1b26")).
			Background(lipgloss.Color("#7aa2f7")),

		GroupActive: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#9ece6a")),

		NodeItem: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#c0caf5")),

		NodeItemSelected: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#1a1b26")).
			Background(lipgloss.Color("#7aa2f7")),

		NodeActiveMark: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#9ece6a")).
			Bold(true),

		DelayFast: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#9ece6a")),

		DelayMed: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#e0af68")),

		DelaySlow: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#f7768e")),

		DelayFail: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#565f89")),

		Footer: lipgloss.NewStyle().
			Background(lipgloss.Color("#1f2335")).
			Foreground(lipgloss.Color("#c0caf5")).
			Padding(0, 1),

		FooterKey: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#1a1b26")).
			Background(lipgloss.Color("#7aa2f7")).
			Padding(0, 1),

		FooterDesc: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#9aa5ce")),
		FooterFlash: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#9ece6a")),

		FooterWarning: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#f7768e")),

		ModalBox: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#7aa2f7")).
			Padding(1, 2),

		ModalTitle: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#7aa2f7")),

		ModalContent: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#c0caf5")),

		ModalHelp: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#565f89")),

		PreviewContent: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#a9b1d6")),

		Logo: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#7aa2f7")),

		ActiveTab: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#7aa2f7")).
			Background(lipgloss.Color("#1f2335")),

		InactiveTab: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#565f89")),

		Border: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#3b4261")),

		RowSelected: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#1a1b26")).
			Background(lipgloss.Color("#7aa2f7")),

		RowSelectedUnfocused: lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#c0caf5")).
			Background(lipgloss.Color("#292e42")),

		Primary: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#7aa2f7")),

		Secondary: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#bb9af7")),

		Success: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#9ece6a")),

		Warning: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#e0af68")),

		Danger: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#f7768e")),

		Dim: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#565f89")),
	}
}
