package tui

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/styx-tui/styx/internal/api"
	"github.com/styx-tui/styx/internal/config"
	"github.com/styx-tui/styx/internal/health"
	"github.com/styx-tui/styx/internal/i18n"
	"github.com/styx-tui/styx/internal/shell"
	"github.com/styx-tui/styx/internal/tui/components"
	"github.com/styx-tui/styx/internal/tui/layout"
	"github.com/styx-tui/styx/internal/tui/styles"
)

type FocusArea int

const (
	FocusGroups FocusArea = iota
	FocusNodes
	FocusConnections
	FocusLogs
	FocusHealth
)

type AppModel struct {
	cfg         *config.Config
	configPath  string
	client      api.API
	streamHub   *api.StreamHub
	styles      styles.Styles
	dim         layout.Dimensions
	activeTab   int
	focus       FocusArea
	width       int
	height      int
	ready       bool
	switchSeq   uint64
	filterMode  bool
	filter      components.FilterModel
	header      components.HeaderModel
	groups      components.GroupsModel
	nodes       components.NodesModel
	preview     components.PreviewModel
	health      components.HealthModel
	connections components.ConnectionsModel
	logs        components.LogsModel
	footer      components.FooterModel
	modal       components.ModalModel

	coreOnline    bool
	coreVersion   string
	currentGroup  string
	groupData     []api.Proxy
	proxies       map[string]api.Proxy
	toastMsg      string
	toastIsErr    bool
	toastExpiry   time.Time
	streamStarted bool
}

