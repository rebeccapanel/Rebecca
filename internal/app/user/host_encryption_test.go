package user

import (
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"
)

func TestHostEncryptionOverridesVMessSecurity(t *testing.T) {
	inbound := ResolvedInbound{"protocol": "vmess", "port": 443, "tls": "none", "network": "tcp"}
	_, address, effective, ok := effectiveInboundForHost("alice", nil, inbound, Host{ID: 1, Address: "edge.example.com", HostEncryption: " chacha20-poly1305 "})
	if !ok || effective["vmess_security"] != "chacha20-poly1305" {
		t.Fatalf("host vmess security override was lost: %#v", effective)
	}
	link := vmessShareLink("r", address, "", effective, map[string]any{"id": "11111111-2222-3333-4444-555555555555"})
	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(link, "vmess://"))
	if err != nil {
		t.Fatal(err)
	}
	var payload map[string]any
	if err := json.Unmarshal(raw, &payload); err != nil {
		t.Fatal(err)
	}
	if payload["scy"] != "chacha20-poly1305" {
		t.Fatalf("expected scy=chacha20-poly1305, got %#v", payload["scy"])
	}

	_, _, inherited, _ := effectiveInboundForHost("alice", nil, inbound, Host{ID: 2, Address: "edge.example.com"})
	if _, exists := inherited["vmess_security"]; exists {
		t.Fatalf("empty host value must not set vmess security: %#v", inherited)
	}
}

func TestHostEncryptionCannotOverrideShadowsocksMethod(t *testing.T) {
	inboundSettings := map[string]any{"method": "aes-128-gcm", "network": "tcp,udp"}
	inbound := ResolvedInbound{"protocol": "shadowsocks", "port": 8388, "network": "tcp", "settings": inboundSettings}
	_, address, effective, ok := effectiveInboundForHost("alice", nil, inbound, Host{ID: 1, Address: "edge.example.com", HostEncryption: "chacha20-ietf-poly1305"})
	if !ok {
		t.Fatal("host was skipped")
	}
	if inboundSettings["method"] != "aes-128-gcm" {
		t.Fatalf("host override must not mutate the shared inbound settings: %#v", inboundSettings)
	}
	link := shadowsocksShareLink("r", address, effective, map[string]any{"password": "secret"})
	userInfo := strings.TrimPrefix(strings.SplitN(link, "@", 2)[0], "ss://")
	raw, err := base64.RawURLEncoding.DecodeString(userInfo)
	if err != nil {
		t.Fatalf("decode %q: %v", link, err)
	}
	if string(raw) != "aes-128-gcm:secret" {
		t.Fatalf("expected inbound method in link, got %q", raw)
	}
}

func TestHostEncryptionOverridesShadowsocksMethod(t *testing.T) {
	inboundSettings := map[string]any{"method": "aes-128-gcm", "network": "tcp,udp"}
	inbound := ResolvedInbound{"protocol": "shadowsocks", "port": 8388, "network": "tcp", "settings": inboundSettings}
	_, address, effective, ok := effectiveInboundForHost("alice", nil, inbound, Host{ID: 1, Address: "edge.example.com", HostEncryption: "aes-256-gcm", ClientSettings: map[string]any{"clientEncryption": "chacha20-ietf-poly1305"}})
	if !ok {
		t.Fatal("host was skipped")
	}
	if inboundSettings["method"] != "aes-128-gcm" {
		t.Fatalf("host override must not mutate the shared inbound settings: %#v", inboundSettings)
	}
	link := shadowsocksShareLink("r", address, effective, map[string]any{"password": "secret"})
	userInfo := strings.TrimPrefix(strings.SplitN(link, "@", 2)[0], "ss://")
	raw, err := base64.RawURLEncoding.DecodeString(userInfo)
	if err != nil {
		t.Fatalf("decode %q: %v", link, err)
	}
	if string(raw) != "chacha20-ietf-poly1305:secret" {
		t.Fatalf("expected host method in link, got %q", raw)
	}
}

func TestHostEncryptionIgnoredForTrojan(t *testing.T) {
	_, _, effective, _ := effectiveInboundForHost("alice", nil, ResolvedInbound{"protocol": "trojan", "port": 443}, Host{ID: 1, Address: "edge.example.com", HostEncryption: "aes-128-gcm"})
	for _, key := range []string{"encryption", "vmess_security", "settings"} {
		if _, exists := effective[key]; exists {
			t.Fatalf("host encryption must not leak into trojan as %q: %#v", key, effective)
		}
	}
}

