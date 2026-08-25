package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/websocket"
)

var (
	ErrUnauthorized = errors.New("unauthorized")
	ErrNetwork      = errors.New("network error")
	ErrNotFound     = errors.New("not found")
)

type API interface {
	GetGroups(ctx context.Context) ([]Proxy, error)
	GetProxies(ctx context.Context) (map[string]Proxy, error)
	SwitchProxy(ctx context.Context, group, node string) error
	ClearFixed(ctx context.Context, group string) error
	TestProxyDelay(ctx context.Context, name, targetURL, expected string, timeoutMS int) (uint16, error)
	GetConfigs(ctx context.Context) (*Config, error)
	PatchConfigs(ctx context.Context, patch map[string]any) error
	ReloadConfigs(ctx context.Context) error
	GetProxyProviders(ctx context.Context) (map[string]Provider, error)
	UpdateProxyProvider(ctx context.Context, name string) error
	GetVersion(ctx context.Context) (*Version, error)
	CloseConnection(ctx context.Context, id string) error
	CloseAllConnections(ctx context.Context) error
	StreamTraffic(ctx context.Context) (<-chan TrafficSnapshot, error)
	StreamConnections(ctx context.Context) (<-chan ConnectionsSnapshot, error)
	StreamLogs(ctx context.Context) (<-chan LogEntry, error)
}
type Client struct {
	baseURL string
	secret  string
	http    *http.Client
}

func NewClient(baseURL, secret string) *Client {
	trimmed := strings.TrimRight(baseURL, "/")
	if !strings.HasPrefix(trimmed, "http://") && !strings.HasPrefix(trimmed, "https://") {
		trimmed = "http://" + trimmed
	}
	return &Client{
		baseURL: trimmed,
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

func (c *Client) newRequest(ctx context.Context, method, path string, body any) (*http.Request, error) {
	var bodyReader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(data)
	}

	reqURL := c.baseURL + path
	req, err := http.NewRequestWithContext(ctx, method, reqURL, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrNetwork, err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.secret != "" {
		req.Header.Set("Authorization", "Bearer "+c.secret)
	}
	return req, nil
}

func (c *Client) do(req *http.Request) (*http.Response, error) {
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrNetwork, err)
	}
	if resp.StatusCode == http.StatusUnauthorized {
		resp.Body.Close()
		return nil, ErrUnauthorized
	}
	if resp.StatusCode == http.StatusNotFound {
		resp.Body.Close()
		return nil, ErrNotFound
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		return nil, fmt.Errorf("%w: status %d: %s", ErrNetwork, resp.StatusCode, string(body))
	}
	return resp, nil
}

func (c *Client) GetGroups(ctx context.Context) ([]Proxy, error) {
	req, err := c.newRequest(ctx, http.MethodGet, "/group", nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var result struct {
		Proxies []Proxy `json:"proxies"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode /group response: %w", err)
	}
	return result.Proxies, nil
}

func (c *Client) GetProxies(ctx context.Context) (map[string]Proxy, error) {
	req, err := c.newRequest(ctx, http.MethodGet, "/proxies", nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var result struct {
		Proxies map[string]Proxy `json:"proxies"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode /proxies response: %w", err)
	}
	return result.Proxies, nil
}

func (c *Client) SwitchProxy(ctx context.Context, group, node string) error {
	path := "/proxies/" + url.PathEscape(group)
	req, err := c.newRequest(ctx, http.MethodPut, path, map[string]string{"name": node})
	if err != nil {
		return err
	}
	resp, err := c.do(req)
	if err != nil {
		return err
	}
	resp.Body.Close()
	return nil
}

func (c *Client) ClearFixed(ctx context.Context, group string) error {
	path := "/proxies/" + url.PathEscape(group)
	req, err := c.newRequest(ctx, http.MethodDelete, path, nil)
	if err != nil {
		return err
	}
	resp, err := c.do(req)
	if err != nil {
		return err
	}
	resp.Body.Close()
	return nil
}

func (c *Client) TestProxyDelay(ctx context.Context, name, targetURL, expected string, timeoutMS int) (uint16, error) {
	params := url.Values{}
	if targetURL != "" {
		params.Set("url", targetURL)
	}
	if expected != "" {
		params.Set("expected", expected)
	}
	if timeoutMS > 0 {
		params.Set("timeout", strconv.Itoa(timeoutMS))
	}
	path := "/proxies/" + url.PathEscape(name) + "/delay"
	if query := params.Encode(); query != "" {
		path += "?" + query
	}
	req, err := c.newRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return 0, err
	}
	resp, err := c.do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	var result struct {
		Delay uint16 `json:"delay"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return 0, fmt.Errorf("failed to decode delay response: %w", err)
	}
	return result.Delay, nil
}

func (c *Client) GetConfigs(ctx context.Context) (*Config, error) {
	req, err := c.newRequest(ctx, http.MethodGet, "/configs", nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var cfg Config
	if err := json.NewDecoder(resp.Body).Decode(&cfg); err != nil {
		return nil, fmt.Errorf("failed to decode /configs response: %w", err)
	}
	return &cfg, nil
}

func (c *Client) PatchConfigs(ctx context.Context, patch map[string]any) error {
	req, err := c.newRequest(ctx, http.MethodPatch, "/configs", patch)
	if err != nil {
		return err
	}
	resp, err := c.do(req)
	if err != nil {
		return err
	}
	resp.Body.Close()
	return nil
}

func (c *Client) ReloadConfigs(ctx context.Context) error {
	req, err := c.newRequest(ctx, http.MethodPut, "/configs?force=true", map[string]string{"path": "", "payload": ""})
	if err != nil {
		return err
	}
	resp, err := c.do(req)
	if err != nil {
		return err
	}
	resp.Body.Close()
	return nil
}

func (c *Client) GetProxyProviders(ctx context.Context) (map[string]Provider, error) {
	req, err := c.newRequest(ctx, http.MethodGet, "/providers/proxies", nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var result struct {
		Providers map[string]Provider `json:"providers"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode /providers/proxies response: %w", err)
	}
	return result.Providers, nil
}

