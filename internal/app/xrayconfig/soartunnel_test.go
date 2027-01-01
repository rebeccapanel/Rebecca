package xrayconfig

import (
	"crypto/ecdh"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/hex"
	"strings"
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

func TestDNSTunnelMethods(t *testing.T) {
	key := strings.Repeat("ab", 32)
	public := func() string {
		private, _ := hex.DecodeString(key)
		pair, _ := ecdh.X25519().NewPrivateKey(private)
		return hex.EncodeToString(pair.PublicKey().Bytes())
	}()
	tunnel := func(extra map[string]any) map[string]any {
		settings := map[string]any{"domain": "t.example.com", "private_key": key, "public_key": public}
		for name, value := range extra {
			settings[name] = value
		}
		return map[string]any{"tag": "dnstt-1", "protocol": "dnstt", "port": float64(53), "settings": settings}
	}
	users := []any{map[string]any{"username": "alice", "password": "secret"}}
	socks := map[string]any{"tag": "local-socks", "protocol": "socks", "listen": "127.0.0.1", "port": float64(10808), "settings": map[string]any{}}
	validate := func(inbound map[string]any, others ...map[string]any) error {
		all := []any{inbound}
		for _, other := range others {
			all = append(all, other)
		}
		if err := validateAuxiliaryInbound("dnstt-1", "dnstt", inbound); err != nil {
			return err
		}
		return validateDNSTunnelPlacement("node:1", map[string]any{"inbounds": all})
	}
	for name, extra := range map[string]map[string]any{
		"socks5": {"method": "socks5", "users": users},
		"ssh":    {"method": "ssh", "users": users},
		"custom": {"method": "custom", "upstream": "127.0.0.1:22"},
		"xray":   {"method": "xray", "xray_inbound": "local-socks"},
		"legacy": {"upstream_mode": "builtin", "username": "u", "password": "p"},
	} {
		if err := validate(tunnel(extra), socks); err != nil {
			t.Fatal(name, err)
		}
	}
	for name, extra := range map[string]map[string]any{
		"ssh without users": {"method": "ssh"},
		"bad user name":     {"method": "socks5", "users": []any{map[string]any{"username": "Root!", "password": "p"}}},
		"duplicate user":    {"method": "ssh", "users": []any{map[string]any{"username": "a", "password": "p"}, map[string]any{"username": "a", "password": "q"}}},
		"custom no address": {"method": "custom"},
		"xray unnamed":      {"method": "xray"},
		"xray missing":      {"method": "xray", "xray_inbound": "nope"},
	} {
		if err := validate(tunnel(extra), socks); err == nil {
			t.Fatal(name, "accepted")
		}
	}
	resolved := ResolveDNSTunnelXray("dnstt", map[string]any{"method": "xray", "xray_inbound": "local-socks"}, []map[string]any{socks})
	if resolved["upstream"] != "127.0.0.1:10808" {
		t.Fatal(resolved)
	}
	master := ResolveDNSTunnelXray("masterdns", map[string]any{"method": "xray", "xray_inbound": "local-socks"}, []map[string]any{socks})
	if master["external_socks5"] != true || master["forward_port"] != 10808 {
		t.Fatal(master)
	}
}
