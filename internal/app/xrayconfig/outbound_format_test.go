package xrayconfig

import (
	"encoding/json"
	"strings"
	"testing"
)

func formatPayload(t *testing.T, raw string) map[string]any {
	t.Helper()
	var payload map[string]any
	if err := json.Unmarshal([]byte(raw), &payload); err != nil {
		t.Fatal(err)
	}
	return payload
}

func firstOutbound(t *testing.T, payload map[string]any, version string) (string, string) {
	t.Helper()
	result, warning := NormalizePayloadForXrayVersion(payload, version)
	encoded, err := json.Marshal(listOfMaps(result["outbounds"])[0])
	if err != nil {
		t.Fatal(err)
	}
	return string(encoded), warning
}

func TestOutboundFormatFollowsNodeCoreVersion(t *testing.T) {
	cases := map[string]string{
		"vless":       `{"vnext":[{"address":"10.0.0.1","port":443,"users":[{"id":"u","flow":"xtls-rprx-vision","encryption":"none"}]}]}`,
		"vmess":       `{"vnext":[{"address":"10.0.0.1","port":443,"users":[{"id":"u","security":"auto"}]}]}`,
		"trojan":      `{"servers":[{"address":"10.0.0.1","port":443,"password":"p"}]}`,
		"shadowsocks": `{"servers":[{"address":"10.0.0.1","port":443,"method":"aes-128-gcm","password":"p"}]}`,
		"socks":       `{"servers":[{"address":"127.0.0.1","port":9050,"users":[{"user":"a","pass":"b"}]}]}`,
		"http":        `{"servers":[{"address":"10.0.0.1","port":8080}]}`,
	}
	for protocol, settings := range cases {
		payload := formatPayload(t, `{"outbounds":[{"tag":"o","protocol":"`+protocol+`","settings":`+settings+`}]}`)
		for _, version := range []string{"", "26.5.9", "26.11.9"} {
			got, _ := firstOutbound(t, payload, version)
			if !strings.Contains(got, `"vnext"`) && !strings.Contains(got, `"servers"`) {
				t.Errorf("%s on %q lost the nested format: %s", protocol, version, got)
			}
		}
		got, _ := firstOutbound(t, payload, "26.12.22")
		if strings.Contains(got, `"vnext"`) || strings.Contains(got, `"servers"`) || strings.Contains(got, `"users"`) || !strings.Contains(got, `"address"`) {
			t.Errorf("%s was not flattened: %s", protocol, got)
		}
		if protocol == "socks" && (!strings.Contains(got, `"user":"a"`) || !strings.Contains(got, `"pass":"b"`)) {
			t.Errorf("socks credentials were lost: %s", got)
		}
	}
}

func TestOutboundMuxFollowsNodeCoreVersion(t *testing.T) {
	legacy := formatPayload(t, `{"outbounds":[{"tag":"o","protocol":"vmess","mux":{"enabled":true,"concurrency":16,"xudpConcurrency":4,"xudpProxyUDP443":"skip"},"settings":{"vnext":[{"address":"10.0.0.1","port":1,"users":[{"id":"u"}]}]}}]}`)
	got, _ := firstOutbound(t, legacy, "26.12.22")
	if strings.Contains(got, `"mux"`) || !strings.Contains(got, `"maxInnerConns":16`) || !strings.Contains(got, `"xudpMaxInnerConns":4`) || !strings.Contains(got, `"xudpProxyUDP443":"skip"`) {
		t.Errorf("mux was not moved to multiplex: %s", got)
	}

	modern := formatPayload(t, `{"outbounds":[{"tag":"o","protocol":"vless","settings":{"address":"10.0.0.1","port":1,"id":"u","multiplex":{"maxInnerConns":8}}}]}`)
	got, _ = firstOutbound(t, modern, "26.11.9")
	if strings.Contains(got, `"multiplex"`) || !strings.Contains(got, `"concurrency":8`) || !strings.Contains(got, `"enabled":true`) {
		t.Errorf("multiplex was not moved to mux: %s", got)
	}

	trojan := formatPayload(t, `{"outbounds":[{"tag":"o","protocol":"trojan","mux":{"enabled":true},"settings":{"servers":[{"address":"10.0.0.1","port":1,"password":"p"}]}}]}`)
	got, warning := firstOutbound(t, trojan, "26.12.22")
	if strings.Contains(got, `"mux"`) || !strings.Contains(warning, "multiplex only on VLESS and VMess") {
		t.Errorf("trojan mux: %s %q", got, warning)
	}
}

