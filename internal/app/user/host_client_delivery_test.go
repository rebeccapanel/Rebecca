package user

import (
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/rebeccapanel/rebecca/internal/app/jsonvalue"
	"github.com/rebeccapanel/rebecca/internal/app/xrayconfig"
)

func hostClientObject(t *testing.T, data string) map[string]any {
	t.Helper()
	var result map[string]any
	if err := json.Unmarshal([]byte(data), &result); err != nil {
		t.Fatal(err)
	}
	return result
}

func TestHostClientSettingsFieldBoundaries(t *testing.T) {
	for _, raw := range []string{
		`{"targetStrategy":"ForceIPv4v6","sockopt":{"addressPortStrategy":"SRVPortAndAddress","tcpFastOpen":0,"penetrate":false}}`,
		`{"tlsSettings":{"echConfigList":"https://dns.example/query","useSystemCA":false,"echSockopt":{"tcpFastOpen":-1,"happyEyeballs":{"tryDelayMs":0}}}}`,
		`{"realitySettings":{"shortId":"","spiderX":"/?p=1-2"},"visionUDP443":false}`,
		`{"tcpSettings":{"header":{"request":{"path":["/1","/2"],"headers":{"X-Test":["a","b"]}}}}}`,
		`{"kcpSettings":{"mtu":21,"tti":1000,"maxSendingWindow":21,"cwndMultiplier":1}}`,
		`{"xhttpSettings":{"scMaxEachPostBytes":0,"scMinPostsIntervalMs":"0-30","sessionIDTable":"hex","sessionIDLength":8,"xmux":{"maxConnections":0,"maxConcurrency":"1-4"}}}`,
		`{"xhttpSettings":{"mode":"packet-up","uplinkHTTPMethod":"GET","xPaddingBytes":"101-103","h2Params":{"SendPingTimeout":5000000000,"maxReadFrameSize":16384}}}`,
		`{"xhttpSettings":{"downloadSettings":{"address":"down.example","port":443,"network":"xhttp","security":"tls","tlsSettings":{"serverName":"down.example","fingerprint":"HelloChrome_155","alpn":["h2"]}}}}`,
		`{"mux":{"maxInnerConns":32767,"xudpMaxInnerConns":0,"maxReuseTimes":2147483647,"xudpMaxReuseTimes":0}}`,
		`{"remoteDNS":["192.0.2.1","2001:db8::1"],"masqueSettings":{"headers":{"X-Client":"test"},"xmux":{"maxConnections":1}}}`,
	} {
		if err := ValidateHostClientSettings(hostClientObject(t, raw)); err != nil {
			t.Errorf("%s was rejected: %v", raw, err)
		}
	}
	for _, raw := range []string{
		`{"targetStrategy":"invalid"}`,
		`{"sockopt":{"addressPortStrategy":"srv"}}`,
		`{"sockopt":{"tcpKeepAliveIdle":-1,"tcpKeepAliveInterval":5}}`,
		`{"sockopt":{"tcpFastOpen":1.5}}`,
		`{"tlsSettings":{"echConfigList":"https+local://dns.example.com"}}`,
		`{"tlsSettings":{"echSockopt":{"interface":"client-device"}}}`,
		`{"tlsSettings":{"cipherSuites":"TLS_AES_128_GCM_SHA256,TLS_AES_256_GCM_SHA384"}}`,
		`{"realitySettings":{"shortId":"abc"}}`,
		`{"realitySettings":{"shortId":"aa00aaff0102030405"}}`,
		`{"realitySettings":{"spiderX":"relative"}}`,
		`{"realitySettings":{"publicKey":"server-owned"}}`,
		`{"wsSettings":{"ed":-1}}`,
		`{"httpupgradeSettings":{"ed":1.5}}`,
		`{"tcpSettings":{"header":{"request":{"path":["/ok","/bad\r\n"]}}}}`,
		`{"tcpSettings":{"header":{"request":{"method":"BAD METHOD"}}}}`,
		`{"kcpSettings":{"mtu":20}}`,
		`{"kcpSettings":{"tti":1001}}`,
		`{"kcpSettings":{"cwndMultiplier":0}}`,
		`{"kcpSettings":{"mtu":1350,"maxSendingWindow":1349}}`,
		`{"xhttpSettings":{"extra":{"mode":"stream-up"}}}`,
		`{"xhttpSettings":{"mode":"auto","uplinkHTTPMethod":"get"}}`,
		`{"xhttpSettings":{"scMaxEachPostBytes":"0-100"}}`,
		`{"xhttpSettings":{"xPaddingBytes":"0-10"}}`,
		`{"xhttpSettings":{"scMinPostsIntervalMs":"30"}}`,
		`{"xhttpSettings":{"sessionIDTable":"Base62","sessionIDLength":5}}`,
		`{"xhttpSettings":{"sessionIDTable":"ABé","sessionIDLength":32}}`,
		`{"xhttpSettings":{"sessionIDLength":12}}`,
		`{"xhttpSettings":{"h2Params":{"MaxConcurrentStreams":1}}}`,
		`{"xhttpSettings":{"h2Params":{"MaxReadFrameSize":16383}}}`,
		`{"xhttpSettings":{"xmux":{"maxConnections":"0-3","maxConcurrency":1}}}`,
		`{"xhttpSettings":{"mode":"stream-one","downloadSettings":{"network":"xhttp","address":"down.example","port":443}}}`,
		`{"xhttpSettings":{"downloadSettings":{"network":"ws","address":"down.example","port":443}}}`,
		`{"xhttpSettings":{"downloadSettings":{"network":"xhttp","port":443}}}`,
		`{"xhttpSettings":{"downloadSettings":{"network":"xhttp","address":"down.example","port":443,"security":"tls","tlsSettings":{"echServerKeys":"private"}}}}`,
		`{"xhttpSettings":{"downloadSettings":{"network":"xhttp","address":"down.example","port":443,"xhttpSettings":{"uplinkHTTPMethod":"GET"}}}}`,
		`{"xhttpSettings":{"downloadSettings":{"network":"xhttp","address":"down.example","port":443,"xhttpSettings":{"downloadSettings":{}}}}}`,
		`{"mux":{"maxInnerConns":0,"concurrency":-1}}`,
		`{"mux":{"xudpMaxInnerConns":-1}}`,
		`{"mux":{"maxReuseTimes":2147483648}}`,
		`{"remoteDNS":["resolver.example"]}`,
		`{"masqueSettings":{"headers":{"CAPSULE-PROTOCOL":"invalid"}}}`,
		`{"masqueSettings":{"headers":{"authorization":"other"}}}`,
		`{"masqueSettings":{"user":"other"}}`,
	} {
		if err := ValidateHostClientSettings(hostClientObject(t, raw)); err == nil {
			t.Errorf("%s was accepted", raw)
		}
	}
}

