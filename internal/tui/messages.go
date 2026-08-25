package tui

import (
	"time"

	"github.com/styx-tui/styx/internal/api"
	"github.com/styx-tui/styx/internal/health"
)

type CoreReadyMsg struct{ Version api.Version }
type CoreOfflineMsg struct{ Err error }
type CoreAuthFailedMsg struct{ Err error }

type GroupsLoadedMsg struct {
	Groups []api.Proxy
	Err    error
}
type ProxiesLoadedMsg struct {
	Nodes map[string]api.Proxy
	Err   error
}
type ConfigLoadedMsg api.Config
type ModeChangedMsg struct {
	Mode string
	Seq  uint64
	Err  error
}
type ProxySwitchMsg struct {
	Group, Node string
	Pin         bool
	Seq         uint64
	Err         error
}
type ProxyUnpinMsg struct {
	Group string
	Seq   uint64
	Err   error
}
type DelayTestedMsg struct {
	Name  string
	Delay uint16
	Err   error
}
type GroupDelayProgressMsg struct {
	Group       string
	Done, Total int
}
type GroupDelayResultsMsg struct {
	Group   string
	Results []health.Result
	Err     error
}

// These aliases ensure messages sent by api.StreamHub are handled by the TUI.
type TrafficUpdateMsg = api.TrafficUpdateMsg
type StreamStatusMsg = api.StreamStatusMsg
type ConnectionsUpdateMsg = api.ConnectionsUpdateMsg
type LogBatchMsg = api.LogBatchMsg

type HealthResultMsg health.Result
type HealthBatchResultsMsg struct {
	Results []health.Result
}
type HealthCompleteMsg struct{}
type ConnectionClosedMsg struct {
	ID  string
	Err error
}
type AllConnectionsClosedMsg struct {
	Count int
	Err   error
}
type LanguageChangedMsg struct{ Lang string }
type SubshellExitedMsg struct{ Err error }
type ProxyEnvResolvedMsg struct {
	Addr string
	Err  error
}
type ToastMsg struct {
	Text    string
	IsError bool
	TTL     time.Duration
}
type ToastExpiredMsg struct{}

type TickMsg time.Time
type ProxyRefreshMsg struct{}
type ProxiesFetchedMsg struct {
	Proxies map[string]api.Proxy
	Err     error
}
type ConfigFetchedMsg struct {
	Config api.Config
	Err    error
}
type VersionFetchedMsg struct {
	Version api.Version
	Err     error
}
type GroupTestedMsg struct {
	GroupName string
	Err       error
}
type ProxyTestedMsg struct {
	ProxyName string
	Delay     uint16
	Err       error
}
type ProxySelectedMsg struct {
	GroupName string
	ProxyName string
	Err       error
}
type ModeUpdatedMsg struct {
	Mode string
	Err  error
}
type TrafficMsg struct {
	Up   int64
	Down int64
}
type ConnectionsSnapshotMsg struct{ Snapshot api.ConnectionsSnapshot }