func NewAppModel(cfg *config.Config, client api.API, hub *api.StreamHub) *AppModel {
	if cfg == nil {
		defaults := config.Default()
		cfg = &defaults
	}
	st := styles.DefaultStyles()
	targets := make([]health.Target, len(cfg.Health.Targets))
	for i, target := range cfg.Health.Targets {
		targets[i] = health.Target{Name: target.Name, URL: target.URL, Expected: target.Expected, Group: target.Group}
	}
	inherited := shell.DetectInheritedEnv()
	envAddr := firstNonEmpty(inherited.HTTPProxy, inherited.HTTPSProxy, inherited.AllProxy)
	header := components.NewHeaderModel(st).SetCore(false, cfg.Core.API, "").SetEnv(envAddr)
	return &AppModel{
		cfg: cfg, client: client, streamHub: hub, styles: st, dim: layout.Compute(80, 24), focus: FocusGroups,
		filter: components.NewFilterModel(st), header: header, groups: components.NewGroupsModel(st), nodes: components.NewNodesModel(st),
		preview: components.NewPreviewModel(st), health: components.NewHealthModel(st).SetTargets(targets), connections: components.NewConnectionsModel(st),
		logs: components.NewLogsModel(st), footer: components.NewFooterModel(st), modal: components.NewModalModel(st), proxies: make(map[string]api.Proxy),
	}
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

func (m *AppModel) SetConfigPath(path string)     { m.configPath = path }
func (m *AppModel) SetStreamHub(h *api.StreamHub) { m.streamHub, m.streamStarted = h, false }

func (m *AppModel) Init() tea.Cmd {
	if m.client == nil {
		return m.tickCmd()
	}
	return tea.Batch(
		m.checkCoreCmd(),
		m.fetchGroupsCmd(),
		m.fetchProxiesCmd(),
		m.fetchConfigCmd(),
		m.refreshCmd(),
		m.tickCmd(),
	)
}

func (m *AppModel) setDimensions(dim layout.Dimensions) {
	m.dim = dim
	m.header = m.header.SetSize(m.width).SetCompact(dim.CompactHeader)
	m.groups = m.groups.SetSize(dim.GroupsW, dim.BodyH)
	nodeH := dim.BodyH
	if dim.ShowPreview {
		nodeH = maxInt(dim.BodyH-dim.PreviewH, 4)
	}
	m.nodes = m.nodes.SetSize(dim.NodesW, nodeH).SetColumns(dim.HideType, dim.HideStatus)
	m.preview = m.preview.SetSize(dim.NodesW, dim.PreviewH).SetVisible(dim.ShowPreview)
	m.health = m.health.SetSize(m.width, dim.BodyH)
	m.connections = m.connections.SetSize(m.width, dim.BodyH)
	m.logs = m.logs.SetSize(m.width, dim.BodyH)
	m.footer = m.footer.SetSize(m.width)
	m.modal = m.modal.SetSize(m.width, m.height)
}

func (m *AppModel) nextFocus() {
	if m.activeTab != 0 {
		return
	}
	if m.dim.Stacked {
		if m.focus == FocusGroups {
			m.focus = FocusNodes
		} else {
			m.focus = FocusGroups
		}
	} else if m.focus == FocusGroups {
		m.focus = FocusNodes
	} else {
		m.focus = FocusGroups
	}
	m.groups = m.groups.SetFocused(m.focus == FocusGroups)
}
func (m *AppModel) prevFocus() { m.nextFocus() }
func (m *AppModel) setToast(text string, isErr bool) {
	m.toastMsg, m.toastIsErr, m.toastExpiry = text, isErr, time.Now().Add(3*time.Second)
}

func (m *AppModel) setAPIError(err error) {
	if err == nil {
		return
	}
	if errors.Is(err, api.ErrUnauthorized) {
		m.coreOnline = false
		m.footer = m.footer.SetBanner(i18n.T().Banner.AuthRequired)
		m.setToast(i18n.T().Toasts.Unauthorized, true)
		return
	}
	m.setToast(err.Error(), true)
}

func (m *AppModel) checkCoreCmd() tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		version, err := m.client.GetVersion(ctx)
		if err != nil {
			if errors.Is(err, api.ErrUnauthorized) {
				return CoreAuthFailedMsg{Err: err}
			}
			return CoreOfflineMsg{Err: err}
		}
		return CoreReadyMsg{Version: *version}
	}
}
func (m *AppModel) fetchGroupsCmd() tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		groups, err := m.client.GetGroups(ctx)
		return GroupsLoadedMsg{Groups: groups, Err: err}
	}
}
func (m *AppModel) fetchProxiesCmd() tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		proxies, err := m.client.GetProxies(ctx)
		return ProxiesFetchedMsg{Proxies: proxies, Err: err}
	}
}
func (m *AppModel) fetchConfigCmd() tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		cfg, err := m.client.GetConfigs(ctx)
		if err != nil {
			return ConfigFetchedMsg{Err: err}
		}
		return ConfigFetchedMsg{Config: *cfg}
	}
}
func (m *AppModel) fetchVersionCmd() tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		version, err := m.client.GetVersion(ctx)
		if err != nil {
			return VersionFetchedMsg{Err: err}
		}
		return VersionFetchedMsg{Version: *version}
	}
}
func (m *AppModel) tickCmd() tea.Cmd {
	return tea.Tick(time.Second, func(now time.Time) tea.Msg { return TickMsg(now) })
}
func (m *AppModel) refreshCmd() tea.Cmd {
	return tea.Tick(30*time.Second, func(time.Time) tea.Msg { return ProxyRefreshMsg{} })
}