func TestHostDownloadSettingsAreClientOnly(t *testing.T) {
	stream := hostClientObject(t, `{
		"address":"down.example","port":443,"network":"ws","method":"xhttp","security":"tls",
		"tlsSettings":{"serverName":"host.example","alpn":["h2"],"certificates":[{"key":"private"}],"echServerKeys":"private","echSockopt":{"interface":"private","tcpFastOpen":true}},
		"realitySettings":{"privateKey":"private"},
		"xhttpSettings":{"host":"edge.example","path":"/download","mode":"auto","extra":{"host":"ignored","mode":"stream-one","headers":{"Host":"ignored","X-User":"a"},"xPaddingKey":"x","noSSEHeader":true,"downloadSettings":{"key":"private"},"h2Params":{"MaxConcurrentStreams":512,"PingTimeout":9000000000}}}
	}`)
	original := cloneJSONMap(stream)
	clean := SanitizeHostDownloadSettings(stream)
	raw, _ := json.Marshal(clean)
	if strings.Contains(string(raw), "private") || strings.Contains(string(raw), "ignored") || !reflect.DeepEqual(original, stream) {
		t.Fatalf("unexpected inherited values or mutated source: %s", raw)
	}
	xhttp := mapValue(clean["xhttpSettings"])
	if params := mapValue(xhttp["h2Params"]); len(params) != 1 || params["PingTimeout"] != float64(9000000000) {
		t.Fatalf("unexpected client HTTP/2 settings: %v", params)
	}
	if clean["network"] != "xhttp" || xhttp["mode"] != "auto" || xhttp["path"] != "/download" || xhttp["xPaddingKey"] != "x" || mapValue(xhttp["headers"])["X-User"] != "a" || mapValue(mapValue(clean["tlsSettings"])["echSockopt"])["tcpFastOpen"] != true {
		t.Fatalf("download options lost: %s", raw)
	}
	delete(stream, "port")
	if SanitizeHostDownloadSettings(stream) != nil {
		t.Fatal("an incomplete download endpoint was retained")
	}
}

