package user

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/rebeccapanel/rebecca/internal/app/compositehost"
)

func TestXrayCompositeTemplateRouting(t *testing.T) {
	group := compositehost.Group{ID: new(int64(7)), Strategy: compositehost.StrategyRandom}
	routes := compositeTestRoutes(t, []int{443, 8443}, false)
	for _, tc := range []struct {
		name, first, last string
		wantRules         int
		wantLastNetwork   string
	}{
		{"append default", `"port":53`, `"domain":["example.org"]`, 4, "tcp,udp"},
		{"reuse proxy default", `"ip":["127.0.0.1"]`, `"network":"tcp,udp"`, 3, "tcp,udp"},
		{"single network", `"network":"udp"`, `"network":"tcp","port":443`, 4, "tcp,udp"},
		{"single proxy network", `"network":"udp","port":53`, `"network":"tcp"`, 4, "tcp,udp"},
		{"split defaults", `"network":"udp"`, `"network":"tcp"`, 3, "tcp"},
		{"network whitespace", `"network":"udp"`, `"network":"udp, tcp"`, 4, "tcp,udp"},
		{"array keeps commas", `"network":"udp"`, `"network":["tcp,udp"]`, 4, "tcp,udp"},
		{"split port defaults", `"port":"1-1023,5000-65535"`, `"network":"tcp,udp","port":"1024-4999"`, 3, "tcp,udp"},
		{"uncovered port", `"port":"1-1023,5000-65535"`, `"port":"1024-4998"`, 4, "tcp,udp"},
		{"VLESS route excludes zero", `"network":"udp"`, `"vlessRoute":"1-65535"`, 4, "tcp,udp"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			template := jsonMap(`{
				"outbounds":[{"tag":"direct","protocol":"freedom"},{"tag":"block","protocol":"blackhole"}],
				"routing":{
					"domainStrategy":"IPIfNonMatch",
					"balancers":[{"tag":"local","selector":["direct"]}],
					"rules":[
						{` + tc.first + `,"balancerTag":"local"},
						{"network":"tcp,udp","protocol":["bittorrent"],"outboundTag":"block"},
						{` + tc.last + `,"outboundTag":"proxy","ruleTag":"custom"}
					]
				}
			}`)
			config, err := buildXrayCompositeProfile(template, group, routes)
			if err != nil {
				t.Fatal(err)
			}
			outbounds := listOfMaps(config["outbounds"])
			if len(outbounds) != 4 || outbounds[0]["tag"] != "rb-7-m-000001" || outbounds[2]["tag"] != "direct" || outbounds[3]["tag"] != "block" {
				t.Fatal("expected members first, followed by template outbounds in order")
			}
			routing := mapValue(config["routing"])
			balancers, rules := listOfMaps(routing["balancers"]), listOfMaps(routing["rules"])
			if routing["domainStrategy"] != "IPIfNonMatch" || len(balancers) != 2 || balancers[0]["tag"] != "local" {
				t.Fatalf("lost template routing: %v", routing)
			}
			if len(rules) != tc.wantRules || rules[0]["balancerTag"] != "local" || rules[1]["outboundTag"] != "block" ||
				rules[2]["ruleTag"] != "custom" || rules[2]["outboundTag"] != nil || rules[2]["balancerTag"] != "rb-7" ||
				rules[tc.wantRules-1]["balancerTag"] != "rb-7" || rules[tc.wantRules-1]["network"] != tc.wantLastNetwork {
				t.Fatalf("unexpected routing rules: %v", rules)
			}
		})
	}
}

func TestXrayCompositeTemplatePartiallyShadowedDefault(t *testing.T) {
	for _, field := range []string{`"network":"tcp"`, `"port":"80,443"`, `"network":"tcp,udp"`} {
		template := jsonMap(`{"routing":{"rules":[
			{` + field + `,"outboundTag":"proxy"},
			{"network":"tcp,udp","outboundTag":"direct"}
		]}}`)
		if err := mergeCompositeRouting(template, "rb-7", "rb-7-m-"); err != nil {
			t.Fatalf("%s: %v", field, err)
		}
		rules := listOfMaps(mapValue(template["routing"])["rules"])
		if len(rules) != 2 || rules[0]["balancerTag"] != "rb-7" || rules[1]["outboundTag"] != "direct" {
			t.Fatalf("unexpected routing rules: %v", rules)
		}
	}
}

func TestXrayCompositeTemplateLocalOSRequiresCurrent(t *testing.T) {
	group := compositehost.Group{ID: new(int64(7)), Strategy: compositehost.StrategyRandom}
	routes := compositeTestRoutes(t, []int{443, 8443}, false)
	template := jsonMap(`{"routing":{"rules":[
		{"network":"tcp,udp","localOS":["android"],"outboundTag":"direct"}
	]}}`)
	if _, err := buildXrayCompositeProfileForDialect(template, group, routes, false); err == nil || !strings.Contains(err.Error(), "localOS") {
		t.Fatalf("stable Xray ignores localOS, got %v", err)
	}
	profile, err := buildXrayCompositeProfileForDialect(template, group, routes, true)
	if err != nil {
		t.Fatal(err)
	}
	rules := listOfMaps(mapValue(profile["routing"])["rules"])
	if len(rules) != 2 || rules[0]["localOS"] == nil || rules[0]["outboundTag"] != "direct" || rules[1]["balancerTag"] != "rb-7" {
		t.Fatalf("unexpected current routing rules: %v", rules)
	}
}

