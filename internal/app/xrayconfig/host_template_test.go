package xrayconfig

import (
	"os"
	"strings"
	"testing"
)

func TestHostXrayJSONTemplate(t *testing.T) {
	bundled, err := os.ReadFile("../../../templates/v2ray/default.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, valid := range []string{
		string(bundled),
		`{"dns":{"servers":["localhost","8.8.8.8",{"address":"https://1.1.1.1/dns-query","queryStrategy":"UseIPv4"}],"hosts":{"example.org":["127.0.0.1","::1"]}}}`,
		`{"inbounds":[{"port":1080,"tag":"local","protocol":"socks","settings":{"udp":true}}],"routing":{"rules":[{"inboundTag":["local"],"port":"80,443,8000-8090","outboundTag":"proxy"}]}}`,
		`{"outbounds":[{"protocol":"blackhole","tag":"drop"},{"protocol":"freedom","tag":"direct"}],"routing":{"balancers":[{"tag":"group","selector":["pro"],"fallbackTag":"direct"}],"rules":[{"network":"tcp","balancerTag":"group"}]}}`,
		`{"fakedns":[{"ipPool":"198.18.0.0/15","poolSize":65535}],"stats":{},"policy":{"levels":{"0":{"bufferSize":-1}}},"observatory":{"subjectSelector":["proxy"],"probeInterval":"30s"}}`,
	} {
		if _, err := ParseHostXrayJSONTemplate([]byte(valid)); err != nil {
			t.Errorf("%s: %v", valid, err)
		}
	}
}

func TestHostXrayJSONTemplateErrors(t *testing.T) {
	for _, test := range []struct{ raw, path string }{
		{`{}`, ""}, {`[]`, ""}, {`null`, ""}, {`"template"`, ""}, {`{`, ""},
		{strings.Repeat(" ", 256<<10) + `{"dns":{}}`, " exceeds"},
		{`{"typo":1}`, ".typo"},
		{`{"dns":null}`, ".dns"},
		{`{"dns":{"queryStrategy":"bogus"}}`, ".dns.queryStrategy"},
		{`{"dns":{"servers":["bad address"]}}`, ".dns.servers[0]"},
		{`{"dns":{"servers":[{"address":"1.1.1.1","port":-1}]}}`, ".dns.servers[0].port"},
		{`{"dns":{"hosts":{"example.org":false}}}`, ".dns.hosts.example.org"},
		{`{"inbounds":[0]}`, ".inbounds[0]"},
		{`{"inbounds":[{"protocol":"socks","port":2.5}]}`, ".inbounds[0].port"},
		{`{"inbounds":[{"protocol":"socks","port":1234,"settings":{"udp":1}}]}`, ".inbounds[0].settings.udp"},
		{`{"inbounds":[{"protocol":"http","port":80,"sniffing":{"enabled":"yes"}}]}`, ".inbounds[0].sniffing.enabled"},
		{`{"outbounds":[{"protocol":"unknown"}]}`, ".outbounds[0].protocol"},
		{`{"outbounds":[{"protocol":"vless","settings":{}}]}`, ".outbounds[0].settings.vnext"},
		{`{"outbounds":[{"tag":"proxy","protocol":"freedom"}]}`, ".outbounds[0].tag"},
		{`{"outbounds":[{"tag":"x","protocol":"freedom"},{"tag":"x","protocol":"blackhole"}]}`, ".outbounds[1].tag"},
		{`{"routing":{"rules":[{"network":"tcp","outboundTag":"missing"}]}}`, ".routing.rules[0].outboundTag"},
		{`{"routing":{"rules":[{"ip":["1.1.1.1/99"],"outboundTag":"proxy"}]}}`, ".routing.rules[0].ip[0]"},
		{`{"routing":{"rules":[{"domain":["regexp:["],"outboundTag":"proxy"}]}}`, ".routing.rules[0].domain[0]"},
		{`{"outbounds":[{"protocol":"freedom","streamSettings":{"sockopt":{"dialerProxy":"missing"}}}]}`, ".outbounds[0].streamSettings.sockopt.dialerProxy"},
		{`{"routing":{"rules":[{"inboundTag":["missing"],"outboundTag":"proxy"}]}}`, ".routing.rules[0].inboundTag[0]"},
		{`{"routing":{"rules":[{"outboundTag":"proxy"}]}}`, ".routing.rules[0]"},
		{`{"routing":{"rules":[{"network":"tcp","balancerTag":"unknown"}]}}`, ".routing.rules[0].balancerTag"},
		{`{"routing":{"rules":[{"port":"443-80","outboundTag":"proxy"}]}}`, ".routing.rules[0].port"},
		{`{"policy":{"levels":{"one":{}}}}`, ".policy.levels.one"},
	} {
		if _, err := ParseHostXrayJSONTemplate([]byte(test.raw)); err == nil || !strings.HasPrefix(err.Error(), "xray_json_template"+test.path) {
			t.Errorf("want error at %q, got %v for %.100s", test.path, err, test.raw)
		}
	}
}
