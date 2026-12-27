package user

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"
)

func newCompositeHysteriaService(t *testing.T) (Service, SubscriptionRenderRequest) {
	t.Helper()
	service, key := newSubscriptionClientTestService(t)
	if _, err := service.repo.db.Exec(`
		DELETE FROM service_hosts WHERE host_id NOT IN (1, 6);
		INSERT INTO hosts (id, inbound_tag, remark, address, finalmask) VALUES
			(11, 'hy', 'hy', 'hy.example', '{"quicParams":{"udpHop":{"ports":"443,8443"}}}');
		INSERT INTO service_hosts (service_id, host_id, sort) VALUES (1, 11, 1);
		UPDATE xray_config SET data = json_insert(data, '$.inbounds[#]', json('{
			"tag":"hy","protocol":"hysteria","port":"443,8443","settings":{"version":2},
			"streamSettings":{"network":"hysteria","security":"tls","tlsSettings":{"serverName":"hy.example"},"hysteriaSettings":{"version":2}}
		}'));
		INSERT INTO service_composite_hosts (id, service_id, name, strategy, monitoring, other_clients) VALUES
			(10, 1, 'Pool', 'random', '{"enabled":false}', 'omit');
		INSERT INTO service_composite_host_members (composite_id, host_id, sort, mode, options) VALUES
			(10, 1, 0, 'inherit', '{}'), (10, 11, 1, 'inherit', '{}');
	`); err != nil {
		t.Fatal(err)
	}
	return service, SubscriptionRenderRequest{Identifier: key, URL: "https://panel.example/sub/" + key, ReadOnly: true}
}

func TestCompositeHysteriaHoppingPreservesPrimaryPorts(t *testing.T) {
	service, req := newCompositeHysteriaService(t)
	if _, err := service.repo.db.Exec(`UPDATE service_composite_hosts SET show_members_in_xray = 1, other_clients = 'expand'`); err != nil {
		t.Fatal(err)
	}
	raw := compositeSubscriptionBody(t, service, req, "v2ray")
	if strings.Count(raw, "@hy.example:443,8443/") != 2 {
		t.Fatal("expected one standard hopping URI per effective port")
	}
	for _, tc := range []struct{ format, binaryEnv, hop string }{
		{"v2ray-json", "REBECCA_XRAY_STABLE_TEST_BINARY", `"ports": "443,8443"`},
		{"xray-json", "REBECCA_XRAY_CURRENT_TEST_BINARY", `"remotePorts": "443,8443"`},
	} {
		t.Run(tc.format, func(t *testing.T) {
			body := compositeSubscriptionBody(t, service, req, tc.format)
			var profiles []struct {
				Remarks   string
				Outbounds []struct {
					Protocol       string
					Settings       struct{ Port int }
					StreamSettings struct{ FinalMask json.RawMessage }
				}
			}
			if err := json.Unmarshal([]byte(body), &profiles); err != nil {
				t.Fatal(err)
			}
			var ports, standalone []int
			for _, profile := range profiles {
				for _, outbound := range profile.Outbounds {
					if outbound.Protocol != "hysteria" {
						continue
					}
					if profile.Remarks == "Pool" {
						ports = append(ports, outbound.Settings.Port)
					} else {
						standalone = append(standalone, outbound.Settings.Port)
					}
					if !strings.Contains(string(outbound.StreamSettings.FinalMask), tc.hop) {
						t.Errorf("missing hopping ports on route %d", outbound.Settings.Port)
					}
				}
			}
			if !slices.Equal(ports, []int{443, 8443}) {
				t.Fatalf("Hysteria primary ports = %v, want [443 8443]", ports)
			}
			if !slices.Equal(standalone, []int{443, 443}) {
				t.Fatalf("standalone ports %v must still use the URI's first hopping port", standalone)
			}
			if binary := os.Getenv(tc.binaryEnv); binary != "" {
				assertOfficialXraySubscription(t, binary, body)
			}
		})
	}
}

