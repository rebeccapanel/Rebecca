package xrayconfig

import (
	"crypto/ed25519"
	"encoding/base64"
	"testing"
)

func TestSharedPortDNSTunnels(t *testing.T) {
	seed := make([]byte, ed25519.SeedSize)
	public := base64.StdEncoding.EncodeToString(ed25519.NewKeyFromSeed(seed).Public().(ed25519.PublicKey))
	inbound := func(tag, protocol string, settings map[string]any) map[string]any {
		return map[string]any{"tag": tag, "protocol": protocol, "port": 53, "settings": settings}
	}
	soar := inbound("soar", SoarProtocol, map[string]any{"domain": "example.com", "private_key": base64.StdEncoding.EncodeToString(seed), "public_key": public})
	cotten := inbound("cotten", CottenDNSProtocol, map[string]any{"domain": "cot.example.com", "encryption_method": 5, "encryption_key": "0123456789abcdef0123456789abcdef", "max_sessions": 2048, "zone_ns": []any{"ns.example.com"}})
	slip := inbound("slip", SlipstreamProtocol, map[string]any{"domain": "s.example.com", "username": "u", "password": "p"})
	for _, item := range []map[string]any{soar, cotten, slip} {
		if err := validateExecutableInbound(item); err != nil {
			t.Fatal(err)
		}
		if InboundSupportsHosts(item["protocol"].(string)) {
			t.Fatal(item["protocol"], "must not get hosts")
		}
	}
	config := map[string]any{"inbounds": []any{soar, cotten}}
	if err := validateDNSTunnelPlacement("node:1", config); err != nil {
		t.Fatal(err)
	}
	if err := validatePortAvailable(config, slip, ""); err != nil {
		t.Fatal(err)
	}
	if err := validatePortAvailable(config, map[string]any{"protocol": "vless", "port": 53}, ""); err == nil {
		t.Fatal("a proxy inbound shared port 53 with DNS tunnels")
	}
	slip["settings"].(map[string]any)["certificate"] = "x"
	soar["settings"].(map[string]any)["public_key"] = "AAAA"
	for _, item := range []map[string]any{soar, slip} {
		if err := validateExecutableInbound(item); err == nil {
			t.Fatal(item["protocol"], "accepted bad keys")
		}
	}
}
