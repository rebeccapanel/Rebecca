package user

import (
	"fmt"
	"reflect"
	"testing"
	"time"
)

const compositeTestUUID = "11111111-1111-4111-8111-111111111111"

func compositeTestRoutes(t *testing.T, ports []int, current bool) []xrayCompositeRoute {
	t.Helper()
	routes := make([]xrayCompositeRoute, len(ports))
	for i, port := range ports {
		link := fmt.Sprintf("vless://%s@127.0.0.1:%d?encryption=none&security=none&type=tcp#member-%d", compositeTestUUID, port, i+1)
		_, outbound, ok := v2rayOutboundFromShareLinkForDialect(link, current)
		if !ok {
			t.Fatalf("failed to convert link %d", i+1)
		}
		routes[i] = xrayCompositeRoute{hostID: int64(11 + i), outbound: outbound}
	}
	return routes
}

func TestXrayCompositeRoundRobin(t *testing.T) {
	profile := xrayCompositeProfile{
		id: 7, name: "Auto", fallbackHostID: 12,
		probeURL: "http://127.0.0.1/health", probeInterval: 30 * time.Second,
	}
	routes := compositeTestRoutes(t, []int{443, 8443, 9443}, false)
	config, err := profile.roundRobin(routes)
	if err != nil {
		t.Fatal(err)
	}
	if config["remarks"] != "Auto" || !reflect.DeepEqual(config["inbounds"], defaultV2RayClientConfig()["inbounds"]) {
		t.Fatalf("unexpected profile name or inbounds: %v, %v", config["remarks"], config["inbounds"])
	}
	outbounds := listOfMaps(config["outbounds"])
	if len(outbounds) != len(routes) {
		t.Fatalf("got %d outbounds, want %d", len(outbounds), len(routes))
	}
	for i, outbound := range outbounds {
		if outbound["tag"] != fmt.Sprintf("rb-7-m-%06d", i+1) || !reflect.DeepEqual(outbound["settings"], routes[i].outbound["settings"]) {
			t.Fatalf("outbound %d lost its tag or connection settings", i)
		}
		if routes[i].outbound["tag"] != "proxy" {
			t.Fatalf("standalone outbound %d was retagged", i)
		}
	}
	routing := mapValue(config["routing"])
	rules, balancers := listOfMaps(routing["rules"]), listOfMaps(routing["balancers"])
	if len(rules) != 1 || len(balancers) != 1 {
		t.Fatalf("expected one rule and one balancer: %v", routing)
	}
	rule, balancer := rules[0], balancers[0]
	if rule["network"] != "tcp,udp" || rule["outboundTag"] != nil || rule["balancerTag"] != "rb-7" || rule["balancerTag"] != balancer["tag"] {
		t.Fatalf("invalid client routing rule: %v", rule)
	}
	if mapValue(balancer["strategy"])["type"] != "roundRobin" || balancer["fallbackTag"] != outbounds[1]["tag"] {
		t.Fatalf("unexpected strategy or fallback: %v", balancer)
	}
	probe := mapValue(config["observatory"])
	if !reflect.DeepEqual(balancer["selector"], []string{"rb-7-m-"}) || !reflect.DeepEqual(probe["subjectSelector"], balancer["selector"]) {
		t.Fatalf("balancer and probe must select the same members: %v, %v", balancer, probe)
	}
	if probe["probeURL"] != profile.probeURL || probe["probeInterval"] != "30s" || probe["enableConcurrency"] != true {
		t.Fatalf("unexpected probe settings: %v", probe)
	}
}

func TestXrayCompositeFallbackUsesFirstEligibleRoute(t *testing.T) {
	profile := xrayCompositeProfile{id: 7, fallbackHostID: 12, probeURL: "http://127.0.0.1/health", probeInterval: time.Minute}
	routes := compositeTestRoutes(t, []int{443, 8443, 9443}, false)
	routes[2].hostID = 12
	for _, tc := range []struct {
		name   string
		hostID int64
		want   int
	}{
		{"multiple ports on selected host", 12, 1},
		{"selected host filtered out", 99, 0},
		{"no preference", 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			profile.fallbackHostID = tc.hostID
			config, err := profile.roundRobin(routes)
			if err != nil {
				t.Fatal(err)
			}
			balancer := listOfMaps(mapValue(config["routing"])["balancers"])[0]
			if got, want := balancer["fallbackTag"], listOfMaps(config["outbounds"])[tc.want]["tag"]; got != want {
				t.Fatalf("fallbackTag = %v, want %v", got, want)
			}
		})
	}
}

func TestXrayCompositeRejectsIncompleteBalancer(t *testing.T) {
	profile := xrayCompositeProfile{probeURL: "http://127.0.0.1/health", probeInterval: time.Minute}
	routes := compositeTestRoutes(t, []int{443, 8443}, false)
	for _, tc := range []struct {
		name    string
		profile xrayCompositeProfile
		routes  []xrayCompositeRoute
	}{
		{"empty", profile, nil},
		{"single route", profile, routes[:1]},
		{"missing outbound", profile, []xrayCompositeRoute{routes[0], {}}},
		{"missing probe URL", xrayCompositeProfile{probeInterval: time.Minute}, routes},
		{"missing interval", xrayCompositeProfile{probeURL: profile.probeURL}, routes},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if config, err := tc.profile.roundRobin(tc.routes); err == nil || config != nil {
				t.Fatalf("expected no config and an error, got %v, %v", config, err)
			}
		})
	}
}

// Measure conversion of existing links through serialization of one profile.
// Include sizes above the service limit so the cost can be reassessed.
func BenchmarkXrayCompositeProfile(b *testing.B) {
	profile := xrayCompositeProfile{
		id: 7, name: "Auto", fallbackHostID: 2,
		probeURL: "https://www.google.com/generate_204", probeInterval: 30 * time.Second,
	}
	for _, size := range []int{8, 16, 32, 64, 128} {
		b.Run(fmt.Sprintf("%d", size), func(b *testing.B) {
			links := make([]string, size)
			for i := range links {
				links[i] = fmt.Sprintf("vless://%s@192.0.2.%d:443?encryption=none&security=tls&sni=example.com&type=ws&path=%%2Fproxy#node", compositeTestUUID, i+1)
			}
			var body string
			b.ReportAllocs()
			for b.Loop() {
				routes := make([]xrayCompositeRoute, size)
				for i, link := range links {
					_, outbound, ok := v2rayOutboundFromShareLinkForDialect(link, false)
					if !ok {
						b.Fatal("invalid benchmark link")
					}
					routes[i] = xrayCompositeRoute{hostID: int64(i + 1), outbound: outbound}
				}
				config, err := profile.roundRobin(routes)
				if err != nil {
					b.Fatal(err)
				}
				body, err = marshalPretty([]map[string]any{config})
				if err != nil {
					b.Fatal(err)
				}
			}
			b.ReportMetric(float64(len(body)), "JSON-bytes/op")
		})
	}
}
