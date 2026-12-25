package user

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"

	settingsapp "github.com/rebeccapanel/rebecca/internal/app/settings"
)

type compositeTemplateReader func(string, *int64) (settingsapp.TemplateContent, error)

func (read compositeTemplateReader) ReadTemplateContent(_ context.Context, key string, adminID *int64) (settingsapp.TemplateContent, error) {
	return read(key, adminID)
}

func TestCompositeSubscriptionUsesAdminTemplateAndMemberSettings(t *testing.T) {
	service, req := newCompositeSubscriptionTestService(t)
	if _, err := service.repo.db.Exec(`
		UPDATE service_composite_hosts SET show_members_in_xray = 1 WHERE id = 10;
		UPDATE hosts SET client_settings = '{"wsSettings":{"heartbeatPeriod":30}}' WHERE id = 1;
	`); err != nil {
		t.Fatal(err)
	}
	// The input template and mux settings should be loaded once per request.
	calls := map[string]int{}
	service.templates = compositeTemplateReader(func(key string, adminID *int64) (settingsapp.TemplateContent, error) {
		if adminID == nil || *adminID != 1 {
			t.Fatal("expected the subscriber's admin")
		}
		calls[key]++
		switch key {
		case "happ_subscription_template":
			return settingsapp.TemplateContent{TemplateName: "custom-happ.json", Content: `{
				"outbounds":[{"tag":"direct","protocol":"freedom"}],
				"routing":{"rules":[
					{"ip":["127.0.0.1"],"outboundTag":"direct"},
					{"domain":["example.org"],"outboundTag":"proxy"}
				]}
			}`}, nil
		case "mux_template":
			return settingsapp.TemplateContent{Content: `{"v2ray":{"concurrency":4}}`}, nil
		default:
			t.Fatalf("unexpected template %q", key)
			return settingsapp.TemplateContent{}, nil
		}
	})
	body := compositeSubscriptionBody(t, service, req, "auto-happ")
	if calls["happ_subscription_template"] != 1 || calls["mux_template"] != 1 {
		t.Fatalf("template reads: %v", calls)
	}
	var configs []map[string]any
	if err := json.Unmarshal([]byte(body), &configs); err != nil || len(configs) != 3 {
		t.Fatalf("expected group and two ordinary links, got %d profiles: %v", len(configs), err)
	}
	for i, config := range configs {
		rules := listOfMaps(mapValue(config["routing"])["rules"])
		outbounds := listOfMaps(config["outbounds"])
		if len(rules) < 2 || rules[0]["outboundTag"] != "direct" || len(outbounds) < 2 || outbounds[len(outbounds)-1]["tag"] != "direct" {
			t.Fatalf("profile %d lost the direct exception", i)
		}
		if i == 0 {
			if len(outbounds) != 4 || len(rules) != 3 || rules[1]["balancerTag"] != "rb-10" || rules[1]["outboundTag"] != nil {
				t.Fatal("proxy rule was not retargeted to the group")
			}
		} else if len(outbounds) != 2 || len(rules) != 2 || rules[1]["outboundTag"] != "proxy" || outbounds[0]["tag"] != "proxy" {
			t.Fatal("composite routing leaked into an ordinary profile")
		}
		for _, outbound := range outbounds {
			if outbound["protocol"] != "vless" {
				continue
			}
			mux := mapValue(outbound["mux"])
			ws := mapValue(mapValue(outbound["streamSettings"])["wsSettings"])
			if mux["enabled"] != true || mux["concurrency"] != float64(4) || ws["heartbeatPeriod"] != float64(30) {
				t.Fatal("group member or standalone link lost its client settings")
			}
		}
	}
	if binary := os.Getenv("REBECCA_XRAY_STABLE_TEST_BINARY"); binary != "" {
		assertOfficialXraySubscription(t, binary, body)
	}
}