func TestHostClientTransportPrecedenceAndEmptyExtra(t *testing.T) {
	stream := hostClientObject(t, `{"network":"ws","method":"splithttp","xhttpSettings":{"extra":{},"mode":"stream-up","path":"/inbound"},"splithttpSettings":{"mode":"packet-up"}}`)
	settings := hostClientObject(t, `{"xhttpSettings":{"mode":"stream-one","noGRPCHeader":false},"wsSettings":{"heartbeatPeriod":77}}`)
	before := cloneJSONMap(settings)
	applyHostClientSettings(map[string]any{"streamSettings": stream}, settings)
	xhttp := mapValue(stream["xhttpSettings"])
	if xhttp["path"] != "/inbound" || xhttp["mode"] != "stream-one" || mapValue(xhttp["extra"])["mode"] != nil || mapValue(xhttp["extra"])["noGRPCHeader"] != false || stream["wsSettings"] != nil || !reflect.DeepEqual(before, settings) {
		t.Fatalf("wrong XHTTP merge: %v, settings: %v", stream, settings)
	}
	for _, network := range []string{"websocket", "httpupgrade"} {
		group, key := hostClientTransport(nil, network)
		stream := map[string]any{"network": network, key: map[string]any{"path": "/ws?a=1&ed=0"}}
		applyHostClientSettings(map[string]any{"streamSettings": stream}, map[string]any{group: map[string]any{"ed": 0, "headers": map[string]any{"X-Test": "a"}}})
		if transport := mapValue(stream[key]); transport["ed"] != nil || transport["path"] != "/ws?a=1&ed=0" || mapValue(transport["headers"])["X-Test"] != "a" {
			t.Fatalf("ed or headers in %s: %v", network, stream)
		}
	}
}