func (m *AppModel) testNodeCmd(name string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
		defer cancel()
		delay, err := m.client.TestProxyDelay(ctx, name, m.cfg.Delay.URL, m.cfg.Delay.Expected, m.cfg.Delay.Timeout)
		return ProxyTestedMsg{ProxyName: name, Delay: delay, Err: err}
	}
}
func (m *AppModel) switchProxyCmd(group, node string, pin bool, seq uint64) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		err := m.client.SwitchProxy(ctx, group, node)
		return ProxySwitchMsg{Group: group, Node: node, Pin: pin, Seq: seq, Err: err}
	}
}
func (m *AppModel) unpinProxyCmd(group string, seq uint64) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		err := m.client.ClearFixed(ctx, group)
		return ProxyUnpinMsg{Group: group, Seq: seq, Err: err}
	}
}
func (m *AppModel) patchModeCmd(mode string, seq uint64) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		err := m.client.PatchConfigs(ctx, map[string]any{"mode": mode})
		return ModeChangedMsg{Mode: mode, Seq: seq, Err: err}
	}
}
func (m *AppModel) groupDelayCmd(group api.Proxy) tea.Cmd {
	return func() tea.Msg {
		results := make([]health.Result, 0, len(group.All))
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		health.Check(ctx, []health.Target{{Name: group.Name, URL: m.cfg.Delay.URL, Expected: m.cfg.Delay.Expected, Group: group.Name}}, group.All, m.client, m.cfg.Delay.Timeout, 8, func(result health.Result) { results = append(results, result) })
		return GroupDelayResultsMsg{Group: group.Name, Results: results}
	}
}
func (m *AppModel) healthCheckTargetsCmd(targets []health.Target) tea.Cmd {
	nodes := m.health.Nodes()
	if len(nodes) == 0 {
		nodes = m.nodes.Names()
	}
	if len(nodes) == 0 || len(targets) == 0 {
		return nil
	}
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		var results []health.Result
		concurrency := m.cfg.Health.Concurrency
		if concurrency <= 0 {
			concurrency = 8
		}
		health.Check(ctx, targets, nodes, m.client, m.cfg.Delay.Timeout, concurrency, func(res health.Result) {
			results = append(results, res)
		})
		return HealthBatchResultsMsg{Results: results}
	}
}
func (m *AppModel) resolveProxyCmd() tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		addr, err := shell.ResolveProxyAddr(ctx, m.client, m.cfg)
		return ProxyEnvResolvedMsg{Addr: addr, Err: err}
	}
}
func (m *AppModel) persistLanguageCmd(lang string) tea.Cmd {
	if m.configPath == "" {
		return nil
	}
	return func() tea.Msg {
		copyCfg := *m.cfg
		copyCfg.Language = lang
		if err := copyCfg.Save(m.configPath); err != nil {
			return ToastMsg{Text: err.Error(), IsError: true}
		}
		return nil
	}
}

func (m *AppModel) syncProxyViews() {
	if len(m.groupData) == 0 {
		return
	}
	m.nodes = m.nodes.SetIndex(m.groupData, m.proxies)
	if m.currentGroup == "" || !m.groups.HasGroup(m.currentGroup) {
		m.currentGroup = m.groups.SelectedGroup()
	}
	if m.currentGroup != "" {
		m.groups = m.groups.SelectGroup(m.currentGroup)
		m.nodes = m.nodes.SetCurrentGroup(m.currentGroup)
	}
	m.nodes = m.nodes.SetColumns(m.dim.HideType, m.dim.HideStatus)
	m.preview = m.preview.SetProxy(m.nodes.SelectedProxy())
	m.health = m.health.SetNodes(m.nodes.Names())
}
func (m *AppModel) applyMode(mode string) {
	m.groups = m.groups.SetMode(mode)
	if !m.groups.HasGroup(m.currentGroup) {
		m.currentGroup = m.groups.SelectedGroup()
	}
	m.groups = m.groups.SelectGroup(m.currentGroup)
	m.header = m.header.SetMode(mode)
	m.syncProxyViews()
}
func (m *AppModel) resetFilter() {
	m.filterMode = false
	m.filter = m.filter.Reset()
	m.nodes = m.nodes.SetFilter("")
}

