package api

import "encoding/json"

type Proxy struct {
	Name         string                  `json:"name"`
	Type         string                  `json:"type"`
	UDP          bool                    `json:"udp"`
	UOT          bool                    `json:"uot"`
	XUDP         bool                    `json:"xudp"`
	TFO          bool                    `json:"tfo"`
	MPTCP        bool                    `json:"mptcp"`
	Smux         bool                    `json:"smux"`
	Alive        bool                    `json:"alive"`
	History      []DelayEntry            `json:"history"`
	Extra        map[string][]DelayEntry `json:"extra"`
	Interface    string                  `json:"interface"`
	RoutingMark  int                     `json:"routing-mark"`
	ProviderName string                  `json:"provider-name"`
	DialerProxy  string                  `json:"dialer-proxy"`

	Now            string   `json:"now,omitempty"`
	All            []string `json:"all,omitempty"`
	TestURL        string   `json:"testUrl,omitempty"`
	Hidden         bool     `json:"hidden,omitempty"`
	Icon           string   `json:"icon,omitempty"`
	EmptyFallback  string   `json:"emptyFallback,omitempty"`
	ExpectedStatus string   `json:"expectedStatus,omitempty"`
	Fixed          string   `json:"fixed,omitempty"`
}

type DelayEntry struct {
	Time  string `json:"time"`
	Delay uint16 `json:"delay"`
}

// UnmarshalJSON accepts both Mihomo response variants. Recent Mihomo releases
// expose extra probe data as an object whose values contain alive/history;
// older cores returned history arrays directly.
func (p *Proxy) UnmarshalJSON(data []byte) error {
	var raw struct {
		Name           string                     `json:"name"`
		Type           string                     `json:"type"`
		UDP            bool                       `json:"udp"`
		UOT            bool                       `json:"uot"`
		XUDP           bool                       `json:"xudp"`
		TFO            bool                       `json:"tfo"`
		MPTCP          bool                       `json:"mptcp"`
		Smux           bool                       `json:"smux"`
		Alive          bool                       `json:"alive"`
		History        []DelayEntry               `json:"history"`
		Extra          map[string]json.RawMessage `json:"extra"`
		Interface      string                     `json:"interface"`
		RoutingMark    int                        `json:"routing-mark"`
		ProviderName   string                     `json:"provider-name"`
		DialerProxy    string                     `json:"dialer-proxy"`
		Now            string                     `json:"now"`
		All            []string                   `json:"all"`
		TestURL        string                     `json:"testUrl"`
		Hidden         bool                       `json:"hidden"`
		Icon           string                     `json:"icon"`
		EmptyFallback  string                     `json:"emptyFallback"`
		ExpectedStatus string                     `json:"expectedStatus"`
		Fixed          string                     `json:"fixed"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	*p = Proxy{
		Name: raw.Name, Type: raw.Type, UDP: raw.UDP, UOT: raw.UOT, XUDP: raw.XUDP,
		TFO: raw.TFO, MPTCP: raw.MPTCP, Smux: raw.Smux, Alive: raw.Alive,
		History: raw.History, Interface: raw.Interface, RoutingMark: raw.RoutingMark,
		ProviderName: raw.ProviderName, DialerProxy: raw.DialerProxy, Now: raw.Now,
		All: raw.All, TestURL: raw.TestURL, Hidden: raw.Hidden, Icon: raw.Icon,
		EmptyFallback: raw.EmptyFallback, ExpectedStatus: raw.ExpectedStatus, Fixed: raw.Fixed,
		Extra: make(map[string][]DelayEntry, len(raw.Extra)),
	}
	for key, value := range raw.Extra {
		var history []DelayEntry
		if err := json.Unmarshal(value, &history); err == nil {
			p.Extra[key] = history
			continue
		}
		var probe struct {
			History []DelayEntry `json:"history"`
		}
		if err := json.Unmarshal(value, &probe); err != nil {
			return err
		}
		p.Extra[key] = probe.History
	}
	return nil
}

type ConnectionsSnapshot struct {
	DownloadTotal int64        `json:"downloadTotal"`
	UploadTotal   int64        `json:"uploadTotal"`
	Memory        int64        `json:"memory"`
	Connections   []Connection `json:"connections"`
}

type ConnectionMetadata struct {
	Network     string `json:"network"`
	Type        string `json:"type"`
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

type TrafficSnapshot struct {
	Up        int64 `json:"up"`
	Down      int64 `json:"down"`
	UpTotal   int64 `json:"upTotal"`
	DownTotal int64 `json:"downTotal"`
}

type LogEntry struct {
	Time    string     `json:"time"`
	Level   string     `json:"level"`
	Message string     `json:"message"`
	Fields  []LogField `json:"fields"`
}

type LogField struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type Config struct {
	Port      int    `json:"port"`
	SocksPort int    `json:"socks-port"`
	MixedPort int    `json:"mixed-port"`
	Mode      string `json:"mode"`
	LogLevel  string `json:"log-level"`
	AllowLAN  bool   `json:"allow-lan"`
	IPv6      bool   `json:"ipv6"`
}

type Version struct {
	Meta    bool   `json:"meta"`
	Version string `json:"version"`
}

type Provider struct {
	Name             string  `json:"name"`
	Type             string  `json:"type"`
	VehicleType      string  `json:"vehicleType"`
	UpdatedAt        string  `json:"updatedAt"`
	Proxies          []Proxy `json:"proxies"`
	SubscriptionInfo struct {
		Upload   int64 `json:"Upload"`
		Download int64 `json:"Download"`
		Total    int64 `json:"Total"`
		Expire   int64 `json:"Expire"`
	} `json:"subscriptionInfo"`
}
