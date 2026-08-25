//go:build ignore

package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

type delayEntry struct {
	Time  string `json:"time"`
	Delay uint16 `json:"delay"`
}

type proxy struct {
	Name    string       `json:"name"`
	Type    string       `json:"type"`
	UDP     bool         `json:"udp"`
	Alive   bool         `json:"alive"`
	History []delayEntry `json:"history"`
	Now     string       `json:"now,omitempty"`
	All     []string     `json:"all,omitempty"`
	Fixed   string       `json:"fixed,omitempty"`
	Hidden  bool         `json:"hidden,omitempty"`
}

type groupResp struct {
	Proxies []proxy `json:"proxies"`
}

type proxiesResp struct {
	Proxies map[string]proxy `json:"proxies"`
}

type coreConfig struct {
	Port      int    `json:"port"`
	SocksPort int    `json:"socks-port"`
	MixedPort int    `json:"mixed-port"`
	Mode      string `json:"mode"`
	LogLevel  string `json:"log-level"`
	AllowLAN  bool   `json:"allow-lan"`
	IPv6      bool   `json:"ipv6"`
}

type versionResp struct {
	Meta    bool   `json:"meta"`
	Version string `json:"version"`
}

var (
	mu    sync.Mutex
	mode  = "rule"
	now   = map[string]string{} // group -> selected node
	fixed = map[string]string{} // group -> pinned node
)

var nodeNames = []string{
	"HK-BGP-01", "HK-BGP-02", "JP-Tokyo-01", "JP-Tokyo-02",
	"SG-Sing-01", "US-SV-01", "US-SV-02", "DE-Frank-01",
}

var groupDefs = []struct {
	Name string
	Type string // Selector | URLTest | Fallback
}{
	{"PROXY", "Selector"},
	{"AI-Services", "Selector"},
	{"GitHub", "URLTest"},
	{"Media", "Fallback"},
}

var nodeHistories = map[string][]delayEntry{}

func init() {
	// Deterministic per-node delays so ordering is stable in E2E checks.
	delays := map[string]uint16{
		"HK-BGP-01": 42, "HK-BGP-02": 48, "JP-Tokyo-01": 89, "JP-Tokyo-02": 94,
		"SG-Sing-01": 120, "US-SV-01": 180, "US-SV-02": 195, "DE-Frank-01": 0, // 0 = timeout
	}
	for _, n := range nodeNames {
		nodeHistories[n] = []delayEntry{{Time: "2026-08-25T12:00:00Z", Delay: delays[n]}}
	}
	now["PROXY"] = "HK-BGP-01"
	now["AI-Services"] = "US-SV-01"
	now["GitHub"] = "JP-Tokyo-01" // auto: derived, but keep for rendering
	now["Media"] = "HK-BGP-02"
}

func members(g string) []string {
	return nodeNames
}

func logAction(format string, args ...any) {
	fmt.Fprintf(os.Stdout, "[fake] "+format+"\n", args...)
}

func buildGroups() []proxy {
	mu.Lock()
	defer mu.Unlock()
	var out []proxy
	for _, g := range groupDefs {
		p := proxy{
			Name:    g.Name,
			Type:    g.Type,
			UDP:     false,
			Alive:   true,
			History: nil,
			Now:     now[g.Name],
			All:     members(g.Name),
			Fixed:   fixed[g.Name],
		}
		out = append(out, p)
	}
	// Hidden group must be filtered by the client.
	out = append(out, proxy{Name: "Secret", Type: "Selector", Hidden: true, All: []string{"HK-BGP-01"}})
	return out
}

func buildProxies() map[string]proxy {
	mu.Lock()
	defer mu.Unlock()
	out := map[string]proxy{}
	for _, g := range groupDefs {
		out[g.Name] = proxy{
			Name: g.Name, Type: g.Type, Alive: true,
			Now: now[g.Name], All: members(g.Name), Fixed: fixed[g.Name],
		}
	}
	for _, n := range nodeNames {
		out[n] = proxy{
			Name: n, Type: "Shadowsocks", UDP: true, Alive: true,
			History: nodeHistories[n],
		}
	}
	out["DIRECT"] = proxy{Name: "DIRECT", Type: "Direct", Alive: true}
	out["REJECT"] = proxy{Name: "REJECT", Type: "Reject", Alive: true}
	out["Secret"] = proxy{Name: "Secret", Type: "Selector", Hidden: true, All: []string{"HK-BGP-01"}}
	return out
}

func main() {
	addr := flag.String("addr", "127.0.0.1:9099", "listen address")
	flag.Parse()

	mux := http.NewServeMux()

	mux.HandleFunc("/version", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, versionResp{Meta: true, Version: "fake-1.0.0"})
	})

	mux.HandleFunc("/group", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, groupResp{Proxies: buildGroups()})
	})

	mux.HandleFunc("/proxies", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, proxiesResp{Proxies: buildProxies()})
	})

	mux.HandleFunc("/proxies/", func(w http.ResponseWriter, r *http.Request) {
		rest := strings.TrimPrefix(r.URL.Path, "/proxies/")
		if strings.HasSuffix(rest, "/delay") {
			name := strings.TrimSuffix(rest, "/delay")
			urlParam := r.URL.Query().Get("url")
			if urlParam == "" {
				http.Error(w, "url param required", http.StatusBadRequest)
				return
			}
			delay := uint16(50 + (len(name)*7)%300)
			logAction("delay-test name=%s url=%s -> %dms", name, urlParam, delay)
			writeJSON(w, map[string]uint16{"delay": delay})
			return
		}

		group := rest
		switch r.Method {
		case http.MethodPut:
			var body struct {
				Name string `json:"name"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			mu.Lock()
			now[group] = body.Name
			if t := groupType(group); t == "URLTest" || t == "Fallback" {
				fixed[group] = body.Name
			}
			mu.Unlock()
			logAction("PUT /proxies/%s body={\"name\":%q}", group, body.Name)
			w.WriteHeader(http.StatusNoContent)
		case http.MethodDelete:
			mu.Lock()
			delete(fixed, group)
			delete(now, group)
			mu.Unlock()
			logAction("DELETE /proxies/%s (unpin)", group)
			w.WriteHeader(http.StatusNoContent)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/configs", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			mu.Lock()
			m := mode
			mu.Unlock()
			writeJSON(w, coreConfig{Port: 7890, SocksPort: 7891, MixedPort: 7890, Mode: m, LogLevel: "info"})
		case http.MethodPatch:
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			if m, ok := body["mode"].(string); ok {
				mu.Lock()
				mode = m
				mu.Unlock()
				logAction("PATCH /configs mode=%s", m)
			}
			w.WriteHeader(http.StatusNoContent)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/traffic", func(w http.ResponseWriter, r *http.Request) {
		conn, err := (&websocket.Upgrader{CheckOrigin: func(*http.Request) bool { return true }}).Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()
		up, down := int64(1200), int64(24500)
		for i := 0; ; i++ {
			snap := map[string]int64{"up": up, "down": down, "upTotal": up * int64(i+1), "downTotal": down * int64(i+1)}
			if err := conn.WriteJSON(snap); err != nil {
				return
			}
			up += 37
			down += 111
			time.Sleep(time.Second)
		}
	})

	log.Printf("fake mihomo listening on http://%s", *addr)
	if err := http.ListenAndServe(*addr, mux); err != nil {
		log.Fatal(err)
	}
}

func groupType(name string) string {
	for _, g := range groupDefs {
		if g.Name == name {
			return g.Type
		}
	}
	return ""
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}