func (m *AppModel) handleKey(msg tea.KeyPressMsg) (tea.Cmd, bool) {
	key := msg.String()
	if m.modal.IsOpen() {
		if key == "esc" || key == "q" || key == "?" {
			m.modal = m.modal.Close()
		}
		return nil, true
	}
	if m.filterMode {
		var cmd tea.Cmd
		m.filter, cmd = m.filter.Update(msg)
		m.nodes = m.nodes.SetFilter(m.filter.Query())
		switch key {
		case "esc":
			m.resetFilter()
		case "enter":
			m.filterMode = false
			if top, ok := m.nodes.TopMatch(); ok {
				m.nodes = m.nodes.SelectName(top)
				m.preview = m.preview.SetProxy(m.nodes.SelectedProxy())
			}
		}
		return cmd, true
	}
	switch key {
	case "q", "ctrl+c":
		return tea.Quit, true
	case "?":
		m.modal = m.modal.OpenHelp()
		return nil, true
	case "L":
		lang := i18n.Toggle()
		m.cfg.Language = lang
		m.setToast("Language: "+lang, false)
		return m.persistLanguageCmd(lang), true
	case "1", "2", "3", "4":
		m.activeTab = int(key[0] - '1')
		m.resetFilter()
		return nil, true
	case "tab":
		m.nextFocus()
		return nil, true
	case "shift+tab":
		m.prevFocus()
		return nil, true
	case "esc":
		if m.focus == FocusNodes {
			m.focus = FocusGroups
			m.groups = m.groups.SetFocused(true)
		}
		return nil, true
	case "/":
		m.filterMode = true
		var cmd tea.Cmd
		m.filter, cmd = m.filter.Open()
		return cmd, true
	case "S":
		return m.resolveProxyCmd(), true
	case "m":
		m.switchSeq++
		return m.patchModeCmd(nextMode(m.header.Mode()), m.switchSeq), true
	}
	if m.activeTab == 0 {
		switch key {
		case "j", "down":
			m.moveCursor(1)
		case "k", "up":
			m.moveCursor(-1)
		case "l", "right":
			if m.focus == FocusGroups {
				m.focus = FocusNodes
				m.groups = m.groups.SetFocused(false)
			}
		case "h", "left":
			if m.focus == FocusNodes {
				m.focus = FocusGroups
				m.groups = m.groups.SetFocused(true)
			}
		case "g":
			if m.focus == FocusGroups {
				m.groups = m.groups.Top()
				m.selectGroup(m.groups.SelectedGroup())
			} else {
				m.nodes = m.nodes.Top()
				m.preview = m.preview.SetProxy(m.nodes.SelectedProxy())
			}
		case "G":
			if m.focus == FocusGroups {
				m.groups = m.groups.Bottom()
				m.selectGroup(m.groups.SelectedGroup())
			} else {
				m.nodes = m.nodes.Bottom()
				m.preview = m.preview.SetProxy(m.nodes.SelectedProxy())
			}
		case "enter":
			if m.focus == FocusGroups {
				m.focus = FocusNodes
				m.groups = m.groups.SetFocused(false)
				return nil, true
			}
			return m.switchSelectedCmd(), true
		case "space":
			if m.focus == FocusGroups {
				m.focus = FocusNodes
				m.groups = m.groups.SetFocused(false)
				return nil, true
			}
			return m.switchSelectedCmd(), true
		case "t":
			if m.focus == FocusNodes {
				if name := m.nodes.SelectedNodeName(); name != "" {
					return m.testNodeCmd(name), true
				}
			} else if group, ok := m.groups.Selected(); ok {
				m.setToast("Testing "+group.Name, false)
				return m.groupDelayCmd(group), true
			}
		case "T":
			if group, ok := m.groups.Selected(); ok {
				m.setToast("Testing "+group.Name, false)
				return m.groupDelayCmd(group), true
			}
		}
	}
	if m.activeTab == 1 {
		switch key {
		case "j", "down":
			m.health = m.health.MoveDown()
		case "k", "up":
			m.health = m.health.MoveUp()
		case "h", "left":
			m.health = m.health.MoveLeft()
		case "l", "right":
			m.health = m.health.MoveRight()
		case "t":
			if target := m.health.SelectedTarget(); target != nil {
				m.setToast("Testing target: "+target.Name, false)
				return m.healthCheckTargetsCmd([]health.Target{*target}), true
			}
		case "r", "R", "T":
			m.setToast("Running full health check matrix...", false)
			return m.healthCheckTargetsCmd(m.health.Targets()), true
		case "enter":
			bestNode, bestDelay := m.health.BestNodeForSelectedTarget()
			if bestNode != "" {
				groupName := m.currentGroup
				if groupName == "" {
					groupName = m.groups.SelectedGroup()
				}
				if groupName != "" {
					m.setToast(fmt.Sprintf("Applying best node %s (%dms) to %s", bestNode, bestDelay, groupName), false)
					m.groups = m.groups.UpdateNow(groupName, bestNode)
					m.switchSeq++
					return m.switchProxyCmd(groupName, bestNode, false, m.switchSeq), true
				}
			} else if target := m.health.SelectedTarget(); target != nil {
				m.setToast("No test results yet for "+target.Name+". Press 't' to test.", false)
				return m.healthCheckTargetsCmd([]health.Target{*target}), true
			}
		}
	}
	if m.activeTab == 2 {
		switch key {
		case "j", "down":
			m.connections = m.connections.MoveDown()
		case "k", "up":
			m.connections = m.connections.MoveUp()
		case "o":
			m.connections = m.connections.CycleSort()
		}
	}
	if m.activeTab == 3 {
		switch key {
		case "j", "down":
			m.logs = m.logs.MoveDown()
		case "k", "up":
			m.logs = m.logs.MoveUp()
		case "P":
			m.logs = m.logs.TogglePause()
		case "l":
			var level string
			m.logs, level = m.logs.CycleLevel()
			m.setToast("Log level: "+level, false)
		}
	}
	return nil, false
}

