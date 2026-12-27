package xrayconfig

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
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
		`{"observatory":{"subjectSelector":["pro"]},"outbounds":[{"protocol":"blackhole","tag":"drop"},{"protocol":"freedom","tag":"direct"}],"routing":{"balancers":[{"tag":"group","selector":["pro"],"fallbackTag":"direct"}],"rules":[{"network":"tcp","balancerTag":"group"}]}}`,
		`{"fakedns":[{"ipPool":"198.18.0.0/15","poolSize":65535}],"stats":{},"policy":{"levels":{"0":{"bufferSize":-1}}},"observatory":{"subjectSelector":["proxy"],"probeInterval":"30s"}}`,
		`{"dns":{"hosts":{"regexp:^example[.]org$":"127.0.0.1"}},"inbounds":[{"listen":"localhost","port":10808,"protocol":"socks"}]}`,
		`{"inbounds":[{"listen":"[::1]","port":10809,"protocol":"vless","settings":{"decryption":"none"}}]}`,
		`{"burstObservatory":{"subjectSelector":["proxy"],"pingConfig":{}},"routing":{"balancers":[{"tag":"group","selector":["proxy"],"strategy":{"type":"leastLoad"}}]}}`,
		`{"outbounds":[{"protocol":"freedom","sendThrough":"origin","mux":{"enabled":true,"concurrency":-1,"xudpConcurrency":32767},"settings":{"redirect":":443","fragment":{"packets":"tlshello","length":"5-15","interval":0,"maxSplit":3}}}]}`,
		`{"outbounds":[{"protocol":"freedom","sendThrough":"::1","settings":{"redirect":"[::1]:0","fragment":{"packets":"1-3","length":1,"interval":"0-1"}}}]}`,
		`{"outbounds":[{"protocol":"socks","settings":{"servers":[{"address":"127.0.0.1","port":10808,"users":[]}]}}]}`,
		`{"outbounds":[{"protocol":"vless","settings":{"vnext":[{"address":"127.0.0.1","port":443,"users":[{"id":"11111111-1111-4111-8111-111111111111","encryption":"none"}]}]},"streamSettings":{"security":"reality","realitySettings":{"password":"AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA","shortId":"aabb","spiderX":"/"}}}]}`,
	} {
		cfg, err := ParseHostXrayJSONTemplate([]byte(valid))
		if err != nil {
			t.Errorf("%s: %v", valid, err)
			continue
		}
		if binary := os.Getenv("REBECCA_XRAY_CURRENT_TEST_BINARY"); binary != "" {
			// Supply the reserved tag without needing a live panel or a user account.
			outbounds, _ := cfg["outbounds"].([]any)
			cfg["outbounds"] = append([]any{map[string]any{"tag": "proxy", "protocol": "freedom"}}, outbounds...)
			cfg, _ = NormalizePayloadForXrayVersion(cfg, "26.9.9")
			data, err := json.Marshal(cfg)
			if err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command(binary, "run", "-test", "-format", "json", "-config", "stdin:")
			cmd.Stdin = bytes.NewReader(data)
			if output, err := cmd.CombinedOutput(); err != nil {
				t.Errorf("Xray rejected %s: %v\n%s", valid, err, output)
			}
		}
	}
}