func TestCompositeSubscriptionRejectsIncompatibleTemplate(t *testing.T) {
	service, req := newCompositeSubscriptionTestService(t)
	req.ClientType = "incy"
	for _, tc := range []struct {
		name, template, want string
	}{
		{"unreadable", "", "incy_subscription_template"},
		{"unreadable mux", "{}", "mux_template"},
		{"malformed", "{", "custom-incy.json"},
		{"null", "null", "custom-incy.json"},
		{"prefix collision", `{"outbounds":[{"protocol":"freedom","tag":"rb-10-m-direct"}]}`, "custom-incy.json"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			service.templates = compositeTemplateReader(func(key string, _ *int64) (settingsapp.TemplateContent, error) {
				if key != "incy_subscription_template" {
					if tc.name == "unreadable mux" {
						return settingsapp.TemplateContent{}, errors.New("unavailable")
					}
					return settingsapp.TemplateContent{}, nil
				}
				if tc.template == "" {
					return settingsapp.TemplateContent{}, errors.New("unavailable")
				}
				return settingsapp.TemplateContent{TemplateName: "custom-incy.json", Content: tc.template}, nil
			})
			response, err := service.RenderSubscription(t.Context(), req)
			if err == nil || !strings.Contains(err.Error(), "Edge pool") || !strings.Contains(err.Error(), tc.want) || len(response.Body) != 0 {
				t.Fatalf("expected template and group error with no partial response, got %v", err)
			}
		})
	}
}

func TestCompositeSubscriptionUnreadableMuxWithVision(t *testing.T) {
	service, req := newCompositeSubscriptionTestService(t)
	// Host 1 has two explicit Vision routes with mux enabled on the host.
	// Keep the VMess host outside the group to exercise standalone defaults.
	if _, err := service.repo.db.Exec(`
		UPDATE xray_config SET data = json_set(data,
			'$.inbounds[0].settings.flow', 'xtls-rprx-vision',
			'$.inbounds[0].streamSettings.network', 'tcp',
			'$.inbounds[#]', json('{"tag":"vmess","protocol":"vmess","port":8443}')) WHERE id = 1;
		UPDATE hosts SET inbound_tag = 'vmess', mux_enable = 1 WHERE id = 6;
		DELETE FROM service_composite_host_members WHERE composite_id = 10 AND host_id = 6;
	`); err != nil {
		t.Fatal(err)
	}
	muxReads := 0
	service.templates = compositeTemplateReader(func(key string, _ *int64) (settingsapp.TemplateContent, error) {
		if key == "mux_template" {
			muxReads++
			return settingsapp.TemplateContent{}, errors.New("unavailable")
		}
		return settingsapp.TemplateContent{Content: "{}"}, nil
	})
	for _, tc := range []struct{ format, binaryEnv string }{
		{"v2ray-json", "REBECCA_XRAY_STABLE_TEST_BINARY"},
		{"xray-json", "REBECCA_XRAY_CURRENT_TEST_BINARY"},
	} {
		muxReads = 0
		body := compositeSubscriptionBody(t, service, req, tc.format)
		var configs []map[string]any
		if err := json.Unmarshal([]byte(body), &configs); err != nil || len(configs) != 2 || muxReads != 1 {
			t.Fatalf("%s: got %d profiles and %d mux reads: %v", tc.format, len(configs), muxReads, err)
		}
		standalone := listOfMaps(configs[0]["outbounds"])
		if len(standalone) != 1 || standalone[0]["protocol"] != "vmess" || mapValue(standalone[0]["mux"])["enabled"] != true {
			t.Fatal("standalone VMess should retain its default mux settings")
		}
		members := listOfMaps(configs[1]["outbounds"])
		if len(members) != 2 || configs[1]["remarks"] != "Edge pool" {
			t.Fatal("expected a composite with both Vision routes")
		}
		for _, member := range members {
			if !v2rayOutboundUsesVision(member) || member["mux"] != nil {
				t.Fatal("Vision members must not use mux")
			}
		}
		if binary := os.Getenv(tc.binaryEnv); binary != "" {
			assertOfficialXraySubscription(t, binary, body)
		}
	}

	if _, err := service.repo.db.Exec(`INSERT INTO service_composite_host_members (composite_id, host_id, sort, mode, options)
		VALUES (10, 6, 3, 'inherit', '{}')`); err != nil {
		t.Fatal(err)
	}
	muxReads = 0
	req.ClientType = "xray-json"
	response, err := service.RenderSubscription(t.Context(), req)
	if err == nil || !strings.Contains(err.Error(), "Edge pool") || !strings.Contains(err.Error(), "mux_template") || len(response.Body) != 0 || muxReads != 1 {
		t.Fatalf("a VMess member requiring mux should fail the whole profile, got %v and %d mux reads", err, muxReads)
	}
}