func TestCompositeHysteriaOmitBeforeShareLinkGeneration(t *testing.T) {
	service, req := newCompositeHysteriaService(t)
	db := service.repo.db
	// Xray accepts multiple pins. A standard Hysteria 2 share URI only accepts one.
	pins := strings.Repeat("a", 64) + "," + strings.Repeat("b", 64)
	if _, err := db.Exec("UPDATE hosts SET pinned_peer_cert_sha256 = ? WHERE id = 11", pins); err != nil {
		t.Fatal(err)
	}
	for _, client := range []string{"v2ray", "info", "html", "clash", "clash-meta", "sing-box", "outline"} {
		body := compositeSubscriptionBody(t, service, req, client)
		if !strings.Contains(body, "ss.example.com") || strings.Contains(body, "hy.example") || strings.Contains(body, "edge.example.com") {
			t.Errorf("%s: expected only the unrelated Shadowsocks host", client)
		}
	}
	// A second group can still make the same member visible.
	if _, err := db.Exec(`
		INSERT INTO service_composite_hosts (id, service_id, name, sort, strategy, monitoring, other_clients)
			VALUES (12, 1, 'Shared', 1, 'random', '{"enabled":false}', 'expand');
		INSERT INTO service_composite_host_members (composite_id, host_id, sort, mode, options)
			VALUES (12, 6, 0, 'inherit', '{}'), (12, 11, 1, 'inherit', '{}');
	`); err != nil {
		t.Fatal(err)
	}
	req.ClientType = "v2ray"
	response, err := service.RenderSubscription(t.Context(), req)
	if err == nil || !strings.Contains(err.Error(), "pinSHA256") || len(response.Body) != 0 {
		t.Fatalf("expected visible member's pin error and no partial links, got %v", err)
	}
}

func TestCompositeHysteriaXrayCertificatePins(t *testing.T) {
	first, second := strings.Repeat("a", 64), strings.Repeat("b", 64)
	want := first + "," + second
	for _, tc := range []struct {
		name, pins string
		explicit   bool
	}{
		{"inherited", want, false},
		{"explicit", strings.Repeat("AA:", 31) + "AA~" + second, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			service, req := newCompositeHysteriaService(t)
			db := service.repo.db
			if _, err := db.Exec("UPDATE hosts SET pinned_peer_cert_sha256 = ? WHERE id = 11", tc.pins); err != nil {
				t.Fatal(err)
			}
			wantStandalone := 0
			if tc.explicit {
				wantStandalone = 2
				if _, err := db.Exec(`
					UPDATE service_composite_hosts SET show_members_in_xray = 1;
					UPDATE service_composite_host_members SET mode = 'pairs',
						options = '{"pairs":[{"address":"hy.example","sni":"hy.example"}]}'
						WHERE host_id = 11;`); err != nil {
					t.Fatal(err)
				}
			}
			for _, client := range []struct{ format, binaryEnv string }{
				{"v2ray-json", "REBECCA_XRAY_STABLE_TEST_BINARY"},
				{"xray-json", "REBECCA_XRAY_CURRENT_TEST_BINARY"},
			} {
				body := compositeSubscriptionBody(t, service, req, client.format)
				var profiles []map[string]any
				if err := json.Unmarshal([]byte(body), &profiles); err != nil {
					t.Fatal(err)
				}
				var members, standalone int
				for _, profile := range profiles {
					for _, out := range listOfMaps(profile["outbounds"]) {
						if out["protocol"] != "hysteria" {
							continue
						}
						tls := mapValue(mapValue(out["streamSettings"])["tlsSettings"])
						if got := tls["pinnedPeerCertSha256"]; got != want {
							t.Fatalf("%s: certificate pins = %v, want %s", client.format, got, want)
						}
						if profile["remarks"] == "Pool" {
							members++
						} else {
							standalone++
						}
					}
				}
				if members != 2 || standalone != wantStandalone {
					t.Fatalf("%s: got %d Hysteria members and %d standalone routes", client.format, members, standalone)
				}
				if binary := os.Getenv(client.binaryEnv); binary != "" {
					assertOfficialXraySubscription(t, binary, body)
				}
			}
			if _, err := service.ConfigLinks(t.Context(), ConfigLinksRequest{UserID: 1}); err == nil || !strings.Contains(err.Error(), "pinSHA256") {
				t.Fatalf("ordinary share links must still reject multiple pins: %v", err)
			}
		})
	}
}
