package tui

import (
	"context"
	"os"
	"testing"

	"github.com/styx-tui/styx/internal/api"
)

func TestLiveMihomoGroupsDecodeWhenConfigured(t *testing.T) {
	baseURL := os.Getenv("STYX_LIVE_API")
	if baseURL == "" {
		t.Skip("set STYX_LIVE_API to exercise a live Mihomo API")
	}
	client := api.NewClient(baseURL, os.Getenv("STYX_LIVE_SECRET"))
	groups, err := client.GetGroups(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	proxies, err := client.GetProxies(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(groups) == 0 {
		t.Fatal("live group response produced no groups")
	}
	if len(proxies) == 0 {
		t.Fatal("live proxy response produced no nodes")
	}
}
