package abuseblock

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestDefaultsAreValid(t *testing.T) {
	defaults := Defaults()
	normalized, err := Normalize(defaults)
	if err != nil {
		t.Fatal(err)
	}
	if len(normalized.IPs) != len(defaults.IPs) || len(normalized.Domains) != len(defaults.Domains) {
		t.Fatalf("defaults changed: %v", normalized)
	}
}

func TestNormalizeRejectsUnsafeEntries(t *testing.T) {
	for _, value := range []string{"0.0.0.0/0", "::/0", "127.0.0.1", "::1", "::ffff:0:0/96", "geoip:ir", "10.0.0.0/33"} {
		if _, err := Normalize(Settings{IPs: []string{value}}); err == nil {
			t.Fatalf("%s was accepted", value)
		}
	}
	result, err := Normalize(Settings{IPs: []string{" 25.1.2.3/8 ", "25.0.0.0/8", "1.1.1.1"}, Domains: []string{"Example.COM."}})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(result.IPs, ",") != "25.0.0.0/8,1.1.1.1/32" || strings.Join(result.Domains, ",") != "example.com" {
		t.Fatalf("unexpected result: %v", result)
	}
}

func TestApplyPrependsBlockRules(t *testing.T) {
	config := map[string]any{
		"outbounds": []any{map[string]any{"protocol": "freedom", "tag": "DIRECT"}},
		"routing":   map[string]any{"rules": []any{map[string]any{"outboundTag": "DIRECT"}}},
	}
	Apply(config, Settings{IPs: []string{"25.0.0.0/8"}})
	if len(anyList(config["outbounds"])) != 1 {
		t.Fatal("disabled settings changed the config")
	}
	Apply(config, Settings{Enabled: true, IPs: []string{"25.0.0.0/8"}, Domains: []string{"appclick.co"}})
	encoded, err := json.Marshal(config)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"outbounds":[{"protocol":"freedom","tag":"DIRECT"},{"protocol":"blackhole","tag":"RB_ABUSE_BLOCK"}],"routing":{"rules":[{"ip":["25.0.0.0/8"],"outboundTag":"RB_ABUSE_BLOCK","type":"field"},{"domain":["domain:appclick.co"],"outboundTag":"RB_ABUSE_BLOCK","type":"field"},{"outboundTag":"DIRECT"}]}}`
	if string(encoded) != want {
		t.Fatalf("got %s", encoded)
	}
}
