package user

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestCompositeSubscriptionFallbackAfterMyHostsFiltering(t *testing.T) {
	service, key := newSubscriptionClientTestService(t)
	const otherKey = "abcdef0123456789abcdef0123456789"
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := service.repo.db.Exec(query, args...); err != nil {
			t.Fatal(err)
		}
	}
	// Both admins use the same service. Only the owner has personalized its
	// order, putting the fallback first. Host 6 stays outside the group.
	exec(`
		INSERT INTO admins (id, username) VALUES (2, 'other');
		INSERT INTO users (id, username, credential_key, status, created_at, service_id, admin_id)
			VALUES (2, 'bob', ?, 'active', '2026-07-01 10:00:00', 1, 2);
		INSERT INTO user_credentials (user_id, type, settings)
			VALUES (2, 'vless', '{"id":"22222222-2222-4222-8222-222222222222"}');
		UPDATE xray_config SET data = json_set(data, '$.inbounds[0].port', '8443,443') WHERE id = 1;
		UPDATE hosts SET port = 9443, address_options = '["192.0.2.3"]', sni_options = '["selected.example"]' WHERE id = 1;
		INSERT INTO hosts (id, inbound_tag, remark, address, port) VALUES
			(7, 'vless-main', 'fallback', 'fallback.example', NULL), (8, 'vless-main', 'last', 'last.example', 10443);
		DELETE FROM service_hosts WHERE host_id NOT IN (1, 6);
		INSERT INTO service_hosts (service_id, host_id, sort) VALUES (1, 7, 1), (1, 8, 2);
		INSERT INTO admin_host_preferences (admin_id, host_id, sort, enabled) VALUES (1, 7, 0, 1), (1, 1, 1, 1), (1, 8, 2, 1);
		INSERT INTO service_composite_hosts (id, service_id, name, strategy, fallback_host_id, monitoring)
			VALUES (10, 1, 'Edge pool', 'roundRobin', 7, '{"enabled":true,"url":"https://example.com/health","interval_seconds":30}');
		INSERT INTO service_composite_host_members (composite_id, host_id, sort, mode, options) VALUES
			(10, 1, 0, 'pairs', '{"pairs":[{"address":"192.0.2.3","sni":"selected.example"}]}'),
			(10, 7, 1, 'inherit', '{}'), (10, 8, 2, 'inherit', '{}');
	`, otherKey)

	ctx := t.Context()
	check := func(identifier string, reverse bool, endpoints []string, fallback int) {
		t.Helper()
		user, err := service.resolveSubscriptionUser(ctx, SubscriptionRenderRequest{Identifier: identifier})
		if err != nil {
			t.Fatal(err)
		}
		config := subscriptionClientConfigs["xray-json"]
		config.Reverse = reverse
		body, err := service.generateSubscriptionConfig(ctx, user, config, "")
		if err != nil {
			t.Fatal(err)
		}
		var profiles []map[string]any
		if err := json.Unmarshal([]byte(body), &profiles); err != nil {
			t.Fatal(err)
		}
		if len(endpoints) == 0 {
			if len(profiles) != 1 || profiles[0]["remarks"] != "ss-edge" {
				t.Fatal("only the ungrouped host should remain")
			}
			return
		}
		if reverse {
			slices.Reverse(profiles)
		}
		if len(profiles) != 2 || profiles[0]["remarks"] != "Edge pool" || profiles[1]["remarks"] != "ss-edge" {
			t.Fatalf("expected Edge pool and ss-edge for %s, reverse=%v, got %d profiles", user.Username, reverse, len(profiles))
		}
		assertCompositeFallback(t, profiles[0], user, endpoints, fallback)
	}

	all := []string{"192.0.2.3:9443", "fallback.example:8443", "fallback.example:443", "last.example:10443"}
	check(key, false, all, 1)
	check(key, true, all, 1)
	admin, err := service.UserGet(ctx, UserGetRequest{UserID: 1, Admin: AdminContext{Username: "owner"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(admin.Links) != 5 || !strings.HasSuffix(admin.Links[0], "#fallback") || !strings.HasSuffix(admin.Links[1], "#fallback") {
		t.Fatal("admin detail must retain individual links in My Hosts order")
	}
	exec(`UPDATE admin_host_preferences SET enabled = 0 WHERE admin_id = 1 AND host_id = 7`)
	check(key, false, []string{all[0], all[3]}, 0)
	exec(`UPDATE admin_host_preferences SET enabled = 0 WHERE admin_id = 1 AND host_id = 8`)
	check(key, false, all[:1], 0)
	exec(`UPDATE admin_host_preferences SET enabled = 0 WHERE admin_id = 1`)
	check(key, false, nil, 0)
	check(otherKey, false, all, 1)
	exec(`UPDATE admins SET permissions = '{"self_permissions":{"self_myhosts":false}}' WHERE id = 1`)
	check(key, false, all, 1)
}

func assertCompositeFallback(t *testing.T, group map[string]any, user UserDetail, endpoints []string, fallback int) {
	t.Helper()
	outbounds := listOfMaps(group["outbounds"])
	if len(outbounds) != len(endpoints) {
		t.Fatalf("%s got %d outbounds, want %d", user.Username, len(outbounds), len(endpoints))
	}
	for i, outbound := range outbounds {
		servers := listOfMaps(mapValue(outbound["settings"])["vnext"])
		if len(servers) != 1 || fmt.Sprintf("%v:%v", servers[0]["address"], servers[0]["port"]) != endpoints[i] {
			t.Fatalf("outbound %d should point to %s", i, endpoints[i])
		}
		users := listOfMaps(servers[0]["users"])
		if len(users) != 1 || users[0]["id"] != user.Proxies["vless"]["id"] {
			t.Fatalf("outbound %d did not use %s's credentials", i, user.Username)
		}
	}
	if mapValue(mapValue(outbounds[0]["streamSettings"])["tlsSettings"])["serverName"] != "selected.example" {
		t.Fatal("explicit SNI was lost")
	}
	routing := mapValue(group["routing"])
	balancers := listOfMaps(routing["balancers"])
	if len(endpoints) == 1 {
		if len(balancers) != 0 || len(listOfMaps(routing["rules"])) != 0 || group["observatory"] != nil || group["burstObservatory"] != nil {
			t.Fatal("single route should have no balancing rules or monitoring")
		}
		return
	}
	tag, _ := outbounds[fallback]["tag"].(string)
	if len(balancers) != 1 || group["observatory"] == nil || tag == "" || balancers[0]["fallbackTag"] != tag {
		t.Fatalf("%s should monitor the group and fall back to %s", user.Username, endpoints[fallback])
	}
}
