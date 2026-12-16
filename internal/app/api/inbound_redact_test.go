package api

import "testing"

func TestRedactGroupedInboundsRemovesTunnelSecrets(t *testing.T) {
	grouped := map[string][]map[string]any{
		"wireguard": {{
			"tag":  "wg-1",
			"port": 51820,
			"settings": map[string]any{
				"private_key": "secret-a",
				"public_key":  "pub-a",
				"peers":       []any{map[string]any{"preshared_key": "psk-a", "name": "p1"}},
			},
		}},
		"openvpn": {{
			"tag": "ov-1",
			"settings": map[string]any{
				"server_key": "pem", "tls_crypt": "tc", "ca": "ca-pem", "transport": "udp",
			},
		}},
		"l2tp": {{"tag": "l2tp-1", "settings": map[string]any{"ipsec_psk": "x", "dns": "1.1.1.1"}}},
	}
	redacted := redactGroupedInbounds(grouped)
	wg := redacted["wireguard"][0]["settings"].(map[string]any)
	if _, ok := wg["private_key"]; ok {
		t.Fatal("private key must be removed")
	}
	if wg["public_key"] != "pub-a" {
		t.Fatal("public key must stay")
	}
	if peer := wg["peers"].([]any)[0].(map[string]any); peer["preshared_key"] != nil || peer["name"] != "p1" {
		t.Fatalf("peer = %#v", peer)
	}
	ov := redacted["openvpn"][0]["settings"].(map[string]any)
	if ov["server_key"] != nil || ov["tls_crypt"] != nil || ov["transport"] != "udp" || ov["ca"] != "ca-pem" {
		t.Fatalf("openvpn = %#v", ov)
	}
	l2tp := redacted["l2tp"][0]["settings"].(map[string]any)
	if l2tp["ipsec_psk"] != nil || l2tp["dns"] != "1.1.1.1" {
		t.Fatalf("l2tp = %#v", l2tp)
	}
	if grouped["wireguard"][0]["settings"].(map[string]any)["private_key"] != "secret-a" {
		t.Fatal("source data must not be modified")
	}
}
