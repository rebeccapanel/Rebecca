package user

import (
	"encoding/json"
	"net/url"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/rebeccapanel/rebecca/internal/app/jsonvalue"
)

func TestHostAgentOptions(t *testing.T) {
	http := ResolvedInbound{"header_type": "http"}
	for _, group := range []string{"", "kcpSettings", "hysteriaSettings", "tcpSettings"} {
		if got := hostAgentOptions(group, nil); len(got) != 0 {
			t.Errorf("%s unexpectedly supports random agents: %v", group, got)
		}
	}
	if got := hostAgentOptions("grpcSettings", http); !reflect.DeepEqual(got, []string{"chrome", "firefox", "edge"}) {
		t.Errorf("unexpected gRPC presets: %v", got)
	}
	for _, group := range []string{"wsSettings", "httpupgradeSettings", "xhttpSettings", "masqueSettings", "tcpSettings"} {
		agents := hostAgentOptions(group, http)
		if len(agents) != 6 {
			t.Fatalf("%s: got %d options", group, len(agents))
		}
		if group == "tcpSettings" {
			for _, value := range agents {
				if !strings.HasPrefix(value, "Mozilla/5.0 ") {
					t.Errorf("RAW requires a literal User-Agent, got %q", value)
				}
			}
			if !strings.Contains(agents[3], "Macintosh") || !strings.Contains(agents[3], "Safari/") {
				t.Error("missing desktop Safari for RAW")
			}
		} else if !reflect.DeepEqual(agents[:4], []string{"chrome", "firefox", "edge", "safari"}) {
			t.Errorf("%s: invalid browser presets %v", group, agents[:4])
		}
		if !strings.Contains(agents[4], "Android") || !strings.Contains(agents[4], "Mobile Safari/") ||
			!strings.Contains(agents[5], "iPhone") || !strings.Contains(agents[5], "Mobile/") {
			t.Errorf("%s: missing mobile User-Agents", group)
		}
	}
}

func TestExplicitHostSecurity(t *testing.T) {
	for _, protocol := range []string{"vless", "trojan", "vmess", "shadowsocks"} {
		for _, inherited := range []string{"tls", "none"} {
			in := ResolvedInbound{"protocol": protocol, "network": "ws", "tls": inherited, "sni": []string{"inbound.test"}, "host": []string{"ws.test"}, "alpn": "http/1.1"}
			for setting, want := range map[string]string{"": inherited, "none": inherited, "inbound_default": inherited, "tls": "tls", HostSecurityForceNone: "none"} {
				host := Host{Security: setting, Address: "127.0.0.1"}
				if err := ValidateHostForInbound(in, host); err != nil {
					t.Fatal(err)
				}
				_, _, out, ok := effectiveInboundForHost("", nil, in, host)
				if !ok || out["tls"] != want || in["tls"] != inherited || in["alpn"] != "http/1.1" {
					t.Fatalf("%s %s %q: got %v, want %s", protocol, inherited, setting, out, want)
				}
				if setting == HostSecurityForceNone && (out["alpn"] != nil || out["sni"] != "" || out["host"] != "ws.test") {
					t.Fatalf("incorrect plaintext settings: %v", out)
				}
			}
		}
	}
	for _, in := range []ResolvedInbound{
		{"protocol": "vless", "tls": "reality", "network": "tcp"},
		{"protocol": "vless", "tls": "tls", "network": "tcp", "flow": "xtls-rprx-vision"},
		{"protocol": "masque", "tls": "tls", "network": "masque"},
		{"protocol": "hysteria", "tls": "tls", "network": "hysteria"},
	} {
		host := Host{Security: HostSecurityForceNone, Address: "localhost"}
		if ValidateHostForInbound(in, host) == nil {
			t.Fatalf("allowed incompatible security: %v", in)
		}
		_, _, out, _ := effectiveInboundForHost("", nil, in, host)
		if out["tls"] != in["tls"] {
			t.Fatalf("weakened fixed security: %v", out)
		}
	}
}