func TestCompositeSubscriptionSingleRouteDialect(t *testing.T) {
	service, req := newCompositeSubscriptionTestService(t)
	if _, err := service.repo.db.Exec(`UPDATE hosts SET is_disabled = 1 WHERE id = 1`); err != nil {
		t.Fatal(err)
	}
	service.templates = compositeTemplateReader(func(key string, _ *int64) (settingsapp.TemplateContent, error) {
		if key == "mux_template" {
			return settingsapp.TemplateContent{}, nil
		}
		return settingsapp.TemplateContent{TemplateName: "local.json", Content: `{
			"outbounds":[{"tag":"direct","protocol":"freedom"}],
			"routing":{"rules":[{"network":"tcp,udp","localOS":["linux"],"outboundTag":"direct"}]}
		}`}, nil
	})
	// Stable Xray would ignore localOS and send every connection directly.
	req.ClientType = "v2ray-json"
	response, err := service.RenderSubscription(t.Context(), req)
	if err == nil || !strings.Contains(err.Error(), "Edge pool") || !strings.Contains(err.Error(), "localOS") || len(response.Body) != 0 {
		t.Fatalf("stable renderer must reject localOS even with only one route: %v", err)
	}
	body := compositeSubscriptionBody(t, service, req, "xray-json")
	var configs []map[string]any
	if err := json.Unmarshal([]byte(body), &configs); err != nil || len(configs) != 1 || configs[0]["remarks"] != "Edge pool" {
		t.Fatalf("expected one profile for the surviving route: %v", err)
	}
	routing := mapValue(configs[0]["routing"])
	rules := listOfMaps(routing["rules"])
	if len(rules) != 1 || firstStringList(rules[0]["localOS"]) != "linux" || rules[0]["outboundTag"] != "direct" || routing["balancers"] != nil {
		t.Fatalf("unexpected single-route routing: %v", routing)
	}
	if binary := os.Getenv("REBECCA_XRAY_CURRENT_TEST_BINARY"); binary != "" {
		assertOfficialXraySubscription(t, binary, body)
	}
}

func TestCompositeSubscriptionCurrentOnlyFinalMask(t *testing.T) {
	service, req := newCompositeSubscriptionTestService(t)
	mask := `{"tcp":[{"type":"fragment","settings":{"lengths":["3-5","6-8"],"delays":["10-20"]}}]}`
	if _, err := service.repo.db.Exec(`UPDATE hosts SET finalmask = ? WHERE id = 1`, mask); err != nil {
		t.Fatal(err)
	}
	// The two routes carrying the mask exist only inside the composite.
	for _, client := range []string{"auto-happ", "xray-json"} {
		body := compositeSubscriptionBody(t, service, req, client)
		if strings.Count(body, `"lengths"`) != 2 || strings.Count(body, `"6-8"`) != 2 {
			t.Fatalf("%s lost a member's current FinalMask", client)
		}
		if binary := os.Getenv("REBECCA_XRAY_CURRENT_TEST_BINARY"); binary != "" {
			assertOfficialXraySubscription(t, binary, body)
		}
	}
	for _, client := range []string{"clash-meta", "sing-box"} {
		body := compositeSubscriptionBody(t, service, req, client)
		if strings.Contains(body, "edge.example.com") {
			t.Fatalf("%s exposed an omitted member", client)
		}
	}
	req.ClientType = "v2ray-json"
	response, err := service.RenderSubscription(t.Context(), req)
	if err == nil || !strings.Contains(err.Error(), "Edge pool") || !strings.Contains(err.Error(), "FinalMask") || len(response.Body) != 0 {
		t.Fatalf("stable renderer must reject current-only member settings: %v", err)
	}
}
