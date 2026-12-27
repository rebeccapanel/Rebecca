package api

import (
	"encoding/json"
	"testing"
)

func TestHostFinalMaskClientSettings(t *testing.T) {
	for name, payload := range map[string]string{
		"XMC":                    `{"tcp":[{"type":"xmc","settings":{"hostname":"play.example"}}]}`,
		"UDP hop":                `{"udp":[{"type":"udphop","settings":{"mode":"intervalLocal,perConnRemote","interval":"5-15","remoteIPs":["198.51.100.1","2001:db8::/64"],"remotePorts":"443,1500-1600"}}]}`,
		"QUIC flags":             `{"quicParams":{"disableGSO":true,"disableChromeParrot":false,"brutalDisableLossCompensation":true}}`,
		"Realm options":          `{"udp":[{"type":"realm","settings":{"ipMode":"v6","portMapping":{"enabled":true,"timeout":5,"lifetime":120}}}]}`,
		"XDNS":                   `{"udp":[{"type":"xdns","settings":{"domains":[{"names":["test.example"],"types":[1,5,16,28],"edns0":1232,"lenLimit":250,"labelLimit":53}],"resolvers":[{"addrs":["udp://192.0.2.1:53","tcp://dns.example","https://resolver.example/dns-query"],"worker":5,"tlsConfig":{"alpn":["h3"]},"quicConfig":{"disableGSO":true}}],"extraPoll":3}}]}`,
		"XDNS inherited domains": `{"udp":[{"type":"xdns","settings":{"resolvers":[{"addrs":["192.0.2.1"]}]}}]}`,
	} {
		t.Run(name, func(t *testing.T) {
			var value map[string]any
			if err := json.Unmarshal([]byte(payload), &value); err != nil {
				t.Fatal(err)
			}
			if err := validateHostFinalMask(value); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestHostFinalMaskRejectsInvalidClientFields(t *testing.T) {
	for name, payload := range map[string]string{
		"XMC account":            `{"tcp":[{"type":"xmc","settings":{"yggdrasil":{"username":"admin"}}}]}`,
		"XMC shared channel":     `{"tcp":[{"type":"xmc","settings":{"dataChannel":"x:a"}}]}`,
		"source filter":          `{"udp":[{"type":"filter","settings":{"blockedSourceIPs":["192.0.2.0/24"]}}]}`,
		"QUIC server flag":       `{"quicParams":{"disableStatelessReset":false}}`,
		"QUIC flag type":         `{"quicParams":{"disableGSO":"true"}}`,
		"QUIC decimal rate":      `{"quicParams":{"brutalUp":"512 kbps"}}`,
		"hop mode":               `{"udp":[{"type":"udphop","settings":{"mode":"local"}}]}`,
		"hop placement":          `{"udp":[{"type":"header-custom"},{"type":"udphop","settings":{"mode":"intervalLocal"}}]}`,
		"hop interval":           `{"udp":[{"type":"udphop","settings":{"mode":"intervalRemote","interval":"0-10"}}]}`,
		"hop IP":                 `{"udp":[{"type":"udphop","settings":{"mode":"intervalRemote","remoteIPs":["198.51.100.1/44"]}}]}`,
		"hop ports":              `{"udp":[{"type":"udphop","settings":{"mode":"intervalRemote","remotePorts":"5-0"}}]}`,
		"Realm mode":             `{"udp":[{"type":"realm","settings":{"ipMode":"ipv6"}}]}`,
		"Realm timeout":          `{"udp":[{"type":"realm","settings":{"portMapping":{"timeout":-1}}}]}`,
		"XDNS extraPoll":         `{"udp":[{"type":"xdns","settings":{"resolvers":[{"addrs":["8.8.8.8"]}],"extraPoll":4}}]}`,
		"XDNS record":            `{"udp":[{"type":"xdns","settings":{"domains":[{"names":["a.example"],"types":[2]}],"resolvers":[{"addrs":["8.8.8.8"]}]}}]}`,
		"XDNS resolver worker":   `{"udp":[{"type":"xdns","settings":{"resolvers":[{"addrs":["dns.example"],"worker":-3}]}}]}`,
		"XDNS HTTPS without TLS": `{"udp":[{"type":"xdns","settings":{"resolvers":[{"addrs":["https://dns.example/dns-query"]}]}}]}`,
		"XDNS QUIC":              `{"udp":[{"type":"xdns","settings":{"resolvers":[{"addrs":["dns.example"],"quicConfig":{"congestion":"brutal"}}]}}]}`,
	} {
		t.Run(name, func(t *testing.T) {
			var value map[string]any
			if err := json.Unmarshal([]byte(payload), &value); err != nil {
				t.Fatal(err)
			}
			if err := validateHostFinalMask(value); err == nil {
				t.Fatal("invalid client mask was accepted")
			}
		})
	}
}
