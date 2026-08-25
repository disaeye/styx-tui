package api

import (
	"encoding/json"
	"testing"
)

func TestProxyUnmarshalExtraProbeObject(t *testing.T) {
	var proxy Proxy
	err := json.Unmarshal([]byte(`{
		"name":"group",
		"type":"URLTest",
		"all":["node"],
		"extra":{"http://www.gstatic.com/generate_204":{"alive":true,"history":[{"time":"now","delay":84}]}}
	}`), &proxy)
	if err != nil {
		t.Fatal(err)
	}
	entries := proxy.Extra["http://www.gstatic.com/generate_204"]
	if len(entries) != 1 || entries[0].Delay != 84 {
		t.Fatalf("extra history = %+v", entries)
	}
}

func TestProxyUnmarshalLegacyExtraArray(t *testing.T) {
	var proxy Proxy
	err := json.Unmarshal([]byte(`{"name":"node","extra":{"probe":[{"time":"now","delay":42}]}}`), &proxy)
	if err != nil {
		t.Fatal(err)
	}
	if got := proxy.Extra["probe"][0].Delay; got != 42 {
		t.Fatalf("legacy extra delay = %d", got)
	}
}
