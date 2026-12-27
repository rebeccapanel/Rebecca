package user

import (
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"
)

func hostMaskForTest(t *testing.T, raw string) map[string]any {
	t.Helper()
	var result map[string]any
	if err := json.Unmarshal([]byte(raw), &result); err != nil {
		t.Fatal(err)
	}
	return result
}

func TestFinalMaskHostPreservesSharedLayers(t *testing.T) {
	inherited := hostMaskForTest(t, `{
		"udp":[{"type":"filter","settings":{"allowedSourceIPs":["192.0.2.2"]}},
			{"type":"salamander","settings":{"password":"shared"}},{"type":"sudoku","settings":{"password":"also-shared"}}],
		"quicParams":{"disableStatelessReset":true,"udpHop":{"ports":"1000-1100"},"congestion":"bbr"}
	}`)
	original := cloneJSONMap(inherited)
	host := hostMaskForTest(t, `{
		"udp":[{"type":"udphop","settings":{"mode":"intervalRemote","remotePorts":"2000-2100"}},
			{"type":"noise","settings":{"noise":[{"rand":5}]}}],
		"quicParams":{"disableGSO":true}
	}`)
	result := mergeHostFinalMask(inherited, host)
	checkCurrentFinalMaskWithCore(t, result)
	layers := listOfMaps(result["udp"])
	var types []string
	for _, layer := range layers {
		types = append(types, finalMaskType(layer))
	}
	if !reflect.DeepEqual(types, []string{"udphop", "salamander", "noise", "sudoku"}) {
		t.Fatalf("incorrect mask order %v", types)
	}
	if got := mapValue(result["quicParams"]); !reflect.DeepEqual(got, map[string]any{"disableGSO": true, "congestion": "bbr"}) {
		t.Fatalf("invalid QUIC parameters %v", got)
	}
	if !reflect.DeepEqual(inherited, original) {
		t.Fatal("inbound mutated while preparing host")
	}
	collision := hostMaskForTest(t, `{"udp":[{"type":"salamander","settings":{"password":"replacement"}}]}`)
	if err := ValidateHostFinalMaskForInbound(ResolvedInbound{"network": "hysteria", "finalmask": inherited}, Host{FinalMask: collision}); err == nil {
		t.Fatal("overwriting shared password was accepted")
	}
	if strings.Contains(mustMarshalForTest(mergeHostFinalMask(inherited, collision)), "replacement") {
		t.Fatal("a legacy override replaced the shared password")
	}
}

func TestFinalMaskXMCProjectionAndCompatibility(t *testing.T) {
	inherited := hostMaskForTest(t, `{"tcp":[
		{"type":"filter","settings":{"blockedSourceIPs":["private"]}},
		{"type":"header-custom","settings":{"clients":[],"servers":[],"errors":["private"]}},
		{"type":"xmc","settings":{"password":"shared","dataChannel":"xmc:test","paddingChannel":"xmc:pad","paddings":[],"protocolVersion":777,
			"rsaPrivateKey":"private","allow":["private"],"profiles":[{"username":"demo","uuid":"87f3e899-79b3-405a-9477-9e949578ab9c",
				"texturesValue":"texture","texturesSignature":"signature","secret":"private"}]}}
	]}`)
	inbound := ResolvedInbound{"network": "raw", "finalmask": inherited}
	host := Host{FinalMask: hostMaskForTest(t, `{"tcp":[{"type":"xmc","settings":{"hostname":"hub.example"}}]}`)}
	if err := ValidateHostFinalMaskForInbound(inbound, host); err != nil {
		t.Fatal(err)
	}
	result := mergeHostFinalMask(inherited, host.FinalMask)
	if err := prepareV2RayFinalMask(result, true); err != nil {
		t.Fatal(err)
	}
	checkCurrentFinalMaskWithCore(t, result)
	if strings.Contains(mustMarshalForTest(result), "private") {
		t.Fatal("server settings in client mask")
	}
	xmc := mapValue(listOfMaps(result["tcp"])[1]["settings"])
	if xmc["hostname"] != "hub.example" || xmc["password"] != "shared" || xmc["dataChannel"] != "xmc:test" || xmc["paddings"] == nil || xmc["protocolVersion"] != float64(777) || len(listOfMaps(xmc["profiles"])) != 1 {
		t.Fatalf("incomplete XMC client settings %v", xmc)
	}
	if got := mustMarshalForTest(SanitizeInboundFinalMask(inherited)); got != `{"tcp":[{"type":"header-custom"},{"type":"xmc"}]}` {
		t.Fatalf("unexpected host hints %s", got)
	}
	settings := mapValue(listOfMaps(inherited["tcp"])[2]["settings"])
	settings["yggdrasil"] = map[string]any{"username": "account", "password": "private"}
	if err := ValidateHostFinalMaskForInbound(inbound, host); err == nil {
		t.Fatal("account mode cannot use the inbound account or an ignored password")
	}
	if got := mustMarshalForTest(mergeHostFinalMask(inherited, host.FinalMask)); strings.Contains(got, "private") || strings.Contains(got, "shared") || strings.Contains(got, "account") {
		t.Fatal("XMC account material leaked")
	}
}

