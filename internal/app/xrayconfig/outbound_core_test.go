package xrayconfig

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// Optional source-build integration check. Use a separate binary for each
// generation so a permissive parser cannot mask a missing downgrade.
func TestOutboundCoreCompatibility(t *testing.T) {
	payload := formatPayload(t, `{"outbounds":[
 {"tag":"direct","protocol":"direct","settings":{"domainStrategy":"UseIP"}},
 {"tag":"block","protocol":"block","settings":{"response":{"type":"http"}}},
 {"tag":"dns","protocol":"dns","settings":{"rewriteNetwork":"udp","rewriteAddress":"127.0.0.1","rewritePort":5353}},
 {"tag":"vless","protocol":"vless","settings":{"address":"127.0.0.1","port":443,"id":"01234567-89ab-cdef-0123-456789abcdef","encryption":"none","multiplex":{"maxInnerConns":8,"xudpMaxInnerConns":4,"maxReuseTimes":32}}},
 {"tag":"vmess","protocol":"vmess","settings":{"address":"127.0.0.1","port":443,"id":"01234567-89ab-cdef-0123-456789abcdef","security":"auto"}},
 {"tag":"ss","protocol":"shadowsocks","settings":{"address":"127.0.0.1","port":443,"password":"test","method":"aes-128-gcm","ivCheck":true}},
 {"tag":"trojan","protocol":"trojan","settings":{"address":"127.0.0.1","port":443,"password":"test"},"streamSettings":{"network":"tcp","security":"tls","tlsSettings":{"serverName":"localhost"}}},
 {"tag":"socks","protocol":"socks","settings":{"address":"127.0.0.1","port":1080,"user":"u","pass":"p"}},
 {"tag":"http","protocol":"http","settings":{"address":"127.0.0.1","port":8080,"user":"u","pass":"p","headers":{"X-Test":"1"}}},
 {"tag":"legacy","protocol":"vless","settings":{"vnext":[{"address":"127.0.0.1","port":443,"users":[{"id":"01234567-89ab-cdef-0123-456789abcdef","encryption":"none"}]}]}}
 ]}`)
	for version, env := range map[string]string{"25.8.29": "XRAY_BIN_25829", "26.11.9": "XRAY_BIN_26119", "26.12.22": "XRAY_BIN"} {
		t.Run(version, func(t *testing.T) {
			binary := os.Getenv(env)
			if binary == "" {
				t.Skip("set " + env + " to test this release")
			}
			source := deepCopyMap(payload)
			if version != "25.8.29" {
				source["outbounds"] = append(source["outbounds"].([]any),
					formatPayload(t, `{"tag":"drive","protocol":"vless","settings":{"address":"127.0.0.1","port":443,"id":"01234567-89ab-cdef-0123-456789abcdef","encryption":"mlkem768x25519plus.native.1rtt.AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"},"streamSettings":{"network":"xdrive","xdriveSettings":{"service":"local","remoteFolder":"test"}}}`),
					formatPayload(t, `{"tag":"masque","protocol":"masque","settings":{"address":"127.0.0.1","port":443},"streamSettings":{"network":"masque","security":"tls","masqueSettings":{"host":"example.com"}}}`))
			}
			normalized, _ := NormalizePayloadForXrayVersion(source, version)
			data, err := json.Marshal(normalized)
			if err != nil {
				t.Fatal(err)
			}
			file := filepath.Join(t.TempDir(), "outbounds.json")
			if err := os.WriteFile(file, data, 0600); err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			defer cancel()
			if output, err := exec.CommandContext(ctx, binary, "run", "-test", "-c", file).CombinedOutput(); err != nil {
				t.Fatalf("%v: %s", err, output)
			}
		})
	}
}