func TestEffectiveHostInheritance(t *testing.T) {
	raw := hostClientObject(t, `{"protocol":"vless","port":443,"streamSettings":{"method":"websocket","network":"grpc","security":"tls","tlsSettings":{"serverName":"server.test"},"wsSettings":{"host":"inbound.test","path":"/ws?a=%2F&ed=42&a=b","heartbeatPeriod":10}}}`)
	inbound, _ := resolveInbound(raw)
	before, _ := json.Marshal(inbound)
	build := func(host Host) ResolvedInbound {
		t.Helper()
		host.Address = "127.0.0.1"
		if err := ValidateHostForInbound(inbound, host); err != nil {
			t.Fatal(err)
		}
		_, _, out, ok := effectiveInboundForHost("", nil, inbound, host)
		if !ok {
			t.Fatal("host omitted")
		}
		return out
	}
	custom, path, port := "override.test", "/alt?ed=1&token=a%2Bb", int64(8443)
	host := Host{Host: &custom, Path: &path, Port: &port, ClientSettings: hostClientObject(t, `{"wsSettings":{"ed":0,"heartbeatPeriod":0,"headers":{"user-agent":"fixed"}}}`), RandomUserAgent: true}
	first := build(host)
	if first["network"] != "ws" || first["path"] != "/alt?token=a%2Bb" || first["host"] != custom || first["port"] != port || first["heartbeatPeriod"] != float64(0) {
		t.Fatalf("invalid host overrides %v", first)
	}
	headers := mapValue(mapValue(mapValue(first["client_settings"])["wsSettings"])["headers"])
	if len(headers) != 1 || headers["user-agent"] != "fixed" {
		t.Fatal("random user agent replaced explicit header")
	}
	if after, _ := json.Marshal(inbound); string(before) != string(after) {
		t.Fatal("host mutated shared inbound")
	}
	other := build(Host{ClientSettings: hostClientObject(t, `{"wsSettings":{"ed":1024}}`)})
	if other["path"] != "/ws?a=%2F&a=b&ed=1024" || other["host"] != "inbound.test" || other["heartbeatPeriod"] != float64(10) {
		t.Fatalf("sibling did not inherit %v", other)
	}
	host.UseSNIAsHost = true
	if build(host)["host"] != "server.test" {
		t.Fatal("SNI must take precedence")
	}
	inbound["path"] = "/new"
	inbound["host"] = []string{"new.test"}
	host.Path, host.Host, host.Port, host.UseSNIAsHost = nil, nil, nil, false
	if cleared := build(host); cleared["path"] != "/new" || cleared["host"] != "new.test" || cleared["port"] != float64(443) {
		t.Fatal("reset did not inherit changes")
	}
}