func TestFinalMaskXDNSInheritsDomains(t *testing.T) {
	inherited := hostMaskForTest(t, `{"udp":[{"type":"xdns","settings":{"domains":["t.example:txt"]}}]}`)
	host := hostMaskForTest(t, `{"udp":[{"type":"xdns","settings":{"extraPoll":1,"resolvers":[{"addrs":["dns.example"],"worker":12}]}}]}`)
	inbound := ResolvedInbound{"network": "kcp", "finalmask": inherited}
	if err := ValidateHostFinalMaskForInbound(inbound, Host{FinalMask: host}); err != nil {
		t.Fatal(err)
	}
	merged := mergeHostFinalMask(inherited, host)
	checkCurrentFinalMaskWithCore(t, merged)
	settings := mapValue(listOfMaps(merged["udp"])[0]["settings"])
	if !strings.Contains(mustMarshalForTest(settings["domains"]), `"names":["t.example"]`) || settings["extraPoll"] != float64(1) || len(listOfMaps(settings["resolvers"])) != 1 {
		t.Fatalf("unexpected XDNS overlay %v", settings)
	}
	mapValue(listOfMaps(host["udp"])[0]["settings"])["domains"] = []any{map[string]any{"names": []any{"other.example"}}}
	if err := ValidateHostFinalMaskForInbound(inbound, Host{FinalMask: host}); err == nil {
		t.Fatal("host override changed shared domains")
	}
}

func TestFinalMaskEffectiveTransport(t *testing.T) {
	for _, test := range []struct {
		network, alpn, hostALPN, mask string
		valid                         bool
	}{
		{"masque", "h2", "", `{"quicParams":{"disableGSO":true}}`, false},
		{"masque", "h2", "h3", `{"quicParams":{"disableGSO":true}}`, true},
		{"masque", "h2,h3", "", `{"quicParams":{"disableChromeParrot":true}}`, false},
		{"masque", "h3", "h2", `{"tcp":[{"type":"fragment"}]}`, true},
		{"xhttp", "h3", "", `{"quicParams":{"disableChromeParrot":true,"maxIncomingStreams":12}}`, true},
		{"xhttp", "h2,h3", "", `{"quicParams":{"disableGSO":true}}`, false},
		{"kcp", "", "", `{"udp":[{"type":"xicmp"}]}`, false},
		{"kcp", "", "", `{"udp":[{"type":"xicmp","settings":{"ips":["192.0.2.1"]}}]}`, true},
		{"hysteria", "", "", `{"quicParams":{"disableGSO":true,"congestion":"brutal","brutalDown":"1mbps"}}`, true},
		{"hysteria", "", "", `{"quicParams":{"maxIncomingStreams":12}}`, false},
		{"kcp", "", "", `{"udp":[{"type":"realm","settings":{"tlsConfig":{"ECHServerKeys":"private"}}}]}`, false},
	} {
		inbound := ResolvedInbound{"network": test.network, "tls": "tls", "alpn": test.alpn}
		err := ValidateHostFinalMaskForInbound(inbound, Host{Address: "example.org", ALPN: test.hostALPN, FinalMask: hostMaskForTest(t, test.mask)})
		if (err == nil) != test.valid {
			t.Errorf("%s %s host ALPN %s mask %s returned %v", test.network, test.alpn, test.hostALPN, test.mask, err)
		}
	}
}

func checkCurrentFinalMaskWithCore(t *testing.T, mask map[string]any) {
	t.Helper()
	binary := os.Getenv("REBECCA_XRAY_CURRENT_TEST_BINARY")
	if binary == "" {
		return
	}
	link := "ss://YWVzLTI1Ni1nY206c2VjcmV0@ss.example.com:8388#mask"
	body, err := renderXrayJSONSubscriptionWithMetadata([]string{link}, []ConfigLinkMetadata{{FinalMask: mask}}, false, "", "", true)
	if err != nil {
		t.Fatal(err)
	}
	body, err = flattenXrayJSONSubscription(body)
	if err != nil {
		t.Fatal(err)
	}
	assertOfficialXraySubscription(t, binary, body)
}

func TestFinalMaskMASQUEClientQUIC(t *testing.T) {
	inbound := ResolvedInbound{
		"protocol": "masque", "network": "masque", "tls": "tls", "alpn": "h2",
		"finalmask": hostMaskForTest(t, `{"quicParams":{"disableGSO":true,"disableStatelessReset":true,"maxIncomingStreams":12,"disableChromeParrot":false}}`),
	}
	host := Host{Address: "server.example", Remark: "MASQUE"}
	_, _, h2, _ := effectiveInboundForHost("", nil, inbound, host)
	if len(mapValue(h2["finalmask"])) != 0 {
		t.Fatal("MASQUE H2 retained inherited QUIC settings")
	}
	host.ALPN = "h3"
	_, _, h3, _ := effectiveInboundForHost("", nil, inbound, host)
	if got := mapValue(mapValue(h3["finalmask"])["quicParams"]); !reflect.DeepEqual(got, map[string]any{"disableGSO": true}) {
		t.Fatalf("MASQUE H3 received unsupported flags %v", got)
	}
}