func TestHostEncryptionValidationAndInheritance(t *testing.T) {
	key := base64.RawURLEncoding.EncodeToString(make([]byte, 32))
	inherited := "mlkem768x25519plus.native.1rtt." + key
	inbound := ResolvedInbound{"protocol": "vless", "network": "tcp", "tls": "tls", "encrypted": true, "encryption": inherited}
	for _, value := range []string{"", "none", "mlkem768x25519plus.native.0rtt." + key, "mlkem768x25519plus.random.1rtt.100-111-1111." + key} {
		host := Host{Address: "edge.example.com", ClientSettings: map[string]any{"clientEncryption": value}}
		if err := ValidateHostForInbound(inbound, host); err != nil {
			t.Fatal(err)
		}
		_, _, effective, _ := effectiveInboundForHost("", nil, inbound, host)
		want := value
		if value == "" || value == "none" {
			want = inherited
		}
		if effective["encryption"] != want || inbound["encryption"] != inherited {
			t.Fatalf("unexpected encryption for %q: %v", value, effective["encryption"])
		}
	}
	for _, value := range []string{"mlkem768x25519plus.native.600s." + key, "mlkem768x25519plus.native.1rtt.bad", "mlkem768x25519plus.unknown.0rtt." + key, "aes-128-gcm"} {
		host := Host{Address: "edge.example.com", ClientSettings: map[string]any{"clientEncryption": value}}
		if ValidateHostForInbound(inbound, host) == nil {
			t.Fatalf("accepted invalid encryption %q", value)
		}
		_, _, effective, _ := effectiveInboundForHost("", nil, inbound, host)
		if effective["encryption"] != inherited {
			t.Fatal("invalid client override replaced inbound encryption")
		}
	}
}

func TestHostShadowsocksMethodValidation(t *testing.T) {
	const ss2022 = "2022-blake3-aes-128-gcm"
	for _, tc := range []struct {
		method, override string
		valid            bool
	}{
		{"aes-128-gcm", "aes-256-gcm", true},
		{"aes-128-gcm", "invalid", false},
		{"aes-128-gcm", ss2022, false},
		{ss2022, "", true},
		{ss2022, ss2022, true},
		{ss2022, "aes-128-gcm", false},
		{ss2022, "2022-blake3-aes-256-gcm", false},
	} {
		inbound := ResolvedInbound{"protocol": "shadowsocks", "network": "tcp", "settings": map[string]any{"method": tc.method}}
		err := ValidateHostForInbound(inbound, Host{ClientSettings: map[string]any{"clientEncryption": tc.override}})
		if (err == nil) != tc.valid {
			t.Errorf("%v: %v", tc, err)
		}
	}
}

func TestLegacyVLESSEncryptionIsNotAnOptIn(t *testing.T) {
	const legacy = "mlkem768x25519plus.native.0rtt.AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
	const override = "mlkem768x25519plus.native.1rtt.AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
	host := Host{Address: "edge.example.com", HostEncryption: legacy}
	for _, tc := range []struct {
		inbound ResolvedInbound
		want    string
	}{
		{ResolvedInbound{"protocol": "vless", "encrypted": false, "encryption": "none"}, "none"},
		{ResolvedInbound{"protocol": "vless", "encrypted": true, "encryption": "from-inbound"}, "from-inbound"},
		{ResolvedInbound{"protocol": "vless"}, legacy}, // Preserve the original unresolved-inbound fallback.
	} {
		for _, optIn := range []bool{false, true, false} {
			host.ClientSettings = map[string]any{"sockopt": map[string]any{"tcpFastOpen": false}}
			want := tc.want
			if optIn {
				host.ClientSettings["clientEncryption"] = override
				want = override
			}
			_, _, effective, _ := effectiveInboundForHost("", nil, tc.inbound, host)
			if effective["encryption"] != want {
				t.Fatalf("optIn=%v got %v want %v", optIn, effective["encryption"], want)
			}
		}
	}
}

func TestVMessEncryptionPrecedence(t *testing.T) {
	inbound := ResolvedInbound{"protocol": "vmess", "network": "tcp"}
	host := Host{Address: "edge.example.com", HostEncryption: "aes-128-gcm", ClientSettings: map[string]any{"vmessSecurity": "chacha20-poly1305"}}
	_, _, effective, _ := effectiveInboundForHost("", nil, inbound, host)
	if effective["vmess_security"] != "chacha20-poly1305" {
		t.Fatal("VMess client setting must take precedence")
	}
	host.ClientSettings["clientEncryption"] = "aes-256-gcm"
	if ValidateHostForInbound(inbound, host) == nil {
		t.Fatal("clientEncryption should not apply to VMess")
	}
}
