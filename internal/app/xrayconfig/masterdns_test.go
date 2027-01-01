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
		if err := validateMasterDNSTargets(inbound, targets); err == nil {
			t.Fatalf("%s targets accepted", name)
		}
	}
	if err := validateMasterDNSTargets(inbound, []string{"node:1"}); err != nil {
		t.Fatal(err)
	}
	config := map[string]any{"inbounds": []any{inbound}}
	if err := validateMasterDNSPlacement(MasterTargetID, config); err == nil {
		t.Fatal("default configuration accepted masterdns")
	}
	config["inbounds"] = []any{inbound, inbound}
	if err := validateMasterDNSPlacement("node:1", config); err == nil {
		t.Fatal("two masterdns inbounds accepted")
	}
	inbound["port"] = 5300
	if err := validateExecutableInbound(inbound); err == nil {
		t.Fatal("wrong port accepted")
	}
}
