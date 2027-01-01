package xrayconfig

import "testing"

func TestMasterDNSRules(t *testing.T) {
	inbound := map[string]any{"tag": "dns", "protocol": "masterdns", "port": 53, "settings": map[string]any{
		"domain": "t.example.com", "encryption_method": 5, "encryption_key": "0123456789abcdef0123456789abcdef",
	}}
	if err := validateExecutableInbound(inbound); err != nil {
		t.Fatal(err)
	}
	if InboundSupportsHosts("masterdns") {
		t.Fatal("masterdns must not get hosts")
	}
	for name, targets := range map[string][]string{"default": {MasterTargetID}, "two": {"node:1", "node:2"}} {
		if err := validateDNSTunnelTargets(inbound, targets); err == nil {
			t.Fatalf("%s targets accepted", name)
		}
	}
	if err := validateDNSTunnelTargets(inbound, []string{"node:1"}); err != nil {
		t.Fatal(err)
	}
	config := map[string]any{"inbounds": []any{inbound}}
	if err := validateDNSTunnelPlacement(MasterTargetID, config); err == nil {
		t.Fatal("default configuration accepted masterdns")
	}
	config["inbounds"] = []any{inbound, inbound}
	if err := validateDNSTunnelPlacement("node:1", config); err == nil {
		t.Fatal("two masterdns inbounds accepted")
	}
	settings := inbound["settings"].(map[string]any)
	settings["extra_options"] = "SESSION_TIMEOUT_SECONDS = 600.0\n\nARQ_WINDOW_SIZE = 500"
	if err := validateExecutableInbound(inbound); err != nil {
		t.Fatal(err)
	}
	for _, extra := range []string{"UDP_PORT = 54", "bad line", "ARQ_WINDOW_SIZE = [", "A = 1\nA = 2"} {
		settings["extra_options"] = extra
		if err := validateExecutableInbound(inbound); err == nil {
			t.Fatalf("extra option %q accepted", extra)
		}
	}
	delete(settings, "extra_options")
	settings["protocol_type"] = "TCP"
	if err := validateExecutableInbound(inbound); err == nil {
		t.Fatal("TCP mode without a forward target accepted")
	}
	delete(settings, "protocol_type")
	inbound["port"] = 5300
	if err := validateExecutableInbound(inbound); err == nil {
		t.Fatal("wrong port accepted")
	}
}
