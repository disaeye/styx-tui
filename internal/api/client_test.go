package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return true }}

func TestClientEndpoints(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/group", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer secret123" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"proxies": []map[string]any{{"name": "Proxy", "type": "Selector", "now": "Node1", "all": []string{"Node1", "Node2"}}}})
	})
	mux.HandleFunc("/proxies", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{"proxies": map[string]any{"Node1": map[string]any{"name": "Node1", "type": "Shadowsocks", "alive": true}}})
	})
	mux.HandleFunc("/proxies/Proxy", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut {
			var body map[string]string
			_ = json.NewDecoder(r.Body).Decode(&body)
			if body["name"] != "Node2" {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if r.Method == http.MethodDelete {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		w.WriteHeader(http.StatusMethodNotAllowed)
	})
	mux.HandleFunc("/proxies/Node1/delay", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("url") == "" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"delay": 42})
	})
	mux.HandleFunc("/configs", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			json.NewEncoder(w).Encode(Config{Mode: "rule", Port: 7890})
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("/version", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(Version{Meta: true, Version: "v1.18.0"})
	})
	server := httptest.NewServer(mux)
	defer server.Close()
	client := NewClient(server.URL, "secret123")
	ctx := context.Background()
	groups, err := client.GetGroups(ctx)
	if err != nil || len(groups) != 1 || groups[0].Name != "Proxy" {
		t.Fatalf("GetGroups: %+v %v", groups, err)
	}
	proxies, err := client.GetProxies(ctx)
	if err != nil || proxies["Node1"].Type != "Shadowsocks" {
		t.Fatalf("GetProxies: %+v %v", proxies, err)
	}
	if err := client.SwitchProxy(ctx, "Proxy", "Node2"); err != nil {
		t.Fatal(err)
	}
	if err := client.ClearFixed(ctx, "Proxy"); err != nil {
		t.Fatal(err)
	}
	if delay, err := client.TestProxyDelay(ctx, "Node1", "http://example", "204", 5000); err != nil || delay != 42 {
		t.Fatalf("delay: %d %v", delay, err)
	}
	if cfg, err := client.GetConfigs(ctx); err != nil || cfg.Mode != "rule" {
		t.Fatalf("config: %+v %v", cfg, err)
	}
	if ver, err := client.GetVersion(ctx); err != nil || ver.Version != "v1.18.0" {
		t.Fatalf("version: %+v %v", ver, err)
	}
}

func TestExpectedQueryOmittedWhenEmpty(t *testing.T) {
	var got urlQuery
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = urlQuery{expected: r.URL.Query().Get("expected"), url: r.URL.Query().Get("url"), timeout: r.URL.Query().Get("timeout")}
		json.NewEncoder(w).Encode(map[string]uint16{"delay": 1})
	}))
	defer server.Close()
	client := NewClient(server.URL, "")
	if _, err := client.TestProxyDelay(context.Background(), "n", "http://x", "", 123); err != nil {
		t.Fatal(err)
	}
	if got.expected != "" || got.url != "http://x" || got.timeout != "123" {
		t.Fatalf("query = %+v", got)
	}
}

type urlQuery struct{ expected, url, timeout string }

func TestUnauthorizedAndNetwork(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusUnauthorized) }))
	_, port := server.URL, server.Listener.Addr()
	_ = port
	client := NewClient(server.URL, "bad")
	_, err := client.GetGroups(context.Background())
	server.Close()
	if !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("want unauthorized, got %v", err)
	}
	_, err = NewClient("http://127.0.0.1:1", "").GetGroups(context.Background())
	if !errors.Is(err, ErrNetwork) {
		t.Fatalf("want network, got %v", err)
	}
}

func TestStreamHub(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/traffic", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer stream-secret" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()
		_ = conn.WriteJSON(TrafficSnapshot{Up: 100, Down: 200})
		_ = conn.WriteJSON(TrafficSnapshot{Up: 300, Down: 400})
		time.Sleep(100 * time.Millisecond)
	})
	server := httptest.NewServer(mux)
	defer server.Close()
	client := NewClient(server.URL, "stream-secret")
	var mu sync.Mutex
	traffic := make([]TrafficUpdateMsg, 0, 2)
	hub := NewStreamHub(client, func(msg tea.Msg) {
		if update, ok := msg.(TrafficUpdateMsg); ok {
			mu.Lock()
			traffic = append(traffic, update)
			mu.Unlock()
		}
	})
	if err := hub.Start(); err != nil {
		t.Fatal(err)
	}
	time.Sleep(200 * time.Millisecond)
	hub.Close()
	mu.Lock()
	defer mu.Unlock()
	if len(traffic) < 2 {
		t.Fatalf("received %d frames", len(traffic))
	}
	if traffic[0].Up != 100 || traffic[1].Down != 400 {
		t.Fatalf("frames %+v", traffic)
	}
}