func TestHostTransportFieldsThroughShareLinks(t *testing.T) {
	for _, tc := range []struct {
		name, protocol, stream, client string
		want                           map[string]any
	}{
		{"ws", "vmess", `{"network":"ws","wsSettings":{"path":"/ws?x=1","host":"cdn.test"}}`, `{"wsSettings":{"ed":1024,"heartbeatPeriod":5,"headers":{"X-Test":"1"}},"vmessSecurity":"chacha20-poly1305"}`, map[string]any{"path": "/ws?x=1&ed=1024", "host": "cdn.test", "heartbeatPeriod": float64(5)}},
		{"httpupgrade", "vless", `{"network":"httpupgrade","httpupgradeSettings":{"path":"/up?x=1&ed=2","host":"cdn.test"}}`, `{"httpupgradeSettings":{"ed":0,"headers":{"X-Test":"1"}}}`, map[string]any{"path": "/up?x=1", "host": "cdn.test"}},
		{"grpc", "vmess", `{"network":"grpc","grpcSettings":{"serviceName":"/api.v1/Tun|Multi","authority":"grpc.test","multiMode":true}}`, `{"grpcSettings":{"multiMode":false,"user_agent":"explicit"}}`, map[string]any{"serviceName": "/api.v1/Tun|Multi", "authority": "grpc.test", "multiMode": false, "user_agent": "explicit"}},
		{"grpc", "trojan", `{"network":"grpc","security":"tls","grpcSettings":{"serviceName":"api.v1"}}`, `{"grpcSettings":{"multiMode":true}}`, map[string]any{"serviceName": "api.v1", "multiMode": true}},
		{"tcp", "vless", `{"network":"tcp","rawSettings":{"header":{"type":"http","request":{"path":["/1","/2"]}}},"tcpSettings":{"header":{"type":"none"}}}`, `{"tcpSettings":{"header":{"request":{"method":"GET","version":"1.1","headers":{"X-Test":["one","two"]}}}}}`, map[string]any{}},
		{"masque", "masque", `{"network":"masque","security":"tls","masqueSettings":{"path":"/t?d=1","host":"example.org","xmux":{"maxConcurrency":3}}}`, `{"remoteDNS":["127.0.0.1"],"tlsSettings":{"echConfigList":"dns.test+udp://127.0.0.1","cipherSuites":"TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256"},"masqueSettings":{"headers":{"X-Test":"1"},"xmux":{"hKeepAlivePeriod":10}}}`, map[string]any{"path": "/t?d=1", "host": "example.org", "user": "alice", "pass": "local"}},
		{"hysteria", "hysteria", `{"network":"hysteria","security":"tls","hysteriaSettings":{"version":2,"udpIdleTimeout":60,"masquerade":{},"auth":"server-only"}}`, `{}`, map[string]any{"version": float64(2), "auth": "local"}},
	} {
		t.Run(tc.name+"_"+tc.protocol, func(t *testing.T) {
			inbound, err := resolveInbound(map[string]any{"protocol": tc.protocol, "port": 443, "streamSettings": hostClientObject(t, tc.stream)})
			if err != nil {
				t.Fatal(err)
			}
			host := Host{Address: "127.0.0.1", ClientSettings: hostClientObject(t, tc.client)}
			if tc.protocol == "vmess" {
				host.HostEncryption = "aes-128-gcm"
			}
			if err := ValidateHostForInbound(inbound, host); err != nil {
				t.Fatal(err)
			}
			_, addr, eff, _ := effectiveInboundForHost("", nil, inbound, host)
			link, err := buildShareLink(targetOrdinary, "test", addr, eff, map[string]any{"id": "11111111-1111-4111-8111-111111111111", "email": "alice", "password": "local"})
			if err != nil {
				t.Fatal(err)
			}
			body, err := renderXrayJSONSubscriptionWithMetadata([]string{link}, []ConfigLinkMetadata{configLinkMetadata(eff)}, false, "", "", true)
			if err != nil {
				t.Fatal(err)
			}
			body, err = flattenXrayJSONSubscription(body)
			if err != nil {
				t.Fatal(err)
			}
			var profiles []map[string]any
			if err := json.Unmarshal([]byte(body), &profiles); err != nil || len(profiles) != 1 {
				t.Fatalf("profile %s %v", body, err)
			}
			outbound := listOfMaps(profiles[0]["outbounds"])[0]
			stream := mapValue(outbound["streamSettings"])
			transport := mapValue(stream[tc.name+"Settings"])
			for key, want := range tc.want {
				if !reflect.DeepEqual(transport[key], want) {
					t.Fatalf("%s = %v, want %v in %v", key, transport[key], want, stream)
				}
			}
			if transport["ed"] != nil || transport["udpIdleTimeout"] != nil || transport["masquerade"] != nil || mapValue(transport["headers"])["Host"] != nil {
				t.Fatalf("invalid client %v", transport)
			}
			if tc.name == "masque" {
				query, err := url.Parse(link)
				if err != nil || query.Query().Get("ech") != "dns.test+udp://127.0.0.1" || query.Query().Get("cs") == "" || mapValue(stream["tlsSettings"])["fingerprint"] != "unsafe" {
					t.Fatalf("MASQUE TLS settings lost %v", stream)
				}
			}
			if tc.name == "ws" && mapValue(outbound["settings"])["security"] != "chacha20-poly1305" {
				t.Fatalf("VMess selection lost %v", outbound)
			}
			if tc.name == "tcp" && !reflect.DeepEqual(stringList(mapValue(mapValue(transport["header"])["request"])["path"]), []string{"/1", "/2"}) {
				t.Fatalf("RAW paths lost %v", transport)
			}
			if binary := os.Getenv("REBECCA_XRAY_CURRENT_TEST_BINARY"); binary != "" {
				assertOfficialXraySubscription(t, binary, body)
			}
		})
	}
}

func TestHostXHTTPMergedValidationAndLink(t *testing.T) {
	inbound, _ := resolveInbound(hostClientObject(t, `{"protocol":"vless","port":443,"streamSettings":{"method":"splithttp","network":"ws","security":"tls","xhttpSettings":{"host":"example.test","mode":"stream-up","path":"/x","extra":{"xPaddingBytes":"150-600","headers":{"X-Old":"old"},"xmux":{"maxConcurrency":2},"sessionIDKey":"X-ID","sessionIDPlacement":"header","serverMaxHeaderBytes":1024}},"splithttpSettings":{"path":"/wrong"}}}`))
	host := Host{Address: "127.0.0.1", ClientSettings: hostClientObject(t, `{"xhttpSettings":{"mode":"stream-one","headers":{"x-old":"new"},"xPaddingBytes":"200-600","h2Params":{"PingTimeout":1000},"xmux":{"maxConcurrency":0,"maxConnections":1}}}`)}
	if err := ValidateHostForInbound(inbound, host); err != nil {
		t.Fatal(err)
	}
	_, _, eff, _ := effectiveInboundForHost("", nil, inbound, host)
	raw := vlessShareLink("test", host.Address, jsonvalue.String(eff["path"]), eff, map[string]any{"id": "11111111-1111-4111-8111-111111111111"})
	parsed, _ := url.Parse(raw)
	query := parsed.Query()
	extra := hostClientObject(t, query.Get("extra"))
	if query.Get("mode") != "stream-one" || query.Get("path") != "/x" || extra["xPaddingBytes"] != "200-600" || extra["sessionIDKey"] != "X-ID" || mapValue(extra["h2Params"])["PingTimeout"] != float64(1000) || extra["serverMaxHeaderBytes"] != nil || len(mapValue(extra["headers"])) != 1 || mapValue(extra["headers"])["x-old"] != "new" {
		t.Fatalf("inconsistent XHTTP %v", query)
	}
	for _, test := range []struct {
		server, security, client string
		allowed                  bool
	}{
		{"stream-one", "tls", "auto", false}, {"stream-one", "reality", "auto", true}, {"stream-up", "tls", "packet-up", false}, {"stream-up", "tls", "stream-one", true}, {"packet-up", "tls", "auto", true}, {"packet-up", "reality", "auto", false}, {"auto", "tls", "stream-up", true},
	} {
		err := validateHostXHTTPInbound(ResolvedInbound{"mode": test.server}, map[string]any{"mode": test.client}, test.security)
		if (err == nil) != test.allowed {
			t.Errorf("%+v got %v", test, err)
		}
	}
}