func TestXrayCompositeTemplateFirstNetworkRuleWins(t *testing.T) {
	template := jsonMap(`{"routing":{"rules":[
		{"network":"tcp","outboundTag":"proxy"},
		{"network":"tcp","outboundTag":"direct"},
		{"network":"udp","outboundTag":"block"}
	]}}`)
	if err := mergeCompositeRouting(template, "rb-7", "rb-7-m-"); err != nil {
		t.Fatal(err)
	}
	rules := listOfMaps(mapValue(template["routing"])["rules"])
	if len(rules) != 3 || rules[0]["balancerTag"] != "rb-7" || rules[1]["outboundTag"] != "direct" || rules[2]["outboundTag"] != "block" {
		t.Fatalf("unexpected routing rules: %v", rules)
	}
}

func TestXrayCompositeTemplateConflicts(t *testing.T) {
	group := compositehost.Group{ID: new(int64(7)), Strategy: compositehost.StrategyRandom}
	routes := compositeTestRoutes(t, []int{443, 8443}, false)
	for _, tc := range []struct{ name, template, want string }{
		{"script", `{"routing":{"script":"foo"}}`, "routing.script"},
		{"observatory", `{"observatory":{}}`, "observatory"},
		{"burst", `{"burstObservatory":{}}`, "burstObservatory"},
		{"outbound", `{"outbounds":[{"tag":"rb-7-m-private"}]}`, "conflicts"},
		{"duplicate proxy", `{"outbounds":[{"tag":"proxy"}]}`, "conflicts"},
		{"chain", `{"outbounds":[{"streamSettings":{"sockopt":{"dialerProxy":"proxy"}}}]}`, "single proxy"},
		{"balancer", `{"routing":{"balancers":[{"tag":"rb-7","selector":["direct"]}]}}`, "conflicts"},
		{"fallback", `{"routing":{"balancers":[{"tag":"old","selector":["direct"],"fallbackTag":"proxy"}]}}`, "conflicts"},
		{"short selector", `{"routing":{"balancers":[{"selector":["rb-"]}]}}`, "overlaps"},
		{"long selector", `{"routing":{"balancers":[{"selector":["rb-7-m-000"]}]}}`, "overlaps"},
		{"empty selector", `{"routing":{"balancers":[{"selector":["direct",""]}]}}`, "empty selector"},
		{"two targets", `{"routing":{"rules":[{"outboundTag":"proxy","balancerTag":"other","port":53}]}}`, "conflicting"},
		{"missing condition", `{"routing":{"rules":[{"outboundTag":"proxy"}]}}`, "no effective conditions"},
		{"no effective conditions", `{"routing":{"rules":[{"type":"field","ip":[],"domain":[],"outboundTag":"proxy"}]}}`, "no effective conditions"},
		{"default direct", `{"routing":{"rules":[{"network":"tcp,udp","outboundTag":"direct"}]}}`, "catch-all"},
		{"split defaults to direct", `{"routing":{"rules":[
			{"network":"tcp","outboundTag":"direct"},
			{"network":"udp","outboundTag":"direct"}
		]}}`, "catch-all"},
		{"split default", `{"routing":{"rules":[
			{"network":"tcp","outboundTag":"direct"},
			{"network":"udp","outboundTag":"block"}
		]}}`, "catch-all"},
		{"shadowed proxy", `{"routing":{"rules":[
			{"network":"UDP","port":"1-65535","outboundTag":"direct"},
			{"network":"udp","outboundTag":"proxy"},
			{"network":["TCP"],"domain":[],"balancerTag":"local"},
			{"network":"tcp,udp","outboundTag":"proxy"}
		]}}`, "catch-all"},
		{"empty conditions", `{"routing":{"rules":[{"network":"UDP,TCP","ip":[],"domain":[],"attrs":{},"outboundTag":"block"}]}}`, "catch-all"},
		{"full ports", `{"routing":{"rules":[{"port":"1-65535","outboundTag":"direct"}]}}`, "catch-all"},
		{"combined port ranges", `{"routing":{"rules":[{"port":"1024-65535, 1-1024","outboundTag":"direct"}]}}`, "catch-all"},
		{"invalid port range", `{"routing":{"rules":[{"port":"1,2-65536","outboundTag":"direct"}]}}`, "invalid port range"},
		{"complementary defaults", `{"routing":{"rules":[
			{"network":"tcp","outboundTag":"direct"},
			{"port":"1-1023,2000-65535","outboundTag":"direct"},
			{"port":"443,2000","outboundTag":"proxy"},
			{"network":"udp","port":"1024-1999","outboundTag":"block"}
		]}}`, "catch-all"},
		{"second DNS pass", `{"routing":{"domainStrategy":"IPIfNonMatch","rules":[{"ip":["127.0.0.1"],"outboundTag":"direct"}]}}`, "IPIfNonMatch"},
		{"bad rule", `{"routing":{"rules":[null]}}`, "routing.rules[0]"},
		{"bad list", `{"outbounds":{}}`, "outbounds"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var template map[string]any
			if err := json.Unmarshal([]byte(tc.template), &template); err != nil {
				t.Fatal(err)
			}
			config, err := buildXrayCompositeProfile(template, group, routes)
			if config != nil || err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected no config and an error containing %q, got %v, %v", tc.want, config, err)
			}
		})
	}
}
