package user

import (
	"encoding/base64"
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

func newCompositeSubscriptionTestService(t *testing.T) (Service, SubscriptionRenderRequest) {
	t.Helper()
	service, _ := newCompositeRoutesTestService(t)
	// Leave only members of Edge pool so omit must handle an empty subscription.
	if _, err := service.repo.db.Exec(`
		DELETE FROM service_hosts WHERE service_id = 1 AND host_id NOT IN (1, 6, 7, 8);
		UPDATE subscription_settings SET client_routing_rules = '[{"pattern":"^Happ/","result":"happ"}]';
	`); err != nil {
		t.Fatal(err)
	}
	var key string
	if err := service.repo.db.QueryRow(`SELECT credential_key FROM users WHERE id = 1`).Scan(&key); err != nil {
		t.Fatal(err)
	}
	return service, SubscriptionRenderRequest{Identifier: key, URL: "https://panel.example/sub/" + key, ReadOnly: true}
}

func compositeSubscriptionBody(t *testing.T, service Service, req SubscriptionRenderRequest, client string) string {
	t.Helper()
	switch client {
	case "info":
		info, err := service.SubscriptionInfo(t.Context(), req)
		if err != nil {
			t.Fatal(err)
		}
		return strings.Join(info["user"].(UserDetail).Links, "\n")
	case "html":
		req.Accept = "text/html"
	case "auto-happ":
		req.UserAgent = "Happ/1.63.1"
	case "auto-raw":
		req.UserAgent = "OtherClient/1"
	default:
		req.ClientType = client
	}
	response, err := service.RenderSubscription(t.Context(), req)
	if err != nil {
		t.Fatalf("%s: %v", client, err)
	}
	if response.Status != 200 {
		t.Fatalf("%s: status = %d", client, response.Status)
	}
	if client == "v2ray" || client == "auto-raw" {
		decoded, err := base64.StdEncoding.DecodeString(string(response.Body))
		if err != nil {
			t.Fatal(err)
		}
		return string(decoded)
	}
	return string(response.Body)
}

func TestCompositeSubscriptionCustomFormats(t *testing.T) {
	service, req := newCompositeSubscriptionTestService(t)
	for _, client := range []string{"xray-json", "v2ray-json", "happ", "incy", "auto-happ"} {
		t.Run(client, func(t *testing.T) {
			body := compositeSubscriptionBody(t, service, req, client)
			var configs []struct {
				Remarks   string
				Outbounds []json.RawMessage
				Routing   struct{ Balancers []json.RawMessage }
			}
			if err := json.Unmarshal([]byte(body), &configs); err != nil {
				t.Fatal(err)
			}
			if len(configs) != 1 || configs[0].Remarks != "Edge pool" || len(configs[0].Outbounds) != 3 || len(configs[0].Routing.Balancers) != 1 {
				t.Fatal("expected one balanced profile with two explicit addresses and one inherited member")
			}
			for _, hidden := range []string{"disabled.example.com", "hidden.example.com", "private.example.com"} {
				if strings.Contains(body, hidden) {
					t.Fatalf("profile exposed %s", hidden)
				}
			}
		})
	}
}

func TestCompositeSubscriptionOtherFormats(t *testing.T) {
	service, req := newCompositeSubscriptionTestService(t)
	for _, policy := range []string{"omit", "expand"} {
		if _, err := service.repo.db.Exec(`UPDATE service_composite_hosts SET other_clients = ? WHERE id = 10`, policy); err != nil {
			t.Fatal(err)
		}
		for _, client := range []string{"v2ray", "auto-raw", "html", "info", "clash", "clash-meta", "sing-box", "outline"} {
			t.Run(policy+"/"+client, func(t *testing.T) {
				body := compositeSubscriptionBody(t, service, req, client)
				if strings.Contains(body, "Edge pool") || strings.Contains(body, "balancers") {
					t.Fatal("ordinary client received the composite profile")
				}
				if policy == "expand" {
					hasVLESS := strings.Contains(body, "edge.example.com") || strings.Contains(body, "second.example.com")
					if !strings.Contains(body, "ss.example.com") || hasVLESS != (client != "outline") {
						t.Fatal("expected ordinary members supported by this format")
					}
					return
				}
				switch client {
				case "clash", "clash-meta":
					for _, want := range []string{"proxies: []", "proxy-groups: []", "MATCH,REJECT"} {
						if !strings.Contains(body, want) {
							t.Fatalf("missing %q in empty subscription", want)
						}
					}
				case "sing-box", "outline":
					var config struct {
						Outbounds, Servers []json.RawMessage
						Route              struct{ Rules []struct{ Action string } }
					}
					if err := json.Unmarshal([]byte(body), &config); err != nil {
						t.Fatal(err)
					}
					if client == "sing-box" && (config.Outbounds == nil || len(config.Outbounds) != 0 ||
						len(config.Route.Rules) != 1 || config.Route.Rules[0].Action != "reject") {
						t.Fatal("empty sing-box subscription needs an empty outbound list and a reject rule")
					}
					if client == "outline" && (config.Servers == nil || len(config.Servers) != 0) {
						t.Fatal("empty Outline subscription needs an empty servers array")
					}
				case "html":
					if !strings.Contains(body, "<html>") || strings.Contains(body, "vless://") || strings.Contains(body, "ss://") {
						t.Fatal("expected subscription page with no member links")
					}
				default:
					if body != "" {
						t.Fatal("expected no ordinary links")
					}
				}
			})
		}
	}
}

func TestCompositeSubscriptionPlaceholderSkipsGroups(t *testing.T) {
	service, req := newCompositeSubscriptionTestService(t)
	// A stale explicit address would fail rendering an active subscription.
	if _, err := service.repo.db.Exec(`
		UPDATE hosts SET address_options = NULL WHERE id = 1;
		UPDATE users SET status = 'disabled' WHERE id = 1;
		UPDATE subscription_settings SET subscription_placeholder_enabled = 1, subscription_placeholder_remark = 'Blocked';
	`); err != nil {
		t.Fatal(err)
	}
	for _, client := range []string{"xray-json", "auto-happ"} {
		var profiles []struct{ Remarks string }
		body := compositeSubscriptionBody(t, service, req, client)
		if err := json.Unmarshal([]byte(body), &profiles); err != nil || len(profiles) != 1 || profiles[0].Remarks != "Blocked" ||
			strings.Contains(body, "balancers") || strings.Contains(body, "example.com") {
			t.Fatalf("%s did not return just the placeholder: %v", client, err)
		}
	}
}

func TestCompositeSubscriptionExplicitRouteKeepsHostPosition(t *testing.T) {
	service, req := newCompositeSubscriptionTestService(t)
	db := service.repo.db
	// My Hosts order is an unrelated placeholder, the explicit member, then
	// Shadowsocks. Only the explicit member has a usable route in Edge pool.
	if _, err := db.Exec(`
		INSERT INTO hosts (id, inbound_tag, remark, address) VALUES (12, 'vless-main', 'Placeholder', 'x');
		INSERT INTO service_hosts (service_id, host_id, sort) VALUES (1, 12, 8);
		UPDATE admin_host_preferences SET sort = 4 WHERE admin_id = 1 AND host_id = 6;
		INSERT INTO admin_host_preferences (admin_id, host_id, sort, enabled) VALUES (1, 12, 0, 1);
		DELETE FROM service_composite_host_members WHERE composite_id = 10 AND host_id = 6;
		UPDATE service_composite_host_members SET options = '{"pairs":[{"address":"second.example.com","sni":"edge.example.com"}]}'
			WHERE composite_id = 10 AND host_id = 1;
	`); err != nil {
		t.Fatal(err)
	}
	// Select "x" for the ordinary address in the current rotation window.
	ttl := int64(86400)
	first, second := "x", "second.example.com"
	if selectHostRotationValue(1, "address", first, []string{second}, "ttl", &ttl) != first {
		first, second = second, first
	}
	if _, err := db.Exec(`UPDATE hosts SET address = ?, address_options = json_array(?),
		address_selection_mode = 'ttl', address_ttl_seconds = ? WHERE id = 1`, first, second, ttl); err != nil {
		t.Fatal(err)
	}
	user, err := service.resolveSubscriptionUser(t.Context(), req)
	if err != nil {
		t.Fatal(err)
	}
	for _, reverse := range []bool{false, true} {
		config := subscriptionClientConfigs["xray-json"]
		config.Reverse = reverse
		body, err := service.generateSubscriptionConfig(t.Context(), user, config, "")
		if err != nil {
			t.Fatal(err)
		}
		var profiles []struct{ Remarks string }
		if err := json.Unmarshal([]byte(body), &profiles); err != nil {
			t.Fatal(err)
		}
		if reverse {
			slices.Reverse(profiles)
		}
		if len(profiles) != 2 || profiles[0].Remarks != "Edge pool" || profiles[1].Remarks != "ss-edge" || !strings.Contains(body, "second.example.com") {
			t.Fatalf("reverse=%v: expected Edge pool and ss-edge in host order, got %v", reverse, profiles)
		}
	}
}

func TestCompositeSubscriptionOverlappingGroups(t *testing.T) {
	service, req := newCompositeSubscriptionTestService(t)
	if _, err := service.repo.db.Exec(`
		INSERT INTO hosts (id, inbound_tag, remark, address) VALUES (12, 'ss-http', 'Single', 'single.example.com');
		INSERT INTO service_hosts (service_id, host_id, sort) VALUES (1, 12, 8);
		INSERT INTO service_composite_hosts (id, service_id, name, sort, strategy, monitoring)
			VALUES (12, 1, 'Backup', 1, 'random', '{"enabled":false}');
		INSERT INTO service_composite_host_members (composite_id, host_id, sort, mode, options)
			VALUES (12, 6, 0, 'inherit', '{}'), (12, 1, 1, 'inherit', '{}');
	`); err != nil {
		t.Fatal(err)
	}
	// Either profile can request individual links. Showing them in both
	// profiles must still produce only one ordinary link per host.
	for _, tc := range []struct {
		show  bool
		other string
	}{
		{false, "omit"}, {true, "omit"}, {false, "expand"}, {true, "expand"},
	} {
		both := tc.show && tc.other == "expand"
		if _, err := service.repo.db.Exec(`UPDATE service_composite_hosts SET show_members_in_xray = ?, other_clients = ?
			WHERE service_id = 1 AND (id = 12 OR ?)`, tc.show, tc.other, both); err != nil {
			t.Fatal(err)
		}
		want := []string{"Edge pool", "Backup", "Single"}
		if tc.show {
			want = []string{"Edge pool", "Backup", "ss-edge", "personal", "Single"}
		}
		for _, client := range []string{"xray-json", "auto-happ"} {
			var configs []struct{ Remarks string }
			body := compositeSubscriptionBody(t, service, req, client)
			if err := json.Unmarshal([]byte(body), &configs); err != nil {
				t.Fatal(err)
			}
			var names []string
			for _, config := range configs {
				names = append(names, config.Remarks)
			}
			if !slices.Equal(names, want) {
				t.Fatalf("%s %+v: profiles = %v, want %v", client, tc, names, want)
			}
		}
		for _, client := range []string{"v2ray", "auto-raw"} {
			raw := strings.Split(compositeSubscriptionBody(t, service, req, client), "\n")
			if tc.other == "expand" {
				if len(raw) != 3 || !strings.Contains(raw[0], "ss.example.com") || !strings.HasSuffix(raw[1], "#personal") {
					t.Fatalf("%s %+v: expected each member once in My Hosts order", client, tc)
				}
			} else if len(raw) != 1 {
				t.Fatalf("%s %+v: expected only the ungrouped host", client, tc)
			}
			if !strings.Contains(raw[len(raw)-1], "single.example.com") {
				t.Fatalf("%s %+v: ungrouped host missing", client, tc)
			}
		}
	}
}