func TestHostXrayJSONTemplateErrors(t *testing.T) {
	for _, test := range []struct{ raw, path string }{
		{`{}`, ""}, {`[]`, ""}, {`null`, ""}, {`"template"`, ""}, {`{`, ""},
		{`{"typo":1}`, ".typo"},
		{`{"dns":null}`, ".dns"},
		{`{"dns":{"queryStrategy":"bogus"}}`, ".dns.queryStrategy"},
		{`{"dns":{"servers":["bad address"]}}`, ".dns.servers[0]"},
		{`{"dns":{"servers":[{"address":"1.1.1.1","port":-1}]}}`, ".dns.servers[0].port"},
		{`{"dns":{"hosts":{"example.org":false}}}`, ".dns.hosts.example.org"},
		{`{"dns":{"hosts":{"regexp:[":"127.0.0.1"}}}`, ".dns.hosts.regexp:["},
		{`{"inbounds":[{"protocol":"socks","port":10808,"streamSettings":{"security":"reality"}}]}`, ".inbounds[0].streamSettings.security"},
		{`{"inbounds":[{"protocol":"vless","port":10808,"settings":{"decryption":"bad"}}]}`, ".inbounds[0].settings.decryption"},
		{`{"outbounds":[{"protocol":"freedom","mux":{"concurrency":65536}}]}`, ".outbounds[0].mux.concurrency"},
		{`{"outbounds":[{"protocol":"freedom","mux":{"xudpConcurrency":32768}}]}`, ".outbounds[0].mux.xudpConcurrency"},
		{`{"outbounds":[{"protocol":"freedom","streamSettings":{"network":"ws","security":"reality"}}]}`, ".outbounds[0].streamSettings.network"},
		{`{"outbounds":[{"protocol":"freedom","streamSettings":{"security":"reality","realitySettings":{"password":"bad"}}}]}`, ".outbounds[0].streamSettings.realitySettings.password"},
		{`{"outbounds":[{"protocol":"freedom","sendThrough":"example.com"}]}`, ".outbounds[0].sendThrough"},
		{`{"outbounds":[{"protocol":"freedom","settings":{"redirect":"broken"}}]}`, ".outbounds[0].settings.redirect"},
		{`{"outbounds":[{"protocol":"freedom","settings":{"redirect":"127.0.0.1:65536"}}]}`, ".outbounds[0].settings.redirect"},
		{`{"outbounds":[{"protocol":"freedom","settings":{"fragment":{"length":"bad","interval":"10-20"}}}]}`, ".outbounds[0].settings.fragment.length"},
		{`{"outbounds":[{"protocol":"freedom","settings":{"fragment":{"length":"0-2","interval":5}}}]}`, ".outbounds[0].settings.fragment.length"},
		{`{"outbounds":[{"protocol":"socks","settings":{"servers":[{"address":"localhost","port":10808},{"address":"localhost","port":10809}]}}]}`, ".outbounds[0].settings.servers"},
		{`{"outbounds":[{"protocol":"vless","settings":{"vnext":[{"address":"localhost","port":443,"users":[{"id":"a","encryption":"none"},{"id":"b","encryption":"none"}]}]}}]}`, ".outbounds[0].settings.vnext[0].users"},
		{`{"inbounds":[0]}`, ".inbounds[0]"},
		{`{"inbounds":[{"protocol":"socks","port":2.5}]}`, ".inbounds[0].port"},
		{`{"inbounds":[{"protocol":"socks","port":1234,"settings":{"udp":1}}]}`, ".inbounds[0].settings.udp"},
		{`{"inbounds":[{"protocol":"http","port":80,"sniffing":{"enabled":"yes"}}]}`, ".inbounds[0].sniffing.enabled"},
		{`{"outbounds":[{"protocol":"unknown"}]}`, ".outbounds[0].protocol"},
		{`{"outbounds":[{"protocol":"vless","settings":{}}]}`, ".outbounds[0].settings.vnext"},
		{`{"outbounds":[{"tag":"proxy","protocol":"freedom"}]}`, ".outbounds[0].tag"},
		{`{"outbounds":[{"tag":"x","protocol":"freedom"},{"tag":"x","protocol":"blackhole"}]}`, ".outbounds[1].tag"},
		{`{"routing":{"rules":[{"network":"tcp","outboundTag":"missing"}]}}`, ".routing.rules[0].outboundTag"},
		{`{"routing":{"balancers":[{"tag":"group","selector":["proxy"],"fallbackTag":"proxy"}]}}`, ".routing.balancers[0]"},
		{`{"routing":{"balancers":[{"tag":"group","selector":["proxy"],"strategy":{"type":"leastPing"}}]}}`, ".routing.balancers[0]"},
		{`{"burstObservatory":{"subjectSelector":["proxy"]}}`, ".burstObservatory.pingConfig"},
		{`{"outbounds":[{"protocol":"freedom","streamSettings":{"security":"reality"}}]}`, ".outbounds[0].streamSettings.realitySettings"},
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

func TestXrayHostTemplateAcceptsFlatOutbounds(t *testing.T) {
	for name, settings := range map[string]string{
		"vless":       `{"address":"a.example","port":443,"id":"11111111-1111-4111-8111-111111111111","encryption":"none","multiplex":{"maxInnerConns":8}}`,
		"vmess":       `{"address":"a.example","port":443,"id":"11111111-1111-4111-8111-111111111111","security":"auto"}`,
		"trojan":      `{"address":"a.example","port":443,"password":"secret"}`,
		"shadowsocks": `{"address":"a.example","port":443,"method":"aes-256-gcm","password":"secret"}`,
	} {
		raw := `{"outbounds":[{"tag":"extra","protocol":"` + name + `","settings":` + settings + `}]}`
		if _, err := ParseHostXrayJSONTemplate([]byte(raw)); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		broken := strings.Replace(raw, `"port":443,`, "", 1)
		if _, err := ParseHostXrayJSONTemplate([]byte(broken)); err == nil {
			t.Fatalf("%s: a flat outbound without a port was accepted", name)
		}
	}
}