func TestPortableClientOutbound(t *testing.T) {
	secured := formatPayload(t, `{"protocol":"vless","mux":{"enabled":true,"concurrency":8},"streamSettings":{"security":"tls"},"settings":{"vnext":[{"address":"example.com","port":443,"users":[{"id":"u","encryption":"none"}]}]}}`)
	PortableClientOutbound(secured)
	settings := mapValue(secured["settings"])
	if settings["address"] != "example.com" || settings["id"] != "u" || settings["vnext"] != nil || settings["multiplex"] == nil || secured["mux"] == nil {
		t.Fatalf("secured outbound: %#v", secured)
	}

	plain := formatPayload(t, `{"protocol":"vless","settings":{"vnext":[{"address":"example.com","port":80,"users":[{"id":"u","encryption":"none"}]}]}}`)
	PortableClientOutbound(plain)
	if mapValue(plain["settings"])["vnext"] == nil {
		t.Fatalf("unprotected public outbound must keep its format: %#v", plain)
	}
}

func TestFlatEndpointsOnLegacyCores(t *testing.T) {
	for _, p := range []string{"vless", "vmess", "http", "socks", "trojan", "shadowsocks"} {
		t.Run(p, func(t *testing.T) {
			raw := "[" + `{"protocol":"` + p + `","settings":{"address":"localhost","port":443,"level":2,"email":"a@b","user":"u","pass":"p","id":"u","password":"p","headers":{"X":"1"}}}` + "]"
			old := AdaptOutboundsJSON(raw, "25.8.29")
			if !strings.Contains(old, "\""+nestedOutboundKey(p)+"\"") {
				t.Fatal(old)
			}
			restored := AdaptOutboundsJSON(old, "26.12.22")
			for _, field := range []string{`"address":"localhost"`, `"port":443`, `"email":"a@b"`, `"level":2`, `"headers":{"X":"1"}`} {
				if !strings.Contains(restored, field) {
					t.Fatal(restored)
				}
			}
			if strings.Contains(AdaptOutboundsJSON(raw, "25.10.15"), "\""+nestedOutboundKey(p)+"\"") {
				t.Fatal("unnecessary downgrade")
			}
		})
	}
}
func TestOutboundVersionIsolation(t *testing.T) {
	payload := formatPayload(t, `{"outbounds":[{"protocol":"direct","tag":"d","settings":{"firewall":[{"action":"block","delay":"5-15"}]}}]}`)
	old, _ := firstOutbound(t, payload, "26.9.30")
	if !strings.Contains(old, `"finalRules"`) || !strings.Contains(old, `"blockDelay":"5-15"`) {
		t.Fatal(old)
	}
	modern, _ := firstOutbound(t, payload, "26.12.22")
	if !strings.Contains(modern, `"firewall"`) || strings.Contains(modern, "blockDelay") {
		t.Fatal(modern)
	}
	_, warning := firstOutbound(t, payload, "25.8.29")
	if !strings.Contains(warning, "firewall rules") {
		t.Fatal(warning)
	}
}
func TestOutboundConstraints(t *testing.T) {
	for _, raw := range []string{
		`{"protocol":"dns","settings":{"rules":[{"action":"drop","rCode":65536}]}}`,
		`{"protocol":"dns","settings":{"rules":{} }}`,
		`{"protocol":"freedom","settings":{"firewall":[{"action":"allow","delay":4}]}}`,
		`{"protocol":"masque","settings":{"port":0}}`,
		`{"protocol":"vless","settings":{"multiplex":{"maxInnerConns":32768}}}`,
		`{"protocol":"vmess","streamSettings":{"method":"xdrive"}}`,
		`{"protocol":"http","streamSettings":{"network":"masque"}}`,
	} {
		if err := validateExecutableOutbound(formatPayload(t, raw)); err == nil {
			t.Errorf("accepted %s", raw)
		}
	}
}
