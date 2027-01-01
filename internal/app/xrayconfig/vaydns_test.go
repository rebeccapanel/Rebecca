package xrayconfig

import (
	"crypto/ecdh"
	"crypto/rand"
	"encoding/hex"
	"testing"
)

func TestVayDNSRules(t *testing.T) {
	key, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	settings := map[string]any{
		"domain": "t.example.com", "private_key": hex.EncodeToString(key.Bytes()), "public_key": hex.EncodeToString(key.PublicKey().Bytes()),
		"username": "u", "password": "p", "extra_options": "queue-size = 1024",
	}
	inbound := map[string]any{"tag": "vay", "protocol": "vaydns", "port": 53, "settings": settings}
	if err := validateExecutableInbound(inbound); err != nil {
		t.Fatal(err)
	}
	if InboundSupportsHosts("vaydns") {
		t.Fatal("vaydns must not get hosts")
	}
	if err := validateDNSTunnelTargets(inbound, []string{MasterTargetID}); err == nil {
		t.Fatal("default target accepted")
	}
	other := map[string]any{"protocol": "masterdns", "settings": map[string]any{"domain": "T.example.com."}}
	if err := validateDNSTunnelPlacement("node:1", map[string]any{"inbounds": []any{inbound, other}}); err == nil {
		t.Fatal("two DNS tunnels accepted on one domain")
	}
	settings["upstream_mode"], settings["upstream"] = "custom", "127.0.0.1:1080"
	delete(settings, "password")
	if err := validateExecutableInbound(inbound); err != nil {
		t.Fatal(err)
	}
	for name, value := range map[string]string{"upstream": "nowhere", "public_key": "00", "extra_options": "upstream = x", "fallback": "127.0.0.1:53"} {
		previous := settings[name]
		settings[name] = value
		if err := validateExecutableInbound(inbound); err == nil {
			t.Fatalf("bad %s accepted", name)
		}
		settings[name] = previous
	}
	settings["upstream_mode"], settings["upstream"], settings["extra_options"] = "custom", "127.0.0.1:1080", ""
	inbound["protocol"] = "dnstt"
	if err := validateExecutableInbound(inbound); err != nil {
		t.Fatal(err)
	}
	settings["domain"] = "a.example.com,b.example.com"
	if err := validateExecutableInbound(inbound); err == nil {
		t.Fatal("dnstt accepted two domains")
	}
	if InboundSupportsHosts("dnstt") || !isDNSTunnelProtocol("dnstt") {
		t.Fatal("dnstt must be a hostless DNS tunnel")
	}
}
