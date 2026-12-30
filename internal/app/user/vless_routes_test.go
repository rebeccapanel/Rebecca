package user

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"github.com/rebeccapanel/rebecca/internal/app/xrayconfig"
)

func routeSettings(ids ...int) map[string]any {
	routes := []any{}
	for _, id := range ids {
		routes = append(routes, map[string]any{"id": id})
	}
	return map[string]any{"vlessRoutes": routes}
}

func TestVLESSRouteValidation(t *testing.T) {
	for _, s := range []map[string]any{routeSettings(0, 65535), routeSettings(), {}} {
		if err := ValidateHostClientSettings(s); err != nil {
			t.Fatal(err)
		}
	}
	for _, v := range []string{"null", "1", "[null]", "[{}]", `[{"id":-1}]`, `[{"id":65536}]`, `[{"id":1.1}]`, `[{"id":0},{"id":0}]`, `[{"id":"0"}]`, `[{"id":1,"name":8}]`, `[{"id":0,"settings":{}}]`} {
		if ValidateHostClientSettings(hostClientObject(t, `{"vlessRoutes":`+v+`}`)) == nil {
			t.Errorf("accepted %s", v)
		}
	}
	if ValidateHostForInbound(ResolvedInbound{"protocol": "vmess"}, Host{ClientSettings: routeSettings(1)}) == nil {
		t.Fatal("VMess accepted VLESS routes")
	}
}

func routeFixture() (ConfigLinkUser, ResolvedInbound, Host) {
	sid := int64(1)
	item := ConfigLinkUser{ID: 1, Username: "local", ServiceID: &sid, Proxies: []StoredProxy{{Type: "vless", Settings: map[string]any{"id": "11111111-1111-4111-8111-111111111111"}}}}
	inbound := ResolvedInbound{"protocol": "vless", "port": "443,8443", "tls": "tls", "network": "tcp", "_vlessRoutes": []xrayconfig.VLESSRoute{{First: 14, Last: 15, Destination: "eu"}}}
	host := Host{ID: 1, InboundTag: "in", Address: "example.org", Remark: "{ROUTE_NAME}-{ROUTE_ID}", ServiceIDs: []int64{sid}, ClientSettings: routeSettings(14, 0)}
	return item, inbound, host
}

func TestVLESSRouteLinks(t *testing.T) {
	item, in, host := routeFixture()
	old := host
	old.ID = 2
	old.ClientSettings = nil
	old.Remark = "original"
	links, e := BuildConfigLinks(item, map[string]ResolvedInbound{"in": in}, []string{"in"}, []Host{host, old}, nil, false)
	if e != nil || len(links.Links) != 6 {
		t.Fatalf("links %d %v", len(links.Links), e)
	}
	for i, want := range []string{"000e", "000e", "0000", "0000", "4111", "4111"} {
		u, err := url.Parse(links.Links[i])
		if err != nil {
			t.Fatal(err)
		}
		if u.User.Username()[14:18] != want || u.Port() != []string{"443", "8443"}[i%2] || links.Metadata[i].ClientSettings["vlessRoutes"] != nil {
			t.Fatalf("wrong variant %d", i)
		}
		if i < 2 && !strings.HasPrefix(u.Fragment, "eu-14") {
			t.Errorf("wrong automatic label %s", u.Fragment)
		}
	}
	if item.Proxies[0].Settings["id"] != "11111111-1111-4111-8111-111111111111" || host.ClientSettings["vlessRoutes"] == nil {
		t.Fatal("modified shared state")
	}
}

func TestVLESSRouteSubscriptions(t *testing.T) {
	s, key := newSubscriptionClientTestService(t)
	_, err := s.repo.db.Exec(`UPDATE hosts SET remark='{ROUTE_NAME}',client_settings='{"vlessRoutes":[{"id":14,"name":"Finland"},{"id":1}]}' WHERE id=1;
 UPDATE xray_config SET data=json_set(data,'$.routing',json('{"rules":[{"vlessRoute":"1","outboundTag":"Berlin"}]}'))`)
	if err != nil {
		t.Fatal(err)
	}
	for _, format := range []string{"xray-json", "v2ray-json", "sing-box", "clash-meta", "v2ray", "shadowrocket"} {
		t.Run(format, func(t *testing.T) {
			response, err := s.RenderSubscription(t.Context(), SubscriptionRenderRequest{Identifier: key, ClientType: format, ReadOnly: true})
			if err != nil {
				t.Fatal(err)
			}
			body := decodeSubscriptionTestBody(string(response.Body))
			if format == "shadowrocket" {
				for _, line := range strings.Split(body, "\n") {
					if strings.HasPrefix(line, "vless://") {
						ids, _ := extractConfigIdentifiers(line)
						for id := range ids {
							body += " " + id
						}
					}
				}
			}
			if strings.Contains(body, "vlessRoutes") {
				t.Fatal("panel data leaked")
			}
			for _, want := range []string{"Finland", "Berlin", "-000e-", "-0001-"} {
				if !strings.Contains(body, want) {
					t.Errorf("missing %s", want)
				}
			}
		})
	}
}

func TestVLESSRouteComposite(t *testing.T) {
	s, _ := newCompositeRoutesTestService(t)
	if _, err := s.repo.db.Exec(`UPDATE hosts SET client_settings='{"vlessRoutes":[{"id":14},{"id":0}]}' WHERE id=1`); err != nil {
		t.Fatal(err)
	}
	links, err := s.ConfigLinks(t.Context(), ConfigLinksRequest{UserID: 1})
	if err != nil {
		t.Fatal(err)
	}
	if len(links.composites) != 1 || len(links.composites[0].routes) != 5 {
		t.Fatal("expected 2 addresses × 2 routes plus one inherited host")
	}
}

func BenchmarkVLESSRoutes(b *testing.B) {
	for _, n := range []int{0, 1, 5, 20} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			item, in, h := routeFixture()
			in["port"] = 443
			ids := make([]int, n)
			for i := range ids {
				ids[i] = i
			}
			if n > 0 {
				h.ClientSettings = routeSettings(ids...)
			} else {
				h.ClientSettings = nil
				h.Remark = "original"
			}
			b.ReportAllocs()
			for b.Loop() {
				out, e := BuildConfigLinks(item, map[string]ResolvedInbound{"in": in}, []string{"in"}, []Host{h}, nil, false)
				if e != nil {
					b.Fatal(e)
				}
				bytes := 0
				for _, l := range out.Links {
					bytes += len(l)
				}
				b.ReportMetric(float64(bytes), "URI-bytes")
			}
		})
	}
}
