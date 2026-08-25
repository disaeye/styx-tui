# Styx TUI - Detailed Design Document

> Version: 1.1 | Date: 2026-08-25 | Status: Reviewed
>
> v1.0 → v1.1: revised after a 4-track adversarial review (API contract / TUI architecture / interaction / engineering landing). All critical and major findings addressed; see §14 Revision History for the complete change log.

---

## 1. Project Overview

Styx is a modern, developer-first TUI dashboard for Mihomo (Clash.Meta) and terminal proxy environments. It provides proxy node management, shell proxy toggling, and developer-oriented health checking — capabilities that no existing Web UI (yacd, clash-verge) can offer in a terminal-native workflow.

### 1.1 Design Principles

| Principle | Meaning |
|---|---|
| Terminal-Native | Fullscreen alt-screen, keyboard-driven, zero mouse dependency |
| Information Dense | Maximum useful data per screen; no decorative waste |
| Developer-First | Health matrix targets developer services (GitHub, OpenAI, Docker Hub, registries) |
| Low Latency | Sub-frame UI response; all IO via async commands/goroutines; target < 20MB RSS |
| Bilingual | First-class Chinese/English with runtime hot-switch (`L` key) |
| Honest UI | The UI never claims an effect the process cannot have (e.g. mutating the parent shell's env) |

### 1.2 Target Users

- Developers using Mihomo/Clash.Meta on Linux/macOS workstations
- Terminal-centric workflows (tmux, SSH, devcontainers)
- Users who need quick proxy switching + shell env management without leaving the terminal

---

## 2. Architecture

### 2.1 High-Level Architecture

```
┌──────────────────────────────────────────────────────────────┐
│                        cmd/styx/                             │
│                     CLI Entry (Cobra)                        │
│   styx (TUI) │ on/off/run/status │ env │ shell-init │ version│
└─────────────────────────┬────────────────────────────────────┘
                          │
┌─────────────────────────▼────────────────────────────────────┐
│                    internal/tui/                              │
│               Bubble Tea Application Layer                    │
│                                                               │
│  ┌─────────┐ ┌──────────┐ ┌──────────┐ ┌──────────────────┐ │
│  │ Header  │ │ Proxies  │ │ Health   │ │ Connections/Logs │ │
│  │ Model   │ │ Model    │ │ Model    │ │ Models           │ │
│  └────┬────┘ └────┬─────┘ └────┬─────┘ └────┬─────────────┘ │
│       └───────────┴────────────┴─────────────┘               │
│                         │                                     │
│              App Model (Router + Layout)                      │
└─────────────────────────┬────────────────────────────────────┘
                          │
┌─────────────────────────▼────────────────────────────────────┐
│                   internal/api/                                │
│         Mihomo RESTful Client + Stream Hub                    │
│                                                               │
│  GET /group (ordered)   PUT/DELETE /proxies/:name             │
│  GET /proxies           GET /proxies/:name/delay?expected=    │
│  GET /configs           PATCH /configs                        │
│  GET /providers/proxies WS /traffic /connections /logs        │
└─────────────────────────┬────────────────────────────────────┘
                          │
┌─────────────────────────▼────────────────────────────────────┐
│                    internal/                                  │
│  ┌──────────┐  ┌────────────┐  ┌─────────┐  ┌────────────┐  │
│  │ config/  │  │  i18n/     │  │ shell/  │  │  health/   │  │
│  │ load/save│  │ en/zh      │  │ env/CLI │  │ matrix     │  │
│  └──────────┘  └────────────┘  └─────────┘  └────────────┘  │
└──────────────────────────────────────────────────────────────┘
```

### 2.2 Directory Structure

```
styx-tui/
├── cmd/
│   └── styx/
│       └── main.go                 # Cobra root + subcommands
├── internal/
│   ├── api/
│   │   ├── client.go               # HTTP client, context-aware, error taxonomy
│   │   ├── stream.go               # StreamHub: WS goroutines → p.Send
│   │   ├── types.go                # Proxy, Group, Connection, LogEntry, ...
│   │   └── client_test.go
│   ├── config/
│   │   ├── config.go               # Config struct + load/save (0600)
│   │   └── defaults.go             # Default values (incl. verified health targets)
│   ├── health/
│   │   ├── checker.go              # Concurrent matrix checker (streaming results)
│   │   └── checker_test.go
│   ├── i18n/
│   │   ├── i18n.go                 # Messages struct, Toggle(), DetectSystem()
│   │   ├── locale_en.go
│   │   └── locale_zh.go
│   ├── shell/
│   │   ├── env.go                  # Live address resolution, on/off/run emitters
│   │   ├── shellinit.go            # bash/zsh/fish function templates
│   │   └── env_test.go
│   └── tui/
│       ├── app.go                  # AppModel: Init/Update/View, key dispatch
│       ├── layout.go               # computeLayout() — single source of layout truth
│       ├── keymap.go               # Centralized key bindings (collision-free)
│       ├── styles.go               # All Lip Gloss styles, theme, colors
│       ├── components/
│       │   ├── header.go           # HeaderModel (+Height/Width)
│       │   ├── footer.go           # FooterModel (+Height/Width)
│       │   ├── groups.go           # GroupsModel (left pane)
│       │   ├── nodes.go            # NodesModel (right pane, filter, fixed badges)
│       │   ├── preview.go          # PreviewModel (+Height)
│       │   ├── health.go           # HealthModel (matrix)
│       │   ├── connections.go      # ConnectionsModel
│       │   ├── logs.go             # LogsModel (ring buffer + batched flush)
│       │   ├── filter.go           # FilterModel (owns textinput)
│       │   └── modal.go            # Help + Confirm modals
│       └── messages.go             # All custom tea.Msg types
├── go.mod
├── go.sum
├── Makefile
├── .goreleaser.yml
├── .github/workflows/ci.yml
├── LICENSE
├── README.md
└── docs/design.md                  # This document
```

### 2.3 Dependency Map (pinned, verified 2026-08-25)

The Charm v2 ecosystem uses the `charm.land` vanity module path (confirmed via go.mod directives). All packages below were verified published and current on proxy.golang.org today.

| Dependency | Import path | Version | Purpose |
|---|---|---|---|
| Bubble Tea | `charm.land/bubbletea/v2` | v2.0.9+ | TUI framework (Elm architecture, `tea.ExecProcess`) |
| Lip Gloss | `charm.land/lipgloss/v2` | v2.0.6+ | Terminal styling |
| Bubbles | `charm.land/bubbles/v2` | v2.2.1+ | Components: table, list, viewport, textinput, key, help, spinner |
| Cobra | `github.com/spf13/cobra` | v1.x | CLI framework |
| WebSocket | `github.com/gorilla/websocket` | v1.x | WS for /traffic, /connections, /logs |
| runewidth | `github.com/mattn/go-runewidth` | latest | CJK width (used via lipgloss too) |
| fuzzy | `github.com/sahilm/fuzzy` | latest | Fuzzy matching |
| YAML | `gopkg.in/yaml.v3` | v3 | Config parsing |
| teatest (test-only) | `github.com/charmbracelet/x/exp/teatest/v2` | v2.0.0-x | TUI model tests |

**Decision (closes old Open Question 1)**: Bubble Tea **v2**. The v2 ecosystem is complete — bubbles/v2 v2.2.1 ships every component this project needs (verified package list: table, list, viewport, textinput, key, help, cursor, spinner, paginator, progress). teatest/v2 is actively maintained (updated 2026-08-23). Starting a new project on v1 would mean a forced migration later.

No configuration framework (viper/koanf). Config is a simple YAML struct; `yaml.v3` + `os.ReadFile` is sufficient.

---

## 3. Mihomo API Integration

### 3.1 API Client Design

```go
// internal/api/client.go

// Sentinel errors — the error taxonomy every caller switches on.
var (
    ErrUnauthorized = errors.New("styx: unauthorized — check core.secret") // HTTP 401
    ErrNetwork      = errors.New("styx: core unreachable")                 // dial/timeout
)

type Client struct {
    baseURL string // e.g. "http://127.0.0.1:9090"
    secret  string // Bearer token
    http    *http.Client
}

// NewClient wires a Transport tuned for concurrent delay probing:
// default MaxIdleConnsPerHost (2) serializes parallel /proxies/:name/delay calls.
func NewClient(baseURL, secret string) *Client {
    return &Client{
        baseURL: strings.TrimRight(baseURL, "/"),
        secret:  secret,
        http: &http.Client{
            Timeout: 10 * time.Second,
            Transport: &http.Transport{
                MaxIdleConnsPerHost: 16,
                MaxConnsPerHost:     32,
            },
        },
    }
}

// Interface for testability
type API interface {
    // Groups — GET /group returns an ORDERED array matching config order.
    // Never derive group order from GET /proxies (a map with random iteration order).
    GetGroups(ctx context.Context) ([]Proxy, error)

    // Node details for lookups by name — GET /proxies
    GetProxies(ctx context.Context) (map[string]Proxy, error)

    // Switch / unpin
    //   Selector: PUT sets `now`. URLTest/Fallback: PUT sets the `fixed` pin.
    //   DELETE clears the fixed pin (not applicable to Selector).
    SwitchProxy(ctx context.Context, group, node string) error  // PUT  /proxies/:group {"name":node}
    ClearFixed(ctx context.Context, group string) error         // DELETE /proxies/:group

    // Delay tests
    //   expected: Mihomo `?expected=` syntax — "200", "401", "200-299", "200/204".
    //   Empty string omits the param (core default: 2xx).
    TestProxyDelay(ctx context.Context, name, url, expected string, timeoutMS int) (uint16, error)
    // GET /proxies/:name/delay?url=&expected=&timeout=

    // Config
    GetConfigs(ctx context.Context) (*Config, error)             // GET  /configs
    PatchConfigs(ctx context.Context, patch map[string]any) error // PATCH /configs
    ReloadConfigs(ctx context.Context) error                      // PUT  /configs?force=true  (body {"path":"","payload":""})

    // Providers (deferred UI, API surface ready)
    GetProxyProviders(ctx context.Context) (map[string]Provider, error)
    UpdateProxyProvider(ctx context.Context, name string) error

    GetVersion(ctx context.Context) (*Version, error)

    // Connections
    CloseConnection(ctx context.Context, id string) error
    CloseAllConnections(ctx context.Context) error
}
```

**Explicitly NOT used**: `GET /group/:name/delay`. The official docs document a destructive side effect: it *"清除自动策略组的 fixed 选择"* (clears the fixed selection of auto groups). Group-wide testing (the `T` key) is implemented as a bounded fan-out of `TestProxyDelay` per member node instead — same data, no side effect.

### 3.2 API Data Types

```go
// internal/api/types.go

type Proxy struct {
    Name         string   `json:"name"`
    Type         string   `json:"type"`   // Shadowsocks, VMess, Trojan, DIRECT, Selector, URLTest, Fallback, LoadBalance, Relay
    UDP          bool     `json:"udp"`
    UOT          bool     `json:"uot"`
    XUDP         bool     `json:"xudp"`
    TFO          bool     `json:"tfo"`
    MPTCP        bool     `json:"mptcp"`
    Smux         bool     `json:"smux"`
    Alive        bool     `json:"alive"`
    History      []DelayEntry `json:"history"`
    Extra        map[string][]DelayEntry `json:"extra"`
    Interface    string   `json:"interface"`
    RoutingMark  int      `json:"routing-mark"`
    ProviderName string   `json:"provider-name"`
    DialerProxy  string   `json:"dialer-proxy"`

    // Group fields
    Now            string   `json:"now,omitempty"`
    All            []string `json:"all,omitempty"`
    TestURL        string   `json:"testUrl,omitempty"`
    Hidden         bool     `json:"hidden,omitempty"`
    Icon           string   `json:"icon,omitempty"`
    EmptyFallback  string   `json:"emptyFallback,omitempty"`
    ExpectedStatus string   `json:"expectedStatus,omitempty"`
    Fixed          string   `json:"fixed,omitempty"` // URLTest/Fallback: manually pinned node
}

type DelayEntry struct {
    Time  string `json:"time"`
    Delay uint16 `json:"delay"` // 0 = timeout/never tested
}

type TrafficSnapshot struct {
    Up        int64 `json:"up"`
    Down      int64 `json:"down"`
    UpTotal   int64 `json:"upTotal"`
    DownTotal int64 `json:"downTotal"`
}

type ConnectionMetadata struct {
    Network     string `json:"network"` // tcp / udp
    Type        string `json:"type"`    // HTTP / HTTPS / SOCKS5 ...
    SourceIP    string `json:"sourceIP"`
    Destination string `json:"destination"`
    SourcePort  string `json:"sourcePort"`
    DestPort    string `json:"destinationPort"`
    Host        string `json:"host"`
    Process     string `json:"process"`
    ProcessPath string `json:"processPath"`
}

type Connection struct {
    ID             string             `json:"id"`
    Metadata       ConnectionMetadata `json:"metadata"`
    Upload         int64              `json:"upload"`
    Download       int64              `json:"download"`
    Start          string             `json:"start"`
    Chains         []string           `json:"chains"`
    ProviderChains []string           `json:"providerChains"`
    Rule           string             `json:"rule"`
    RulePayload    string             `json:"rulePayload"`
}

type ConnectionsSnapshot struct {
    DownloadTotal int64        `json:"downloadTotal"`
    UploadTotal   int64        `json:"uploadTotal"`
    Memory        int64        `json:"memory"`
    Connections   []Connection `json:"connections"`
}

// LogEntry — structured mode (WS /logs?format=structured)
type LogEntry struct {
    Time    string        `json:"time"`    // "HH:MM:SS"
    Level   string        `json:"level"`   // info / warning / error / debug
    Message string        `json:"message"`
    Fields  []LogField    `json:"fields"`
}

type LogField struct {
    Key   string `json:"key"`
    Value string `json:"value"`
}

type Config struct {
    Port      int    `json:"port"`
    SocksPort int    `json:"socks-port"`
    MixedPort int    `json:"mixed-port"`
    Mode      string `json:"mode"` // rule | global | direct
    LogLevel  string `json:"log-level"`
    AllowLAN  bool   `json:"allow-lan"`
    IPv6      bool   `json:"ipv6"`
}

type Version struct {
    Meta    bool   `json:"meta"`
    Version string `json:"version"`
}
```

### 3.3 Stream Hub (WebSocket streaming)

**Pattern**: long-lived goroutines that own their WS connection and push messages directly into the program via an injected `p.Send`. This replaces v1.0's recursive channel-reading `tea.Cmd`, which risked duplicate readers, races on re-schedule, and goroutine leaks on quit.

```go
// internal/api/stream.go

type StreamKind int

const (
    StreamTraffic StreamKind = iota
    StreamConnections
    StreamLogs
)

type StreamHub struct {
    client API
    send   func(tea.Msg)          // injected: p.Send, safe from any goroutine
    ctx    context.Context
    cancel context.CancelFunc
}

func NewStreamHub(client API, send func(tea.Msg)) *StreamHub

// Start launches one goroutine per stream. Called once, after the first
// successful core connectivity check (never while the core is offline,
// never after an auth failure — see §10).
func (h *StreamHub) Start() error

// Close cancels the context; goroutines drain, close WS conns, exit. Called
// via defer in main after p.Run() returns.
func (h *StreamHub) Close()
```

Each goroutine:

```go
func (h *StreamHub) pumpTraffic() {
    for {
        ch, err := h.client.StreamTraffic(h.ctx) // WS /traffic
        if h.ctx.Err() != nil {
            return // shutting down — do not retry
        }
        if err != nil {
            if errors.Is(err, api.ErrUnauthorized) {
                h.send(StreamStatusMsg{Stream: StreamTraffic, Err: err, Fatal: true})
                return // auth errors are terminal: no retry loop
            }
            h.send(StreamStatusMsg{Stream: StreamTraffic, Err: err})
        } else {
            h.send(StreamStatusMsg{Stream: StreamTraffic, Connected: true})
            for snap := range ch {
                h.send(TrafficUpdateMsg(snap)) // p.Send is thread-safe
            }
            h.send(StreamStatusMsg{Stream: StreamTraffic, Connected: false})
        }
        // Unified backoff for ALL retry paths: 1s, 2s, 4s, ... max 30s.
        if !sleepBackoff(h.ctx) {
            return
        }
    }
}
```

**Streams run for the entire app lifetime** — they are never torn down on tab switches. Rationale: (a) the logs ring buffer must not develop gaps; (b) WS churn on rapid tab switching is worse than three idle 1 msg/sec connections; (c) render cost is controlled at the view layer (§11), not by disconnecting data sources.

**Wiring order** (main.go):

```go
p := tea.NewProgram(m, tea.WithAltScreen())
hub := api.NewStreamHub(client, p.Send) // p.Send safe before Run
m.SetStreamHub(hub)                      // model holds it for lifecycle control
go versionCheck(p, client)               // first connectivity probe
if _, err := p.Run(); err != nil { ... }
defer hub.Close()                        // p.Run returned: drain goroutines
```

Streams start on the first `CoreReadyMsg`; on `CoreAuthFailedMsg` they never start.

---

## 4. TUI Layout & Views

### 4.1 Screen Anatomy

The terminal is divided into three immutable zones:

```
┌─────────────────────────────────────────────────────────────────────────┐
│ HEADER (3 lines; 2 in compact mode)                                    │
│   Line 1: Logo + Core status + Shell env status + Mode + Traffic       │
│   Line 2: Separator                                                     │
│   Line 3: Tab bar                                                       │
├─────────────────────────────────────────────────────────────────────────┤
│ BODY (flexible)                                                         │
├─────────────────────────────────────────────────────────────────────────┤
│ FOOTER (2 lines)                                                        │
│   Line 1: Context-sensitive keyhints                                    │
│   Line 2: Toast notifications / persistent banners                      │
└─────────────────────────────────────────────────────────────────────────┘
```

### 4.2 Color System

Tokyo Night palette, defined once in `styles.go`:

| Role | Hex | ANSI256 | Usage |
|---|---|---|---|
| Primary | #7AA2F7 | 111 | Active borders, logo, selected tab |
| Secondary | #BB9AF7 | 141 | Group type badges, mode indicator |
| Accent | #7DCFFF | 117 | Provider names |
| Success | #9ECE6A | 149 | Latency < 200ms, alive, env inherited |
| Warning | #E0AF68 | 179 | Latency 200–500ms |
| Danger | #F7768E | 204 | Latency > 500ms / timeout, errors |
| Pin | #E0AF68 | 179 | `[Fixed]` badge on pinned nodes |
| Text Primary | #C0CAF5 | 189 | Main text |
| Text Secondary | #565F89 | 60 | Hints, inactive, timestamps |
| Surface Alt | #1F2335 | 236 | Selected row, cards |
| Border | #3B4261 | 59 | Inactive pane borders |

### 4.3 Tab 1: Proxies View (Default)

```
 ⚡ STYX v0.1.0 │ Core: ● 127.0.0.1:9090 │ Env: −off │ Mode: [Rule] │ ↑ 1.2KB/s ↓ 24.5KB/s
 ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
 ▸ Proxies │ Health │ Connections │ Logs

 ╭── Proxy Groups ──────────╮ ╭── Nodes: PROXY (28) ──────────────────────────────────────╮
 │                           │ │                                                             │
 │ ▸ PROXY          Selector │ │  #  Name                    Type     Delay    Status       │
 │   AI-Services    Selector │ │  ──  ─────────────────────  ───────  ───────  ──────────   │
 │   GitHub         URLTest  │ │  1  🇭🇰 HK-BGP-01 [IEPL]     SS        42ms   ● Active     │
 │   Media          Fallback │ │ >2  🇭🇰 HK-BGP-02 [IEPL]     SS        48ms   ● Active     │
 │   Registry       URLTest  │ │  3  🇯🇵 JP-Tokyo-01          VMess     89ms   ○ Avail      │
 │   Final          Selector │ │  4  🇯🇵 JP-Tokyo-02          VMess     94ms   ○ Avail      │
 │                           │ │  5  🇸🇬 SG-Sing-01           Trojan   120ms   ○ Avail      │
 │                           │ │  6  🇺🇸 US-SV-01             SS       180ms   ○ Avail      │
 │                           │ │  7  🇺🇸 US-SV-02             SS       195ms   ○ Avail      │
 │                           │ │  8  🇩🇪 DE-Frank-01  [Fixed] Trojan   T/O     ✕ Error      │
 │                           │ │                                                             │
 ╰───────────────────────────╯ ╰─────────────────────────────────────────────────────────────╯
 ╭── Preview ────────────────────────────────────────────────────────────────────────────────╮
 │ HK-BGP-02 │ SS/AEAD-256-GCM │ UDP ✓ │ Avg 51ms │ History 5 │ Last test 14:20             │
 ╰───────────────────────────────────────────────────────────────────────────────────────────╯
 Tab Pane │ j/k Nav │ Enter Select/Unpin │ / Filter │ t Test │ T Test Group │ S Subshell │ ? Help
```

#### Group Pane Rules

- Source: `GET /group` — **ordered array, config-file order preserved**. Never `GET /proxies` (map → random order).
- Filter: show `Selector`, `URLTest`, `Fallback`, `LoadBalance`; hide `hidden: true` groups and built-in singletons `DIRECT`/`REJECT`/`COMPATIBLE`.
- **GLOBAL is special-cased**: when core mode == `global` (per `GET /configs`), a `GLOBAL` entry is **pinned at the top** of the group list with a distinct `🌐 GLOBAL` badge, and its members are switchable via the normal `Enter` flow (`PUT /proxies/GLOBAL`). In `rule`/`direct` mode GLOBAL is hidden. This closes the v1.0 dead end where global mode offered no exit-node selection.
- Each row: `[cursor] [icon] [name] [type-badge]`; type badge right-aligned in Secondary; `URLTest`/`Fallback` groups whose `Fixed != ""` show a `[Fixed]` marker in the group row too.
- Selected group: `Surface Alt` background + Primary left border accent.

#### Node Pane Rules

- Members of the selected group (`All` field), resolved against the `/proxies` map for details.
- Sort: active node(s) pinned top; then ascending latest delay; timeout/never-tested last; stable within ties (config order).
- Columns: `#`, `Name`, `Type`, `Delay`, `Status`.
  - Delay coloring: < 200ms Success, 200–500 Warning, > 500 Danger, `T/O` dimmed Danger.
  - Status: `● Active` (Success) — group's `Now`; `○ Avail` (dim); `✕ Error` (Danger, `alive == false` or timeout).
  - Nodes that are the group's `Fixed` value on auto groups show a `[Fixed]` badge (Pin color) next to the name.
- In layouts where the Status column is dropped (80–99 cols), compact glyphs (`●`/`○`/`✕`) are **kept as a one-char prefix on the name column** so error state survives.

#### Preview Bar

- Fields: Name | Protocol family | UDP support | avg of last 5 history entries | history depth | last test time.
- Data source: `history` from the proxy object only. Server address/cipher are NOT exposed by the API — the preview never fabricates them (v1.0 showed `server:443` placeholders; removed).

#### Responsive Layout

Layout is computed by a single function, `layout.computeLayout(width, height) → LayoutDimensions`, which every size-dependent component consumes. No magic numbers inline. Named constants: `paneGap = 1`, `borderOverhead = 2` (per bordered pane).

| Width | Groups pane | Nodes pane | Preview |
|---|---|---|---|
| ≥ 120 | 28 cols | rest | 3-line bar |
| 100–119 | 24 cols | rest, hide Type col | 3-line bar |
| 80–99 | 22 cols | rest, hide Type + Status cols (glyph prefix kept) | hidden |
| < 80 | **stacked mode**: one full-width pane at a time; `Tab`/`l` advances, `Esc`/`h` returns to groups; header shows breadcrumb `Groups ▸ PROXY ▸ Nodes` | | hidden |

| Height | Behavior |
|---|---|
| ≥ 30 | Full layout |
| 20–29 | Preview hidden |
| < 20 | Preview hidden + 2-line compact header (logo+core+mode only) |
| < 15 rows or < 60 cols | Refuse to start: print minimum-size message and exit |

### 4.4 Tab 2: Health Matrix View

```
 ⚡ STYX v0.1.0 │ Core: ● │ Env: −off │ Mode: [Rule] │ ↑ 0B/s ↓ 0B/s
 ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
 Proxies │ ▸ Health │ Connections │ Logs

 ╭── Target × Node ─────────────────────────────────────── r Retest All ──────────────╮
 │ Target              Expected   HK-01    HK-02    JP-01    SG-01    US-01           │
 │ ───────────────────  ────────  ──────── ──────── ──────── ──────── ────────        │
 │ GitHub API           403         68ms     72ms    112ms    140ms    180ms          │
 │ OpenAI API           401        110ms    105ms    135ms    180ms     82ms          │
 │ Anthropic API        405        125ms    120ms    140ms    195ms     90ms          │
 │ Docker Hub           401         85ms     90ms    120ms    155ms    190ms          │
 │ NPM Registry         200         45ms     48ms     95ms    130ms    175ms          │
 │ PyPI                 200         55ms     52ms    105ms    140ms    185ms          │
 │ Crates.io            403         60ms     62ms    110ms    145ms    190ms          │
 │ Go Proxy             200         42ms     45ms     88ms    125ms    170ms          │
 ╰─────────────────────────────────────────────────────────────────────────────────────╯
 ╭── Insight ──────────────────────────────────────────────────────────────────────────╮
 │ Best for OpenAI/Anthropic: US-01 · Best for registries: HK-01 │ Apply target: PROXY│
 ╰─────────────────────────────────────────────────────────────────────────────────────╯
 j/k Target │ h/l Node │ Enter Apply Best │ t Test Row │ r Retest All │ ? Help
```

#### Health Check Implementation

Probe = `GET /proxies/:node/delay?url=<target>&expected=<code>&timeout=<ms>` through the core API. This routes through the exact node, honors per-target expected status, and needs no local proxy wiring.

**Every target MUST declare its expected status.** Mihomo's delay probe defaults to expecting 2xx; half of the default targets legitimately return non-2xx when unauthenticated. Defaults below were **verified 2026-08-25** (status codes measured; PyPI payload weighed):

| Target | URL | Expected | Note |
|---|---|---|---|
| GitHub API | `https://api.github.com` | `403` | unauthenticated rate-limit response |
| OpenAI API | `https://api.openai.com/v1/models` | `401` | auth required |
| Anthropic API | `https://api.anthropic.com/v1/models` | `405` | GET not allowed — auth wall |
| Docker Hub | `https://registry-1.docker.io/v2/` | `401` | registry auth handshake |
| NPM Registry | `https://registry.npmjs.org` | `200` | 2-byte body |
| PyPI | `https://pypi.org/` | `200` | **root page (~22KB). NEVER `/simple/` — 45MB index** |
| Crates.io | `https://crates.io/api/v1` | `403` | |
| Go Proxy | `https://proxy.golang.org` | `200` | |

```go
// internal/health/checker.go

type Target struct {
    Name     string // display name
    URL      string // probe URL
    Expected string // Mihomo expected-status syntax: "200", "401", "200-299", "200/204"
    Group    string // optional: group eligible for "apply best" (must be a Selector)
}

type Result struct {
    Target  string
    Node    string
    DelayMS uint16 // 0 = timeout/error
    Err     error
}

// Check streams one Result per completed cell (progressive matrix fill),
// bounded by a semaphore of size concurrency. Results surface as
// HealthResultMsg via the injected send func — NOT as a blocking []Result.
func Check(ctx context.Context, targets []Target, nodes []string,
    client api.API, timeoutMS, concurrency int, send func(health.Result))
```

The client's `http.Transport` is pre-tuned (`MaxIdleConnsPerHost: 16`) so parallel probes don't queue on the default per-host idle pool.

#### Matrix Node Selection

When `health.nodes` is empty: take the **first `Selector` group in `GET /group` order** (deterministic), rank members by latest known delay, take top 5. When fewer than 5 have data, untested members fill in config order.

#### "Apply Best" Semantics (Enter)

- Only enabled when the config's per-target `group` field names a **Selector** group and the best node is a member of it (`node ∈ group.All` — validated before the PUT).
- If `group` is empty or not a Selector, Enter shows an info toast naming the best node — it never mutates routing.
- Applying to a URLTest/Fallback group is deliberately **not offered** from the matrix (pinning auto groups silently disables failover); pinning is a first-class, explicit action in Tab 1 instead.

### 4.5 Tab 3: Connections View

```
 ╭── Connections (42) ─────────────── Total ↑ 24.5MB ↓ 1.2GB ── / Filter ── o Sort: ↓DL ─╮
 │ Host                         Net  Type    Chain          Rule        ↑       ↓   Age │
 │ ───────────────────────────  ───  ──────  ─────────────  ──────────  ──────  ─────── │
 │ api.github.com:443           TCP  HTTPS   HK-BGP-01      Domain      2.1K   48.3K  5m │
 │ registry.npmjs.org:443       TCP  HTTPS   HK-BGP-01      Domain       512B    128K 45s │
 ╰─────────────────────────────────────────────────────────────────────────────────────╯
 j/k Nav │ / Filter │ x Close │ X Close All (confirm) │ o Sort │ ? Help
```

- Data: `WS /connections?interval=1000` (stream always on — §3.3); each snapshot replaces state.
- Render: only the visible window of rows is formatted (virtualized); full list stays in memory for filter/sort.
- Sort (`o` cycles): download ↓ / upload ↓ / age ↓ / host A→Z.
- `X` opens a confirm modal (`Close all N connections? y/n`) before `DELETE /connections`.
- Process name shown when non-empty (column revealed at ≥ 120 cols).

### 4.6 Tab 4: Logs View

```
 ╭── Logs ───────────────────────────── Level: [info] ── / Filter ── P Pause ───────────╮
 │ 14:20:11 INFO  [TCP] api.github.com:443 --> HK-BGP-01 match Domain                  │
 │ 14:20:12 WARN  [DNS] dns.google:443 timeout after 5s                                 │
 ╰──────────────────────────────────────────────────────────────────────────────────────╯
 j/k Scroll │ G Bottom │ P Pause │ l Level │ / Filter │ ? Help
```

- Source: `WS /logs?level=<level>&format=structured` (stream always on; ring buffer holds the last 1000 entries regardless of active tab — no gaps).
- **Batched flush**: incoming entries accumulate and are committed to the model at most once per 50ms (a `tea.Tick`-driven flush). A chatty core at `debug` produces one re-render per 50ms, not one per line.
- Level colors: DEBUG dim, INFO normal, WARN Warning, ERROR Danger. `l` cycles `debug → info → warning → error` (reconnects the log stream at the new level).
- Auto-scroll (tail) default; manual `j/k` pauses; `G` resumes tail at bottom.
- Only visible rows are rendered.

---

## 5. Interaction Design

### 5.1 Keymap

Definitions centralized in `internal/tui/keymap.go`. Runtime rebinding is **out of scope until v0.5** (the YAML `keymap:` block is intentionally absent from the config schema until then — no dead config surface).

#### Global Keys (active in Normal mode on every tab)

| Key | Action | Notes |
|---|---|---|
| `1` `2` `3` `4` | Switch tab | Resets any active filter |
| `Tab` / `Shift+Tab` | Cycle pane focus (Tab 1); advance/return in stacked mode | |
| `q` / `Ctrl+C` | Quit | |
| `?` | Help overlay | Overlay — stacks on top of any base state |
| `L` | Toggle language zh/en | Case-sensitive: `l` is a tab-local key |
| `S` | **Spawn proxied subshell** (`tea.ExecProcess`) | Case-sensitive: `s` is NOT bound globally — see Tab 3 `o` |
| `m` | Cycle core mode rule → global → direct | GLOBAL group auto-reveals in group list (§4.3) |
| `Esc` | Cancel: close filter/modal; in stacked mode return to groups | |

#### Tab 1: Proxies

| Key | Context | Action |
|---|---|---|
| `j`/`k` `↑`/`↓` | either pane | Move cursor |
| `g` / `G` | any list | Top / bottom |
| `Enter` / `Space` | nodes | **Select node** (Selector: set `now`; auto group: set `Fixed` pin, badge appears). If the node is already `Fixed` on an auto group, Enter **unpins** (`DELETE /proxies/:group`) — pin/unpin is one toggle |
| `/` | any | Open filter |
| `t` | nodes | Test highlighted node delay |
| `T` | groups | Test all members (fan-out of per-node delay calls — no `/group/:name/delay`, §3.1) |
| `Esc` | filter open | Close filter, restore list |

#### Tab 2: Health

| Key | Action |
|---|---|
| `j`/`k` | Move target cursor |
| `h`/`l` | Move node cursor |
| `Enter` | Apply best node to target's configured Selector group (guarded, §4.4) |
| `t` | Test one row (target × all nodes) |
| `r` | Retest whole matrix |

#### Tab 3: Connections

| Key | Action |
|---|---|
| `j`/`k` | Navigate |
| `/` | Filter (host + chain + rule) |
| `x` | Close selected connection |
| `X` | Close all — **confirm modal first** |
| `o` | Cycle sort |

#### Tab 4: Logs

| Key | Action |
|---|---|
| `j`/`k` | Scroll (pauses tail) |
| `G` | Jump to bottom, resume tail |
| `P` | Pause/resume tail |
| `l` | Cycle level filter |
| `/` | Filter content |

#### Collision audit (v1.0 → v1.1)

| Binding | v1.0 | v1.1 | Reason |
|---|---|---|---|
| Shell toggle | `s` (global) | **`S`** (global) | v1.0 `s` shadowed Tab 3 sort — dead key |
| Connections sort | `s` (context) | **`o`** | same fix |
| Language | `L` | `L` | `l` vs `L` now deliberately distinct; both documented case-sensitive |
| Provider update | `u` | **removed** | provider UI deferred past v0.5; no key until it ships |

### 5.2 Key Dispatch Order (corrected)

Input capture is **innermost-first**. Text inputs and overlays consume keys before global bindings can see them:

```go
case tea.KeyMsg:
    switch {
    case m.filterActive:              // 1. text input owns ALL keys while focused
        m.filter, cmd = m.filter.Update(msg) // (its own Esc/Enter/↑↓ handled internally)
        return m, cmd
    case m.helpActive:                // 2. help overlay
        m.helpModal, cmd = m.helpModal.Update(msg)
        return m, cmd
    case m.confirm != nil:            // 3. confirm modal (y/n/Esc)
        ...
    }
    if cmd := m.handleGlobalKey(msg); cmd != nil { // 4. global keys
        return m, cmd
    }
    return m.updateActiveTab(msg)     // 5. tab-local keys
```

v1.0 dispatched global keys first — typing `q` in "quiet", `s` in "singapore", or any digit inside the filter would quit the app, toggle the shell, or switch tabs mid-word. Fixed by ordering.

### 5.3 Fuzzy Filter Behavior

- Inline input in the pane title bar (no modal).
- Matching: `sahilm/fuzzy` per rune over the full candidate string; space-separated tokens are AND-ed across the whole string. CJK input is matched rune-wise as a single token when no spaces are present (Chinese node names have no spaces — no tokenization is attempted on them).
- Results update per keystroke.
- **`Enter` closes the filter and positions the cursor on the top match — it does NOT switch the node.** An explicit second `Enter`/`Space` performs the switch. (Rationale: filtering to *inspect* latency must never reroute traffic as a side effect.)
- `Esc` cancels and restores the unfiltered list; `↑`/`↓` move within filtered results.

### 5.4 View State Machine

Overlay stack, not a flat enum. Base states: `Normal`, `Filtering` (filter owns input). Overlays: `Help`, `Confirm`. Overlays stack on the base state and pop back to it (`Esc`).

```
        ┌──────────┐   '/'    ┌───────────┐
        │  Normal  │ ───────► │ Filtering │
        └────┬─────┘ ◄─────── └─────┬─────┘
             │ '?' / 'X'             │ '?' (overlay stacks on Filtering)
             ▼                       ▼
        ┌──────────┐            ┌─────────────────┐
        │  Help /  │            │ Help over Filter │
        │ Confirm  │            └────┬────────────┘
        └────┬─────┘                 │ Esc pops overlay only
             │ Esc                    ▼ (still Filtering)
             ▼
        back to prior base state
```

Rules:
- Tab switch (`1`–`4`) resets `Filtering` → `Normal` and closes overlays.
- `Confirm` is required before: close-all-connections (`X`). Nothing else is destructive enough to warrant it (node switch is instantly reversible).
- **In-flight switch guard**: every switch/patch request carries a monotonically increasing sequence number; responses with a stale seq are dropped (guards against double-`Enter` races and late responses after further switching).

---

## 6. Bubble Tea Model Architecture

### 6.1 Message Types

```go
// internal/tui/messages.go

// --- Core lifecycle ---
type CoreReadyMsg struct{ Version api.Version }
type CoreOfflineMsg struct{ Err error }        // network-class failure
type CoreAuthFailedMsg struct{ Err error }     // HTTP 401 — terminal, halts retries

// --- Data ---
type GroupsLoadedMsg struct{ Groups []api.Proxy }
type ProxiesLoadedMsg struct{ Nodes map[string]api.Proxy }
type ConfigLoadedMsg api.Config
type ModeChangedMsg struct{ Mode string; Seq uint64; Err error }

type ProxySwitchMsg struct {
    Group, Node string
    Pin  bool   // true = fixed pin on auto group
    Seq  uint64 // stale responses dropped by AppModel
    Err  error
}
type ProxyUnpinMsg struct{ Group string; Seq uint64; Err error }

type DelayTestedMsg struct{ Name string; Delay uint16; Err error }
type GroupDelayProgressMsg struct{ Group string; Done, Total int }

// --- Streams (p.Send from StreamHub goroutines) ---
type TrafficUpdateMsg api.TrafficSnapshot
type ConnectionsUpdateMsg api.ConnectionsSnapshot
type LogBatchMsg []api.LogEntry            // 50ms batched flush
type StreamStatusMsg struct {
    Stream    api.StreamKind
    Connected bool
    Err       error
    Fatal     bool                          // auth failure: stop retrying
}

// --- Health ---
type HealthResultMsg health.Result          // one matrix cell
type HealthCompleteMsg struct{}

// --- Connections ---
type ConnectionClosedMsg struct{ ID string; Err error }
type AllConnectionsClosedMsg struct{ Count int; Err error }

// --- UI ---
type LanguageChangedMsg struct{ Lang i18n.Language }
type SubshellExitedMsg struct{ Err error }  // tea.ExecProcess callback
type ToastMsg struct{ Text string; IsError bool; TTL time.Duration }
type ToastExpiredMsg struct{}
```

### 6.2 App Model (Root)

```go
type TabID int

const (
    TabProxies TabID = iota
    TabHealth
    TabConnections
    TabLogs
)

type PaneID int

const (
    PaneGroups PaneID = iota
    PaneNodes
)

type AppModel struct {
    client api.API
    cfg    *config.Config
    hub    *api.StreamHub // injected via SetStreamHub before p.Run

    width, height int
    layout        layout.Dimensions // computed by layout.computeLayout

    activeTab   TabID
    focusedPane PaneID
    stacked     bool // width < 80: single-pane stacked mode

    header  components.HeaderModel
    groups  components.GroupsModel
    nodes   components.NodesModel
    preview components.PreviewModel
    health  components.HealthModel
    conns   components.ConnectionsModel
    logs    components.LogsModel
    footer  components.FooterModel
    filter  components.FilterModel

    helpActive bool
    confirm    *components.ConfirmRequest // non-nil ⇒ modal shown

    switchSeq uint64 // in-flight guard, §5.4

    toast     string
    toastIsEr bool
}

// NewAppModel is the single constructor; sub-models start in valid zero states.
func NewAppModel(cfg *config.Config, client api.API, hub *api.StreamHub) *AppModel

func (m *AppModel) SetStreamHub(h *api.StreamHub)
```

Sub-models are **concrete value types with value-semantic methods** — e.g. `func (m GroupsModel) Update(msg tea.Msg) (GroupsModel, tea.Cmd)`, `func (m HeaderModel) SetSize(w int) HeaderModel`. v1.0's `Component` interface (returning the interface type) is removed: storing the result into a concrete field would have required type assertions at every call site. Components never handle `tea.KeyMsg` themselves; the AppModel routes input per §5.2.

Each chrome component exposes its rendered size: `HeaderModel.Height() int` (3, or 2 compact), `FooterModel.Height() int` (2), `PreviewModel.Height() int` (3, or 0 when hidden). `layout.computeLayout` is the only place pane geometry is derived.

### 6.3 Lifecycle: Init / Update

```go
func (m AppModel) Init() tea.Cmd {
    return tea.Batch(
        checkCoreConn(m.client),  // GET /version → CoreReadyMsg | CoreOfflineMsg | CoreAuthFailedMsg
        loadGroups(m.client),     // GET /group
        loadConfigs(m.client),    // GET /configs (mode drives GLOBAL visibility)
        detectShellEnv(),         // inherited env snapshot
        i18nInit(m.cfg.Language), // detect/apply language
    )
}
```

On the first `CoreReadyMsg`: `m.hub.Start()` (traffic/connections/logs goroutines) and schedule the 30s proxies refresh tick. On `CoreAuthFailedMsg`: streams never start; a persistent footer banner reads "Unauthorized — check core.secret"; only a restart with corrected config retries.

```go
func (m AppModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
    var cmds []tea.Cmd

    switch msg := msg.(type) {
    case tea.WindowSizeMsg:
        m.width, m.height = msg.Width, msg.Height
        m.layout = layout.Compute(msg.Width, msg.Height) // single source of truth
        m.header = m.header.SetSize(msg.Width).SetCompact(m.layout.CompactHeader)
        m.footer = m.footer.SetSize(msg.Width)
        m.groups = m.groups.SetSize(m.layout.GroupsPane)
        m.nodes = m.nodes.SetSize(m.layout.NodesPane)
        m.preview = m.preview.SetVisible(m.layout.ShowPreview).SetWidth(msg.Width)

    case tea.KeyMsg:
        return m.handleKey(msg) // §5.2 dispatch order

    case CoreReadyMsg:
        cmds = append(cmds, m.startStreams()) // hub.Start + refresh tick

    case CoreAuthFailedMsg:
        m.footer = m.footer.SetBanner(i18n.T().BannerAuth)
        // no retry loop — terminal condition

    case GroupsLoadedMsg:
        m.groups = m.groups.SetGroups(msg.Groups)
        m.nodes = m.nodes.SetIndex(msg.Groups)

    case TrafficUpdateMsg:
        m.header = m.header.SetTraffic(api.TrafficSnapshot(msg))

    case ConnectionsUpdateMsg:
        m.conns = m.conns.SetSnapshot(api.ConnectionsSnapshot(msg))

    case LogBatchMsg:
        m.logs = m.logs.Append(msg)

    case ProxySwitchMsg:
        if msg.Seq != m.switchSeq {
            break // stale response — dropped
        }
        if msg.Err != nil {
            cmds = append(cmds, toast(msg.Err.Error(), true))
        } else {
            cmds = append(cmds, toast(switchToast(msg), false), loadGroups(m.client))
        }
        // ... elided: analogous handlers
    }
    return m, tea.Batch(cmds...)
}
```

`View()` composes `header / active tab body / footer`, delegating each fragment to its sub-model. The Proxies tab composes `groups ‖ nodes` (or the stacked single pane) plus preview per `m.layout`.

---

## 7. Shell Proxy Management

### 7.1 CLI Commands

```bash
styx                    # TUI dashboard
styx on                 # emit shell exports for the live proxy address (+ hint if run bare)
styx off                # emit shell unsets
styx run [--] <cmd...>  # exec command with proxy env
styx status [--json]    # report proxy env state; exit 0 = proxied, 1 = not
styx env [--export|--export-fish]   # print resolved address/ports (for scripts)
styx shell-init <bash|zsh|fish>     # shell integration snippet
styx version
```

`styx on/off` bare cannot mutate the parent shell (a child process never can). They print the `export`/`unset` lines plus a one-line hint suggesting `eval "$(styx shell-init bash)"` when used interactively. The real toggling happens through the shell function (§7.2) or by `eval "$(styx on)"`.

### 7.2 Shell Integration

`eval "$(styx shell-init bash)"` in `~/.bashrc` (or zsh/fish equivalent) defines a `styx()` wrapper. The wrapper **delegates address resolution to the binary at call time** — no ports are baked into rc files:

```bash
# styx shell-init bash (generated)
styx() {
  case "$1" in
    on)
      eval "$(command styx env --export)"   # live resolution every invocation
      styx status ;;
    off)
      eval "$(command styx off)" ;;
    run)
      shift
      [ "$1" = "--" ] && shift              # strip separator
      eval "$(command styx env --export)"
      "$@"
      eval "$(command styx off)" ;;
    *)
      command styx "$@" ;;
  esac
}
```

fish flavor uses `set -gx`/`set -e` via `styx env --export-fish`; templates live in `internal/shell/shellinit.go` as literal strings, one per shell, integration-tested byte-for-byte.

**Address resolution** (`internal/shell/env.go`), in order:
1. Live query `GET /configs` → `mixed-port` || `port` (http) / `socks-port` (socks5)
2. Fallback: `config.yaml` `proxy.http` / `proxy.socks5`
3. Refuse with an error message if neither resolves (core offline and no fallback configured)

This kills the v1.0 stale-port failure mode where a Mihomo port change silently broke every spawned shell.

### 7.3 In-TUI Subshell (`S` key) and Honest Header

A TUI process cannot edit its parent shell's environment. The UI says so by design:

- **Header `Env:` field** reflects only the *inherited* environment (`http_proxy`/`https_proxy`/`all_proxy` present at launch, re-read on subshell return): `Env: ⚡ http://127.0.0.1:7890` or `Env: −off`. It never flips to ON as a claimed effect of an in-app key.
- **`S`** spawns a proxied interactive subshell via **`tea.ExecProcess`** (Bubble Tea suspends the renderer, runs the child attached to the terminal, restores the TUI on exit):

```go
func spawnSubshell(addr string) tea.Cmd {
    cmd := exec.Command(os.Getenv("SHELL"), "-i")
    cmd.Env = append(os.Environ(),
        "http_proxy="+addr, "https_proxy="+addr, "all_proxy="+addr,
        "STYX_SUBSHELL=1") // nested `styx` detects & warns
    return tea.ExecProcess(cmd, func(err error) tea.Msg { return SubshellExitedMsg{err} })
}
```

`STYX_SUBSHELL=1` makes nested `styx` invocations print a warning instead of nesting another TUI.

### 7.4 Windows Scope

Windows binaries build and run the TUI + API + delay tests (CI matrix, §12.2). **Shell integration (`on/off/run/shell-init`, `S` key) is POSIX-only** and documented as such; on Windows those subcommands print an explicit "not supported on this platform" message. PowerShell support is a possible post-1.0 addition, not a v1.x commitment.

---

## 8. Configuration

### 8.1 Resolution

1. `--config <path>` flag
2. `$STYX_CONFIG`
3. `$XDG_CONFIG_HOME/styx/config.yaml` (default `~/.config/styx/config.yaml`)

Secret resolution (highest first): `--secret` flag → `$STYX_SECRET` → `config.yaml core.secret`. The config file is written with **0600** permissions whenever styx creates or rewrites it.

### 8.2 Schema

```yaml
core:
  api: "http://127.0.0.1:9090"
  secret: ""            # prefer --secret / $STYX_SECRET over persisting here

# Fallback ONLY. Live address is derived from GET /configs at runtime (§7.2);
# these apply when the core is unreachable.
proxy:
  http: "http://127.0.0.1:7890"
  socks5: "socks5://127.0.0.1:7891"

language: "auto"        # auto | en | zh

health:
  timeout: 5000
  concurrency: 8
  nodes: []             # empty = top-5 of first Selector group (GET /group order)
  targets:              # expected codes verified 2026-08-25
    - {name: "GitHub API",    url: "https://api.github.com",              expected: "403", group: ""}
    - {name: "OpenAI API",    url: "https://api.openai.com/v1/models",    expected: "401", group: ""}
    - {name: "Anthropic API", url: "https://api.anthropic.com/v1/models", expected: "405", group: ""}
    - {name: "Docker Hub",    url: "https://registry-1.docker.io/v2/",    expected: "401", group: ""}
    - {name: "NPM Registry",  url: "https://registry.npmjs.org",          expected: "200", group: ""}
    - {name: "PyPI",          url: "https://pypi.org/",                   expected: "200", group: ""}
    - {name: "Crates.io",     url: "https://crates.io/api/v1",            expected: "403", group: ""}
    - {name: "Go Proxy",      url: "https://proxy.golang.org",            expected: "200", group: ""}

delay:
  url: "https://www.gstatic.com/generate_204"   # returns 204
  expected: "204"
  timeout: 5000
```

`keymap:` is intentionally absent until v0.5 (no dead config surface; §5.1).

### 8.3 Go Struct

```go
type Config struct {
    Core     CoreConfig     `yaml:"core"`
    Proxy    ProxyConfig    `yaml:"proxy"`
    Language string         `yaml:"language"`
    Health   HealthConfig   `yaml:"health"`
    Delay    DelayConfig    `yaml:"delay"`
}

type CoreConfig struct {
    API    string `yaml:"api"`
    Secret string `yaml:"secret"`
}

type ProxyConfig struct {
    HTTP   string `yaml:"http"`
    Socks5 string `yaml:"socks5"`
}

type HealthConfig struct {
    Timeout     int   `yaml:"timeout"`
    Concurrency int   `yaml:"concurrency"`
    Nodes       []string     `yaml:"nodes"`
    Targets     []HealthTarget `yaml:"targets"`
}

type HealthTarget struct {
    Name     string `yaml:"name"`
    URL      string `yaml:"url"`
    Expected string `yaml:"expected"` // required — loader rejects targets without it
    Group    string `yaml:"group"`    // optional apply-to Selector
}

type DelayConfig struct {
    URL      string `yaml:"url"`
    Expected string `yaml:"expected"`
    Timeout  int    `yaml:"timeout"`
}
```

The loader validates: non-empty `core.api`; every health target has `url` + `expected`; `expected` matches Mihomo syntax (`^\d{3}(-\d{3})?(/\d{3})*$`). Unknown keys are rejected (strict decode).

---

## 9. Internationalization (i18n)

Type-safe struct approach, zero runtime lookups:

- `i18n.Messages` — nested structs per UI area; both locale files must populate every field (compile-checked).
- `i18n.T()` returns the current `Messages`; `i18n.SetLanguage` / `Toggle` swap it; `LanguageChangedMsg` triggers full re-render.
- Startup resolution: `--lang` flag → config `language` → `$LC_ALL`/`$LANG` prefix `zh` → `en`.
- Persistence: `L` in the TUI updates `language` in config.yaml (async write).
- **Width discipline**: every layout/alignment computation uses `lipgloss.Width()` / `runewidth`; `len()` is banned in rendering code (CJK = 2 columns). Truncation via `runewidth.Truncate(s, w, "…")`.

i18n scaffolding (struct + both locales + `T()` calls at every string site) ships in **v0.1.0** — retrofitting string extraction across four tabs later was the v1.0 plan's hidden rewrite cost.

---

## 10. Error Handling & Resilience

### 10.1 Error Taxonomy

Every API/stream failure maps to exactly one class:

| Class | Detection | UX | Retry? |
|---|---|---|---|
| Auth | HTTP 401 | Persistent banner "Unauthorized — check core.secret"; streams never start | **No** — terminal until restart |
| Network | dial error / timeout / WS close | Header `Core: ✕ Offline`; stale-data indicators (`?`) on streams | Yes — unified backoff |
| API error | other 4xx/5xx | Toast with status code; last-known data retained | Per-action (user re-triggers) |

v1.0 had "retry every 5s" for the core check and separate WS backoff; v1.1 uses **one backoff policy everywhere**: exponential 1s → 2s → 4s → … capped 30s, reset on success.

### 10.2 Degradation Matrix

| Failure | Behavior |
|---|---|
| Core unreachable at launch | Skeleton UI + `Core: ✕ Offline`; retry with backoff; streams start on first success |
| 401 anywhere | Terminal banner, no retry loops, actions toast "unauthorized" |
| WS stream drops | `StreamStatusMsg` → per-stream stale indicator; auto-reconnect w/ unified backoff |
| Single API call fails | Toast; retain last state |
| Config missing | Defaults; file created (0600) on first persistent change |
| Terminal < 60×15 | Refuse to start with a clear message |
| Health probe timeout | Cell shows `T/O` (Danger); matrix row completes |

---

## 11. Performance Targets

| Metric | Target |
|---|---|
| RSS | < 20MB steady |
| Launch → first frame | < 300ms (render before network data lands) |
| Launch → interactive data | < 800ms (local core) |
| Keypress → paint | < 16ms |
| Any tab `View()` | < 8ms at 120×40 |

The v1.0 "60fps" target is dropped — Bubble Tea renders on message arrival (traffic arrives 1/sec), so a frame-rate target was measuring nothing. Real risks and their controls:

- **Logs at debug level**: batched 50ms flush (one `LogBatchMsg` per window) — worst case 20 renders/sec, each rendering only visible rows.
- **Thousands of connections**: snapshots held in memory; rendering virtualized to the visible window; sort/filter operate on the snapshot without re-rendering until the next commit.
- **Node tables**: only visible rows formatted; name truncation precomputed per resize, not per frame.
- Streams are **never** torn down for perf (§3.3) — three idle 1 msg/sec WS connections cost far less than reconnect churn.

Refresh cadence: groups/proxies re-fetch on any mutation and every 30s (tick); health matrix only on demand (`r`/`t`).

---

## 12. Release & Distribution

### 12.1 Milestones

| Version | Scope | Acceptance |
|---|---|---|
| **v0.1.0** | Config skeleton (api/secret/delay) + flags + **i18n skeleton** + API client (ordered groups, switch/pin/unpin, per-node delay) + Proxies tab incl. GLOBAL-in-global-mode + filter + fixed-pin badges | Browse groups (stable order), switch/pin/unpin, delay test node & group, zh/en toggle |
| **v0.2.0** | Shell: `on/off/run/status/env`, shell-init (bash/zsh/fish), `S` subshell via `tea.ExecProcess`, honest Env header | Full shell workflow from a fresh rc file |
| **v0.3.0** | Health matrix (verified default targets, streaming results, guarded apply) | Matrix fills progressively; apply works on configured Selector group |
| **v0.4.0** | Connections + Logs tabs (batched logs, virtualized rows, confirm-on-close-all) | Full dashboard |
| **v0.5.0** | Polish: responsive stacked mode, keymap overrides (`keymap:` schema lands here), state persistence (last tab/group) | Narrow-terminal usable |
| **v1.0.0** | Docs, GIF/asciinema, Homebrew tap | Public release |

### 12.2 Build & CI

- Matrix: linux/amd64, linux/arm64, darwin/amd64, darwin/arm64, windows/amd64 (build + tests; shell-integration tests POSIX-only, skipped on windows)
- Lint: golangci-lint (staticcheck, govet, errcheck, ineffassign)
- Release: GoReleaser on tag; checksums; Homebrew tap post-1.0

### 12.3 Testing Strategy

| Layer | Tool | Focus |
|---|---|---|
| API client | go test + httptest | error taxonomy (401 vs network), `expected` param plumbing, ordered group decode |
| Config | go test | strict decode, validation rules, 0600 write |
| i18n | go test | compile-checked completeness (both locales populate every field) |
| Health | go test + httptest | streaming results, semaphore bound, expected-code handling |
| Shell | go test (+bash/zsh/fish integration) | live resolution order, `--` stripping, fish syntax validity (`fish -n`) |
| TUI | `github.com/charmbracelet/x/exp/teatest/v2` | key dispatch order (filter-owns-input), stale-seq drop, GLOBAL reveal |
| E2E | manual + script | against a real Mihomo instance |

---

## 13. Open Questions

| # | Question | Status |
|---|---|---|
| ~~1~~ | ~~Bubble Tea v1 or v2?~~ | **Resolved**: v2 (`charm.land/bubbletea/v2`) — ecosystem verified complete (§2.3) |
| ~~2~~ | ~~Health check via API vs direct proxy dial?~~ | **Resolved**: API `/proxies/:name/delay` with per-target `expected` (§4.4) |
| 3 | Provider subscription UI (update/health-check) | Deferred past v0.5; API surface ready (`UpdateProxyProvider`) |
| 4 | Theme system | Hardcoded Tokyo Night until v1.0; then theme presets in config |
| 5 | Mouse support | Deferred; keyboard-first |
| 6 | PowerShell shell integration | Post-1.0 candidate; POSIX-only documented for v1.x (§7.4) |

---

## 14. Revision History

### v1.1 (2026-08-25) — post adversarial review

4 independent red-team tracks (API contract / TUI architecture / interaction / engineering) plus lead verification of every load-bearing claim. All critical + major findings fixed:

**Critical fixes**
1. §5.2 Key dispatch inverted to innermost-first — typing in the filter no longer triggers global actions (v1.0: typing `q` quit the app).
2. §4.3 GLOBAL group revealed (pinned top) when mode == global — exit-node selection restored.
3. §3.1/§4.4/§8 Health targets now carry mandatory `expected` status codes; defaults re-verified by measurement (4 of 8 targets return non-2xx unauthenticated; PyPI `/simple/` was a 45MB payload, now `/` ~22KB).
4. §6.3 `Init()` + `NewAppModel` specified; startup data/stream sequencing defined.
5. §3.3 Recursive channel-read `tea.Cmd` replaced by StreamHub goroutines + injected `p.Send` (no reader races, no leaks); unified shutdown via context.
6. §12.1 Milestones re-sequenced: config skeleton + i18n skeleton pulled into v0.1.0 (both were silent prerequisites of the first milestone).
7. §2.3 Dependencies pinned to `charm.land` v2 paths with verified versions; Open Question 1 closed. (Review claim "bubbles has no v2" was refuted by direct module-proxy verification: bubbles/v2 v2.2.1 ships table/list/viewport/textinput/key/help.)

**Major fixes**
- `T` no longer calls `GET /group/:name/delay` (documented side effect: clears `fixed` pins on auto groups) — replaced by bounded fan-out of per-node delay tests (§3.1, §5.1).
- Group order from `GET /group` (ordered array) instead of the `/proxies` map (§4.3).
- `DELETE /proxies/:name` surfaced: `ClearFixed` API + Enter-toggles-pin UX + `[Fixed]` badges (§3.1, §5.1).
- Health matrix `Enter` semantics defined: per-target `group` (Selector-only), membership validation, auto groups excluded (§4.4).
- `LogEntry`/`ConnectionMetadata` defined; `Proxy` gains `uot/xudp/mptcp/smux/emptyFallback`; `ReloadConfigs` documents `?force=true` (§3.2).
- Key collisions resolved: shell toggle `s`→`S`, connections sort `s`→`o`; provider-update `u` removed until it ships (§5.1).
- Shell honesty: header shows inherited env only; `S` spawns subshell via `tea.ExecProcess` (v1.0's "clear env in TUI process" was a no-op on the parent shell) (§7.3).
- shell-init resolves the address live per invocation (`styx env --export`); no baked ports; fish template specified; `run` strips `--` correctly (§7.2).
- Overlay-stack state machine + confirm modal for close-all + stale-response guard via sequence numbers (§5.4).
- `proxy.http/socks5` demoted to offline fallback; live derivation from `GET /configs` (§8.2).
- Streams run for app lifetime (v1.0's unsubscribe-on-tab-switch broke the log ring buffer and churned WS) (§3.3).
- `Component` interface removed — concrete value-semantic methods (§6.2).
- Perf section rewritten: event-driven targets, 50ms log batching, virtualized rows (§11).
- Health `Check` streams results (channel of cells) instead of blocking `[]Result`; transport tuned for concurrency (§4.4).
- Error taxonomy: 401 is terminal (no infinite retry); one backoff policy everywhere (§10).
- New message types: `CoreAuthFailedMsg`, `StreamStatusMsg`, `AllConnectionsClosedMsg`, `LogBatchMsg`, stale-seq fields (§6.1).

**Minor fixes**
- `layout.computeLayout` single source of geometry; named constants replace magic `-3`; `Height()` contracts on chrome components (§4.3, §6.2).
- Filter `Enter` positions cursor, does not switch node; CJK rune-wise matching specified (§5.3).
- Stacked mode: `Esc`/`h` back-navigation + breadcrumb; status glyphs preserved in narrow layouts (§4.3).
- `keymap:` removed from schema until v0.5 (dead config surface) (§8.2).
- Windows scope documented: TUI yes, shell integration POSIX-only (§7.4, §12.2).
- Secret handling: `--secret` / `$STYX_SECRET` / 0600 perms (§8.1).

### v1.0 (2026-08-25) — initial draft