func (m *AppModel) selectGroup(name string) {
	if name == "" {
		return
	}
	m.currentGroup = name
	m.groups = m.groups.SelectGroup(name)
	m.nodes = m.nodes.SetCurrentGroup(name)
	m.preview = m.preview.SetProxy(m.nodes.SelectedProxy())
}
func (m *AppModel) moveCursor(delta int) {
	if m.focus == FocusGroups {
		if delta < 0 {
			m.groups = m.groups.MoveUp()
		} else {
			m.groups = m.groups.MoveDown()
		}
		m.selectGroup(m.groups.SelectedGroup())
		return
	}
	if delta < 0 {
		m.nodes = m.nodes.MoveUp()
	} else {
		m.nodes = m.nodes.MoveDown()
	}
	m.preview = m.preview.SetProxy(m.nodes.SelectedProxy())
}
func (m *AppModel) switchSelectedCmd() tea.Cmd {
	group, ok := m.groups.Selected()
	if !ok {
		return nil
	}
	node, _, ok := m.nodes.Selected()
	if !ok {
		return nil
	}
	m.switchSeq++
	if (group.Type == "URLTest" || group.Type == "Fallback") && group.Fixed == node {
		m.setToast(fmt.Sprintf("Unpinning %s...", group.Name), false)
		m.groups = m.groups.UpdateFixed(group.Name, "")
		return m.unpinProxyCmd(group.Name, m.switchSeq)
	}
	m.setToast(fmt.Sprintf("Switching %s -> %s...", group.Name, node), false)
	m.groups = m.groups.UpdateNow(group.Name, node)
	if group.Type == "URLTest" || group.Type == "Fallback" {
		m.groups = m.groups.UpdateFixed(group.Name, node)
	}
	m.nodes = m.nodes.SetCurrentGroup(group.Name)
	return m.switchProxyCmd(group.Name, node, group.Type == "URLTest" || group.Type == "Fallback", m.switchSeq)
}
func nextMode(mode string) string {
	switch mode {
	case "rule":
		return "global"
	case "global":
		return "direct"
	default:
		return "rule"
	}
}

