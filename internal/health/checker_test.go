package health

import (
	"context"
	"sync"
	"testing"

	"github.com/styx-tui/styx/internal/api"
)

type mockAPI struct {
	api.API // embed interface for unimplemented methods
}

func (m *mockAPI) TestProxyDelay(ctx context.Context, name, targetURL, expected string, timeoutMS int) (uint16, error) {
	switch name {
	case "node1":
		return 50, nil
	case "node2":
		return 200, nil
	default:
		return 0, nil
	}
}

func TestCheckStreamsResults(t *testing.T) {
	targets := []Target{
		{Name: "Target1", URL: "http://example.com", Expected: "200"},
		{Name: "Target2", URL: "http://example.com/2", Expected: "403"},
	}
	nodes := []string{"node1", "node2"}

	var mu sync.Mutex
	var results []Result

	Check(context.Background(), targets, nodes, &mockAPI{}, 1000, 2, func(r Result) {
		mu.Lock()
		results = append(results, r)
		mu.Unlock()
	})

	if len(results) != 4 {
		t.Fatalf("expected 4 results (2 targets x 2 nodes), got %d", len(results))
	}

	found := map[string]uint16{}
	for _, r := range results {
		found[r.Target+"/"+r.Node] = r.DelayMS
	}
	if d := found["Target1/node1"]; d != 50 {
		t.Errorf("Target1/node1 delay = %d, want 50", d)
	}
	if d := found["Target2/node2"]; d != 200 {
		t.Errorf("Target2/node2 delay = %d, want 200", d)
	}
}

func TestMatchesExpected(t *testing.T) {
	tests := []struct {
		status  int
		pattern string
		want    bool
	}{
		{200, "", true},
		{301, "", true},
		{404, "404", true},
		{404, "403", false},
		{204, "200-299", true},
		{304, "200-299", false},
		{200, "200/204", true},
		{204, "200/204", true},
		{301, "200/204", false},
		{403, "200-299/403", true},
		{500, "200-299/403", false},
	}
	for _, tt := range tests {
		if got := matchesExpected(tt.status, tt.pattern); got != tt.want {
			t.Errorf("matchesExpected(%d, %q) = %v, want %v", tt.status, tt.pattern, got, tt.want)
		}
	}
}