func (c *Client) UpdateProxyProvider(ctx context.Context, name string) error {
	path := "/providers/proxies/" + url.PathEscape(name)
	req, err := c.newRequest(ctx, http.MethodPut, path, nil)
	if err != nil {
		return err
	}
	resp, err := c.do(req)
	if err != nil {
		return err
	}
	resp.Body.Close()
	return nil
}

func (c *Client) GetVersion(ctx context.Context) (*Version, error) {
	req, err := c.newRequest(ctx, http.MethodGet, "/version", nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var version Version
	if err := json.NewDecoder(resp.Body).Decode(&version); err != nil {
		return nil, fmt.Errorf("failed to decode /version response: %w", err)
	}
	return &version, nil
}

func (c *Client) CloseConnection(ctx context.Context, id string) error {
	path := "/connections/" + url.PathEscape(id)
	req, err := c.newRequest(ctx, http.MethodDelete, path, nil)
	if err != nil {
		return err
	}
	resp, err := c.do(req)
	if err != nil {
		return err
	}
	resp.Body.Close()
	return nil
}

func (c *Client) CloseAllConnections(ctx context.Context) error {
	req, err := c.newRequest(ctx, http.MethodDelete, "/connections", nil)
	if err != nil {
		return err
	}
	resp, err := c.do(req)
	if err != nil {
		return err
	}
	resp.Body.Close()
	return nil
}

func (c *Client) dialWebSocket(ctx context.Context, path string) (*websocket.Conn, error) {
	wsURL := c.baseURL + path
	if strings.HasPrefix(wsURL, "http://") {
		wsURL = "ws://" + strings.TrimPrefix(wsURL, "http://")
	} else if strings.HasPrefix(wsURL, "https://") {
		wsURL = "wss://" + strings.TrimPrefix(wsURL, "https://")
	}

	header := make(http.Header)
	if c.secret != "" {
		header.Set("Authorization", "Bearer "+c.secret)
	}
	dialer := websocket.Dialer{HandshakeTimeout: 5 * time.Second}
	conn, resp, err := dialer.DialContext(ctx, wsURL, header)
	if err != nil {
		if resp != nil && resp.StatusCode == http.StatusUnauthorized {
			return nil, ErrUnauthorized
		}
		return nil, fmt.Errorf("%w: %v", ErrNetwork, err)
	}
	return conn, nil
}

func closeWebSocketOnCancel(ctx context.Context, conn *websocket.Conn) func() {
	done := make(chan struct{})
	go func() {
		select {
		case <-ctx.Done():
			_ = conn.Close()
		case <-done:
		}
	}()
	return func() { close(done) }
}

func (c *Client) StreamTraffic(ctx context.Context) (<-chan TrafficSnapshot, error) {
	conn, err := c.dialWebSocket(ctx, "/traffic")
	if err != nil {
		return nil, err
	}
	ch := make(chan TrafficSnapshot, 16)
	go func() {
		stopWatcher := closeWebSocketOnCancel(ctx, conn)
		defer stopWatcher()
		defer close(ch)
		defer conn.Close()
		for {
			var snapshot TrafficSnapshot
			if err := conn.ReadJSON(&snapshot); err != nil {
				return
			}
			select {
			case ch <- snapshot:
			case <-ctx.Done():
				return
			}
		}
	}()
	return ch, nil
}

func (c *Client) StreamConnections(ctx context.Context) (<-chan ConnectionsSnapshot, error) {
	conn, err := c.dialWebSocket(ctx, "/connections")
	if err != nil {
		return nil, err
	}
	ch := make(chan ConnectionsSnapshot, 16)
	go func() {
		stopWatcher := closeWebSocketOnCancel(ctx, conn)
		defer stopWatcher()
		defer close(ch)
		defer conn.Close()
		for {
			var snapshot ConnectionsSnapshot
			if err := conn.ReadJSON(&snapshot); err != nil {
				return
			}
			select {
			case ch <- snapshot:
			case <-ctx.Done():
				return
			}
		}
	}()
	return ch, nil
}

func (c *Client) StreamLogs(ctx context.Context) (<-chan LogEntry, error) {
	conn, err := c.dialWebSocket(ctx, "/logs?format=structured")
	if err != nil {
		return nil, err
	}
	ch := make(chan LogEntry, 64)
	go func() {
		stopWatcher := closeWebSocketOnCancel(ctx, conn)
		defer stopWatcher()
		defer close(ch)
		defer conn.Close()
		for {
			var entry LogEntry
			if err := conn.ReadJSON(&entry); err != nil {
				return
			}
			select {
			case ch <- entry:
			case <-ctx.Done():
				return
			}
		}
	}()
	return ch, nil
}
