package components

import (
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/styx-tui/styx/internal/i18n"
	"github.com/styx-tui/styx/internal/tui/styles"
)

type KeyAction struct {
	Key  string
	Desc string
}

type ToastExpiredMsg struct{}

type FooterModel struct {
	styles   styles.Styles
	width    int
	keyhint  string
	toast    string
	toastErr bool
	banner   string
}

func NewFooterModel(styles styles.Styles) FooterModel {
	return FooterModel{styles: styles}
}

func (m FooterModel) SetSize(width int) FooterModel {
	m.width = width
	return m
}

func (m FooterModel) SetKeyHint(hint string) FooterModel {
	m.keyhint = hint
	return m
}

func (m FooterModel) SetBanner(banner string) FooterModel {
	m.banner = banner
	return m
}

func (m FooterModel) ShowToast(text string, isErr bool) (FooterModel, tea.Cmd) {
	m.toast, m.toastErr = text, isErr
	return m, tea.Tick(3*time.Second, func(time.Time) tea.Msg { return ToastExpiredMsg{} })
}

func (m FooterModel) renderKeyBadges(actions []KeyAction) string {
	keyStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#1a1b26")).
		Background(lipgloss.Color("#7aa2f7")).
		Padding(0, 1)

	descStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#c0caf5"))

	sepStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#3b4261"))

	var segments []string
	for _, a := range actions {
		badge := keyStyle.Render(a.Key) + " " + descStyle.Render(a.Desc)
		segments = append(segments, badge)
	}

	return strings.Join(segments, sepStyle.Render("  │  "))
}

func (m FooterModel) View(activeTab int, focusArea int, toastMsg string, toastIsErr bool) string {
	t := i18n.T()
	var line1 string

	if m.keyhint != "" {
		line1 = m.styles.FooterKey.Render(m.keyhint)
	} else {
		isZh := t.Footer.Nav != "j/k Nav"
		var actions []KeyAction

		switch activeTab {
		case 0: // Proxies
			if focusArea == 0 { // Groups pane
				if isZh {
					actions = []KeyAction{
						{"Enter/l/→", "浏览节点"},
						{"j/k", "切换分组"},
						{"1-4", "标签页"},
						{"m", "模式"},
						{"/", "过滤"},
						{"?", "帮助"},
						{"q", "退出"},
					}
				} else {
					actions = []KeyAction{
						{"Enter/l/→", "Browse Nodes"},
						{"j/k", "Groups"},
						{"1-4", "Tabs"},
						{"m", "Mode"},
						{"/", "Filter"},
						{"?", "Help"},
						{"q", "Quit"},
					}
				}
			} else { // Nodes pane
				if isZh {
					actions = []KeyAction{
						{"Enter", "切换代理"},
						{"Space", "固定/取消"},
						{"Esc/h/←", "返回分组"},
						{"j/k", "选择节点"},
						{"t", "测速"},
						{"T", "测全部"},
						{"/", "过滤"},
					}
				} else {
					actions = []KeyAction{
						{"Enter", "Switch Proxy"},
						{"Space", "Pin"},
						{"Esc/h/←", "Back to Groups"},
						{"j/k", "Navigate"},
						{"t", "Test"},
						{"T", "Test All"},
						{"/", "Filter"},
					}
				}
			}
		case 1: // Health
			if isZh {
				actions = []KeyAction{
					{"j/k", "选择目标"},
					{"h/l", "选择节点"},
					{"Enter", "应用最优"},
					{"t", "单行测速"},
					{"r", "全部重测"},
					{"1-4", "标签页"},
					{"?", "帮助"},
				}
			} else {
				actions = []KeyAction{
					{"j/k", "Target"},
					{"h/l", "Node"},
					{"Enter", "Apply Best"},
					{"t", "Test Row"},
					{"r", "Retest All"},
					{"1-4", "Tabs"},
					{"?", "Help"},
				}
			}
		case 2: // Conns
			if isZh {
				actions = []KeyAction{
					{"j/k", "移动"},
					{"x", "关闭连接"},
					{"X", "全部关闭"},
					{"o", "排序"},
					{"/", "过滤"},
					{"1-4", "标签页"},
				}
			} else {
				actions = []KeyAction{
					{"j/k", "Nav"},
					{"x", "Close"},
					{"X", "Close All"},
					{"o", "Sort"},
					{"/", "Filter"},
					{"1-4", "Tabs"},
				}
			}
		case 3: // Logs
			if isZh {
				actions = []KeyAction{
					{"j/k", "滚动"},
					{"P", "暂停/继续"},
					{"l", "日志级别"},
					{"/", "过滤"},
					{"1-4", "标签页"},
					{"q", "退出"},
				}
			} else {
				actions = []KeyAction{
					{"j/k", "Scroll"},
					{"P", "Pause"},
					{"l", "Level"},
					{"/", "Filter"},
					{"1-4", "Tabs"},
					{"q", "Quit"},
				}
			}
		}

		line1 = m.renderKeyBadges(actions)
	}

	msg, err := toastMsg, toastIsErr
	if msg == "" {
		msg, err = m.toast, m.toastErr
	}
	if msg == "" {
		msg, err = m.banner, m.banner != ""
	}

	innerWidth := maxInt(m.width-2, 0)
	line1 = padStyled(line1, innerWidth)
	line2 := m.styles.FooterDesc.Render(msg)
	if err && msg != "" {
		line2 = m.styles.Danger.Render(msg)
	}
	line2 = padStyled(line2, innerWidth)
	return m.styles.Footer.Width(m.width).Render(line1 + "\n" + line2)
}