func (m *AppModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd
	switch x := msg.(type) {
	case tea.WindowSizeMsg:
		m.ready = true
		m.width = x.Width
		m.height = x.Height
		dim := layout.Compute(x.Width, x.Height)
		m.setDimensions(dim)
		m.filter = m.filter.SetSize(m.dim.NodesW)
	case ProxyRefreshMsg:
		cmds = append(cmds, m.fetchGroupsCmd(), m.fetchProxiesCmd(), m.refreshCmd())
	case TickMsg:
		if time.Now().After(m.toastExpiry) {
			m.toastMsg = ""
		}
		cmds = append(cmds, m.tickCmd())
	case CoreReadyMsg:
		m.coreOnline, m.coreVersion = true, x.Version.Version
		m.header = m.header.SetCoreStatus(true, m.coreVersion)
		if m.streamHub != nil && !m.streamStarted {
			m.streamStarted = true
			_ = m.streamHub.Start()
		}
		cmds = append(cmds, m.refreshCmd())
	case CoreOfflineMsg:
		m.coreOnline = false
		m.header = m.header.SetCoreStatus(false, m.coreVersion)
	case CoreAuthFailedMsg:
		m.coreOnline = false
		m.header = m.header.SetCoreStatus(false, m.coreVersion)
		m.footer = m.footer.SetBanner(i18n.T().Banner.AuthRequired)
		m.setToast(i18n.T().Toasts.Unauthorized, true)
	case GroupsLoadedMsg:
		if x.Err != nil {
			m.setAPIError(x.Err)
			break
		}
		m.groupData = append([]api.Proxy(nil), x.Groups...)
		m.groups = m.groups.SetGroups(m.groupData)
		if m.currentGroup == "" || !m.groups.HasGroup(m.currentGroup) {
			m.currentGroup = m.groups.SelectedGroup()
		}
		m.syncProxyViews()
	case ProxiesFetchedMsg:
		if x.Err != nil {
			m.setAPIError(x.Err)
			break
		}
		m.proxies = x.Proxies
		m.syncProxyViews()
	case ProxiesLoadedMsg:
		if x.Err != nil {
			m.setAPIError(x.Err)
			break
		}
		m.proxies = x.Nodes
		m.syncProxyViews()
	case ConfigFetchedMsg:
		if x.Err != nil {
			m.setAPIError(x.Err)
			break
		}
		m.header = m.header.SetConfig(x.Config)
		m.applyMode(x.Config.Mode)
	case ConfigLoadedMsg:
		cfg := api.Config(x)
		m.header = m.header.SetConfig(cfg)
		m.applyMode(cfg.Mode)
	case VersionFetchedMsg:
		if x.Err != nil {
			m.setAPIError(x.Err)
			break
		}
		m.coreVersion = x.Version.Version
		m.header = m.header.SetCoreStatus(m.coreOnline, m.coreVersion)
	case TrafficUpdateMsg:
		m.header = m.header.SetTraffic(api.TrafficSnapshot(x))
	case TrafficMsg:
		m.header = m.header.SetTraffic(api.TrafficSnapshot{Up: x.Up, Down: x.Down})
	case StreamStatusMsg:
		if x.Fatal && x.Err != nil {
			m.setAPIError(x.Err)
		} else if x.Err != nil && !x.Connected {
			m.setToast(x.Err.Error(), true)
		}
	case ConnectionsUpdateMsg:
		m.connections = m.connections.SetSnapshot(api.ConnectionsSnapshot(x))
	case ConnectionsSnapshotMsg:
		m.connections = m.connections.SetSnapshot(x.Snapshot)
	case LogBatchMsg:
		m.logs = m.logs.Append([]api.LogEntry(x))
	case ProxySwitchMsg:
		if x.Seq != m.switchSeq {
			break
		}
		if x.Err != nil {
			m.setAPIError(x.Err)
		} else {
			m.setToast(fmt.Sprintf("Switched %s -> %s", x.Group, x.Node), false)
			cmds = append(cmds, m.fetchGroupsCmd(), m.fetchProxiesCmd())
		}
	case ProxyUnpinMsg:
		if x.Seq != m.switchSeq {
			break
		}
		if x.Err != nil {
			m.setAPIError(x.Err)
		} else {
			m.setToast(fmt.Sprintf("Unpinned %s", x.Group), false)
			cmds = append(cmds, m.fetchGroupsCmd(), m.fetchProxiesCmd())
		}
	case ModeChangedMsg:
		if x.Seq != m.switchSeq {
			break
		}
		if x.Err != nil {
			m.setAPIError(x.Err)
		} else {
			m.applyMode(x.Mode)
			m.setToast("Mode: "+x.Mode, false)
		}
	case ProxyTestedMsg:
		if x.Err != nil {
			m.setAPIError(x.Err)
		} else {
			m.setToast(fmt.Sprintf("%s: %dms", x.ProxyName, x.Delay), false)
			cmds = append(cmds, m.fetchProxiesCmd())
		}
	case GroupDelayResultsMsg:
		if x.Err != nil {
			m.setAPIError(x.Err)
		} else {
			m.setToast(fmt.Sprintf("Tested %s (%d nodes)", x.Group, len(x.Results)), false)
			cmds = append(cmds, m.fetchProxiesCmd())
		}
	case HealthResultMsg:
		result := health.Result(x)
		m.health = m.health.SetResult(result.Node, result.Target, result)
	case HealthBatchResultsMsg:
		for _, r := range x.Results {
			m.health = m.health.SetResult(r.Node, r.Target, r)
		}
		m.setToast(fmt.Sprintf("Health check completed (%d tests)", len(x.Results)), false)
	case LanguageChangedMsg:
		i18n.SetLanguage(x.Lang)
	case ProxyEnvResolvedMsg:
		if x.Err != nil {
			m.setToast(x.Err.Error(), true)
		} else {
			cmds = append(cmds, shell.SpawnSubshell(x.Addr))
		}
	case SubshellExitedMsg:
		if x.Err != nil {
			m.setToast(x.Err.Error(), true)
		}
	case ToastMsg:
		m.setToast(x.Text, x.IsError)
	case ToastExpiredMsg:
		m.toastMsg = ""
	case tea.KeyPressMsg:
		cmd, handled := m.handleKey(x)
		if handled {
			if cmd != nil {
				cmds = append(cmds, cmd)
			}
		}
	}
	return m, tea.Batch(cmds...)
}