func TestHostClientSettingsFlatXrayDelivery(t *testing.T) {
	const prefix = "vless://11111111-1111-4111-8111-111111111111@127.0.0.1:443?encryption=none&"
	links := []string{
		prefix + "security=tls&type=tcp&flow=xtls-rprx-vision",
		prefix + "security=tls&type=xhttp&mode=stream-up&path=%2Fx",
		"masque://user:pass@127.0.0.1:443?path=%2Fmasque&alpn=h2",
		prefix + "security=none&type=kcp",
		prefix + "security=reality&type=tcp&fp=chrome&sni=example.com&pbk=AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA&sid=1234",
	}
	metadata := []ConfigLinkMetadata{
		{MuxEnabled: true, ClientSettings: hostClientObject(t, `{"visionUDP443":true,"targetStrategy":"UseIPv4","mux":{"maxInnerConns":0,"xudpMaxInnerConns":7,"maxReuseTimes":0,"xudpMaxReuseTimes":45,"xudpProxyUDP443":"allow"}}`)},
		{ClientSettings: hostClientObject(t, `{"sockopt":{"penetrate":true,"addressPortStrategy":"None","tcpFastOpen":1},"tlsSettings":{"useSystemCA":true},"xhttpSettings":{"mode":"packet-up","xPaddingBytes":"150-300","sessionIDTable":"Base62","sessionIDLength":12,"h2Params":{"PingTimeout":5000000000},"downloadSettings":{"address":"127.0.0.1","port":8443,"network":"xhttp","security":"tls","xhttpSettings":{"path":"/down"}}}}`)},
		{ClientSettings: hostClientObject(t, `{"remoteDNS":["127.0.0.1"],"masqueSettings":{"headers":{"X-Test":"yes"},"xmux":{"maxConnections":1}}}`)},
		{ClientSettings: hostClientObject(t, `{"kcpSettings":{"mtu":1400,"tti":30,"cwndMultiplier":3,"maxSendingWindow":8192}}`)},
		{ClientSettings: hostClientObject(t, `{"realitySettings":{"shortId":"","spiderX":"/spider"}}`)},
	}
	body, err := renderXrayJSONSubscriptionWithMetadata(links, metadata, false, "", "", true)
	if err != nil {
		t.Fatal(err)
	}
	body, err = flattenXrayJSONSubscription(body)
	if err != nil {
		t.Fatal(err)
	}
	var profiles []map[string]any
	if err := json.Unmarshal([]byte(body), &profiles); err != nil || len(profiles) != len(links) {
		t.Fatalf("profiles=%v err=%v", profiles, err)
	}
	at := func(index int) map[string]any { return listOfMaps(profiles[index]["outbounds"])[0] }
	vision := mapValue(at(0)["settings"])
	mux := mapValue(vision["multiplex"])
	if vision["flow"] != "xtls-rprx-vision-udp443" || at(0)["targetStrategy"] != "UseIPv4" || mux["maxInnerConns"] != float64(0) || mux["xudpMaxInnerConns"] != float64(7) || mux["maxReuseTimes"] != float64(0) || mux["xudpMaxReuseTimes"] != float64(45) || mux["xudpProxyUDP443"] != "allow" {
		t.Fatalf("incorrect Vision multiplex: %v", at(0))
	}
	xrayconfig.PortableClientOutbound(at(0))
	if !reflect.DeepEqual(mux, vision["multiplex"]) {
		t.Fatal("a second outbound normalization discarded reuse limits")
	}
	stream := mapValue(at(1)["streamSettings"])
	xhttp := mapValue(stream["xhttpSettings"])
	tuning := xhttp
	if extra, ok := xhttp["extra"].(map[string]any); ok {
		tuning = extra
	}
	if xhttp["mode"] != "packet-up" || tuning["sessionIDTable"] != "Base62" || tuning["xPaddingBytes"] != "150-300" || mapValue(tuning["downloadSettings"])["port"] != float64(8443) || mapValue(stream["sockopt"])["penetrate"] != true || mapValue(stream["tlsSettings"])["useSystemCA"] != true {
		t.Fatalf("missing client tuning: %v", stream)
	}
	masque := mapValue(mapValue(at(2)["streamSettings"])["masqueSettings"])
	if len(jsonvalue.ListAny(mapValue(at(2)["settings"])["remoteDNS"])) != 1 || masque["user"] != "user" || mapValue(masque["headers"])["X-Test"] != "yes" {
		t.Fatalf("invalid MASQUE endpoint: %v", at(2))
	}
	if kcp := mapValue(mapValue(at(3)["streamSettings"])["kcpSettings"]); kcp["mtu"] != float64(1400) || kcp["cwndMultiplier"] != float64(3) {
		t.Fatalf("invalid KCP tuning: %v", kcp)
	}
	if reality := mapValue(mapValue(at(4)["streamSettings"])["realitySettings"]); reality["shortId"] != "" || reality["spiderX"] != "/spider" {
		t.Fatalf("invalid Reality choices: %v", reality)
	}
	if binary := os.Getenv("REBECCA_XRAY_CURRENT_TEST_BINARY"); binary != "" {
		assertOfficialXraySubscription(t, binary, body)
	}
}

func TestHostClientMuxModernAndLegacyZero(t *testing.T) {
	for _, tc := range []struct {
		settings string
		want     bool
		wantTCP  int
	}{
		{`{"maxInnerConns":0,"xudpMaxInnerConns":0}`, false, 0},
		{`{"maxInnerConns":0,"xudpMaxInnerConns":3}`, true, 0},
		{`{"concurrency":0,"xudpConcurrency":3}`, true, 8},
		{`{"concurrency":-1,"xudpConcurrency":3}`, true, 0},
	} {
		outbound := hostClientObject(t, `{"protocol":"vmess","settings":{"address":"127.0.0.1","port":443},"mux":{"enabled":true,"concurrency":32,"xudpConcurrency":5}}`)
		applyHostClientSettings(outbound, map[string]any{"mux": hostClientObject(t, tc.settings)})
		xrayconfig.PortableClientOutbound(outbound)
		multiplex := mapValue(mapValue(outbound["settings"])["multiplex"])
		if (len(multiplex) > 0) != tc.want || jsonvalue.Int(multiplex["maxInnerConns"]) != tc.wantTCP {
			t.Fatalf("%s produced %v", tc.settings, outbound)
		}
	}
}