func TestHostSettingsCompatibilityOnRead(t *testing.T) {
	settings := hostClientObject(t, `{"tlsSettings":{"echConfigList":"example.com+https+local://dns.example.com/dns-query","curvePreferences":["legacy"]}}`)
	if err := ValidateHostClientSettings(settings); err == nil {
		t.Fatal("legacy settings accepted for new writes")
	}
	if err := (hostSettingsValidator{stored: true}).validate(settings); err != nil {
		t.Fatal(err)
	}
	settings["flow"] = "xtls-rprx-vision"
	if err := (hostSettingsValidator{stored: true}).validate(settings); err == nil || !strings.Contains(err.Error(), "flow") {
		t.Fatal("unexpected key accepted")
	}
}

func TestStoredHostSettingsDoNotBreakSiblingSubscriptions(t *testing.T) {
	const link = "vless://11111111-1111-4111-8111-111111111111@127.0.0.1:443?security=tls&type=ws"
	for _, current := range []bool{false, true} {
		renderer := xraySubscriptionRenderer{current: current}
		links := ConfigLinksResponse{Links: []string{link + "#A", link + "#B"}, Metadata: []ConfigLinkMetadata{{}, {}}}
		want, err := renderer.render(links, false)
		if err != nil || want == "" {
			t.Fatalf("baseline: %v", err)
		}
		settings := hostClientObject(t, `{"tcpSettings":{"header":{"request":{"version":"HTTP/1.1"}}},"xhttpSettings":{"scMaxEachPostBytes":"0-1024","xmux":{"maxConnections":2,"maxConcurrency":3}}}`)
		links.Metadata[1].ClientSettings = settings
		got, err := renderer.render(links, false)
		if err != nil || got != want {
			t.Fatalf("unused settings changed subscription (current=%v): %v", current, err)
		}
		links.Metadata[1].ClientSettings = hostClientObject(t, `{"sockopt":{"tcpKeepAliveIdle":-1,"tcpKeepAliveInterval":10}}`)
		got, err = renderer.render(links, false)
		if err != nil || !strings.Contains(got, "tcpKeepAliveIdle") {
			t.Fatalf("legacy keepalive (current=%v): %v", current, err)
		}
	}
}

func TestStoredHostSettingsAdaptOnlyLegacyValues(t *testing.T) {
	for _, raw := range []string{
		`{"xhttpSettings":{"scMaxEachPostBytes":"0-1024"}}`,
		`{"xhttpSettings":{"xmux":{"maxConnections":2,"maxConcurrency":3}}}`,
		`{"sockopt":{"tcpKeepAliveIdle":-1,"tcpKeepAliveInterval":10}}`,
	} {
		settings := hostClientObject(t, raw)
		if ValidateHostClientSettings(settings) == nil {
			t.Errorf("accepted new write %s", raw)
		}
		got := storedHostClientSettings(settings)
		if err := (hostSettingsValidator{stored: true}).validate(got); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(settings, hostClientObject(t, raw)) {
			t.Fatal("mutated stored settings")
		}
		if !reflect.DeepEqual(got, storedHostClientSettings(got)) {
			t.Fatal("repeated adaptation changed output")
		}
	}
	settings := hostClientObject(t, `{"xhttpSettings":{"scMaxEachPostBytes":"0-1024","xmux":{"maxConnections":2,"maxConcurrency":3,"maxReuse":1}}}`)
	got := storedHostClientSettings(settings)
	if err := (hostSettingsValidator{stored: true}).validate(got); err == nil {
		t.Fatal("unsupported key accepted")
	}
	transport := mapValue(got["xhttpSettings"])
	if transport["scMaxEachPostBytes"] != "1-1024" || mapValue(transport["xmux"])["maxConnections"] == nil || mapValue(transport["xmux"])["maxConcurrency"] != nil {
		t.Fatalf("incorrect legacy projection: %v", got)
	}
}