func (m *AppModel) View() tea.View {
	if !m.ready || m.width == 0 || m.height == 0 {
		v := tea.NewView("")
		v.AltScreen = true
		return v
	}
	if m.dim.Refuse {
		view := tea.NewView(i18n.T().Banner.TermTooSmall)
		view.AltScreen = true
		return view
	}
	body := m.renderBody()
	footer := m.footer.View(m.activeTab, int(m.focus), m.toastMsg, m.toastIsErr)
	content := strings.Join([]string{m.header.View(), components.RenderTabs(m.activeTab, m.width), body, footer}, "\n")
	content = fitFrame(content, m.width, m.height)
	if m.modal.IsOpen() {
		content = m.modal.View(content)
	}
	view := tea.NewView(content)
	view.AltScreen = true
	return view
}
func (m *AppModel) renderBody() string {
	switch m.activeTab {
	case 0:
		m.groups = m.groups.SetFocused(m.focus == FocusGroups)
		if m.dim.Stacked {
			if m.focus == FocusGroups {
				return m.groups.View()
			}
			return strings.Join([]string{m.styles.Dim.Render("Groups ▸ " + m.currentGroup + " ▸ Nodes"), m.nodes.View(true)}, "\n")
		}
		right := m.nodes.View(m.focus == FocusNodes)
		if m.dim.ShowPreview {
			right = strings.Join([]string{right, m.preview.View()}, "\n")
		}
		return joinColumns(m.groups.View(), right, m.dim.GroupsW, m.dim.NodesW)
	case 1:
		return m.health.View()
	case 2:
		return m.connections.View()
	case 3:
		return m.logs.View()
	default:
		return ""
	}
}

func joinColumns(left, right string, leftWidth, rightWidth int) string {
	leftLines := strings.Split(left, "\n")
	rightLines := strings.Split(right, "\n")
	height := len(leftLines)
	if len(rightLines) > height {
		height = len(rightLines)
	}
	out := make([]string, height)
	for i := range out {
		var l, r string
		if i < len(leftLines) {
			l = leftLines[i]
		}
		if i < len(rightLines) {
			r = rightLines[i]
		}
		out[i] = padCells(l, leftWidth) + strings.Repeat(" ", layout.PaneGap) + padCells(r, rightWidth)
	}
	return strings.Join(out, "\n")
}

func padCells(line string, width int) string {
	line = ansi.Truncate(line, width, "")
	if remaining := width - lipgloss.Width(line); remaining > 0 {
		line += strings.Repeat(" ", remaining)
	}
	return line
}

func fitFrame(content string, width, height int) string {
	if width <= 0 || height <= 0 {
		return ""
	}
	lines := strings.Split(content, "\n")
	if len(lines) > height {
		lines = lines[:height]
	}
	for len(lines) < height {
		lines = append(lines, "")
	}
	for i, line := range lines {
		lines[i] = padCells(line, width)
	}
	return strings.Join(lines, "\n")
}

var _ tea.Model = (*AppModel)(nil)
