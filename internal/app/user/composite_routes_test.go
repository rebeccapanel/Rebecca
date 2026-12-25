package user

import (
	"errors"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/rebeccapanel/rebecca/internal/app/compositehost"
)

func TestCompositeRoutesSharedHostVisibility(t *testing.T) {
	// A and C share an endpoint. B belongs to both groups and has two ports.
	hosts := []Host{
		{ID: 11, InboundTag: "edge", ServiceIDs: []int64{7}, Address: "same.example", Port: new(int64(443))},
		{ID: 12, InboundTag: "edge", ServiceIDs: []int64{7}, Address: "b.example"},
		{ID: 13, InboundTag: "edge", ServiceIDs: []int64{7}, Address: "same.example", Port: new(int64(443))},
		{ID: 14, InboundTag: "edge", ServiceIDs: []int64{7}, Address: "other.example", Port: new(int64(443))},
	}
	inbounds := map[string]ResolvedInbound{"edge": {"protocol": "vless", "port": "8443,443"}}
	a := compositehost.Member{HostID: 11, Mode: "inherit"}
	b := compositehost.Member{HostID: 12, Mode: "inherit"}
	c := compositehost.Member{HostID: 13, Mode: "inherit"}
	item := ConfigLinkUser{
		Username: "test", ServiceID: new(int64(7)), CredentialKey: "05bfddf81eb418fa1edbce7cd286eee1",
		ServiceHostOrders: map[int64]int64{14: 0, 11: 1, 12: 2, 13: 3},
		compositeHosts: []compositehost.Group{
			{Name: "BA", Members: []compositehost.Member{b, a}, ShowMembersInXray: true, OtherClients: "omit"},
			{Name: "CB", Members: []compositehost.Member{c, b}, OtherClients: "expand"},
		},
	}
	for _, tc := range []struct {
		name             string
		reverse, showAll bool
		xray, other      []int64
		names            []string
		before           []int
	}{
		{"normal", false, false, []int64{14, 11, 12, 12}, []int64{14, 12, 12, 13}, []string{"BA", "CB"}, []int{1, 2}},
		{"reversed", true, false, []int64{12, 12, 11, 14}, []int64{13, 12, 12, 14}, []string{"CB", "BA"}, []int{0, 0}},
		{"both expand", false, true, []int64{14, 11, 12, 12, 13}, []int64{14, 11, 12, 12, 13}, []string{"BA", "CB"}, []int{1, 2}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			user := item
			if tc.showAll {
				user.compositeHosts = slices.Clone(item.compositeHosts)
				user.compositeHosts[0].OtherClients = "expand"
				user.compositeHosts[1].ShowMembersInXray = true
			}
			all, err := BuildConfigLinks(user, inbounds, nil, hosts, nil, tc.reverse)
			if err != nil {
				t.Fatal(err)
			}
			for xray, want := range map[bool][]int64{true: tc.xray, false: tc.other} {
				got := all.forClient(xray)
				var ids []int64
				for _, m := range got.Metadata {
					ids = append(ids, m.hostID)
				}
				if !slices.Equal(ids, want) || len(got.Links) != len(want) {
					t.Fatalf("xray=%v: got standalone hosts %v, want %v", xray, ids, want)
				}
				if !xray {
					if len(got.composites) != 0 {
						t.Fatal("groups in ordinary client output")
					}
					continue
				}
				if len(got.composites) != len(tc.names) {
					t.Fatalf("got %d profiles", len(got.composites))
				}
				for i, profile := range got.composites {
					if profile.group.Name != tc.names[i] || profile.before != tc.before[i] {
						t.Fatalf("profile %d: %s before %d", i, profile.group.Name, profile.before)
					}
					want := []string{"b.example:8443", "b.example:443", "same.example:443"}
					if profile.group.Name == "CB" {
						want = []string{"same.example:443", "b.example:8443", "b.example:443"}
					}
					var endpoints []string
					for _, route := range profile.routes {
						u, err := url.Parse(route.link)
						if err != nil {
							t.Fatal(err)
						}
						endpoints = append(endpoints, u.Host)
					}
					if !slices.Equal(endpoints, want) {
						t.Fatalf("%s endpoints %v, want %v", profile.group.Name, endpoints, want)
					}
				}
			}
		})
	}
}

func TestCompositeRoutesEmptyProfileStillHidesMembers(t *testing.T) {
	// The ordinary address is usable, but the only selected pair is a
	// placeholder and the other member is unavailable to this user.
	source := hostLinkSource{
		host:     Host{ID: 1, Address: "edge.example", AddressOptions: []string{"x"}},
		inbound:  ResolvedInbound{"protocol": "vless", "port": 443},
		settings: map[string]any{"id": "11111111-1111-4111-8111-111111111111"},
	}
	groups := []compositehost.Group{{
		Name: "Pool", OtherClients: "omit", Members: []compositehost.Member{
			{HostID: 1, Mode: "pairs", Pairs: []compositehost.Pair{{Address: "x"}}},
			{HostID: 2, Mode: "inherit"},
		},
	}}
	profiles, err := buildCompositeLinks(groups, map[int64]*hostLinkSource{1: &source})
	if err != nil {
		t.Fatal(err)
	}
	all := ConfigLinksResponse{
		Links:    []string{"vless://11111111-1111-4111-8111-111111111111@edge.example:443"},
		Metadata: []ConfigLinkMetadata{{hostID: 1}}, composites: profiles,
	}
	for _, xray := range []bool{false, true} {
		got := all.forClient(xray)
		if len(got.Links) != 0 || len(got.composites) != 0 {
			t.Fatalf("xray=%v: empty group exposed a profile or hidden member", xray)
		}
		if xray {
			body, err := (xraySubscriptionRenderer{}).render(got, "", false)
			if err != nil || body != "[]" {
				t.Fatalf("expected an empty Xray array, got %q, err=%v", body, err)
			}
		}
	}
}

func TestCompositeRoutesSelectionPortBudget(t *testing.T) {
	source := hostLinkSource{
		host:     Host{ID: 1, Address: "a.example", AddressOptions: []string{"b.example"}},
		inbound:  ResolvedInbound{"protocol": "vless", "port": "443,8443"},
		settings: map[string]any{"id": compositeTestUUID},
	}
	member := compositehost.Member{HostID: 1, Mode: "product", Addresses: []string{"a.example", "b.example"}}
	if routes, err := source.memberRoutes(member, 3); err == nil || len(routes) != 0 {
		t.Fatalf("expected the four routes to exceed the remaining budget, got %d routes, err=%v", len(routes), err)
	}
	routes, err := source.memberRoutes(member, 4)
	if err != nil || len(routes) != 4 {
		t.Fatalf("expected an exact fit, got %d routes, err=%v", len(routes), err)
	}
	for i, want := range []string{"a.example:443", "a.example:8443", "b.example:443", "b.example:8443"} {
		u, err := url.Parse(routes[i].link)
		if err != nil || u.Host != want {
			t.Fatalf("route %d: expected %s, err=%v", i, want, err)
		}
	}
}

func TestCompositeRoutesVMessPlaceholder(t *testing.T) {
	hosts := []Host{
		{ID: 1, InboundTag: "edge", ServiceIDs: []int64{7}, Address: "first.example"},
		{ID: 2, InboundTag: "edge", ServiceIDs: []int64{7}, Address: "{USERNAME}"},
		{ID: 3, InboundTag: "edge", ServiceIDs: []int64{7}, Address: "x", AddressOptions: []string{"last.example"}},
	}
	inbounds := map[string]ResolvedInbound{"edge": {"protocol": "vmess", "network": "tcp", "port": 443}}
	first := compositehost.Member{HostID: 1, Mode: "inherit"}
	fallback := compositehost.Member{HostID: 2, Mode: "inherit"}
	mixed := compositehost.Member{HostID: 3, Mode: "product", Addresses: []string{"x", "last.example"}}
	placeholder := compositehost.Member{HostID: 3, Mode: "pairs", Pairs: []compositehost.Pair{{Address: "x"}}}
	item := ConfigLinkUser{
		Username: "X", ServiceID: new(int64(7)), CredentialKey: "05bfddf81eb418fa1edbce7cd286eee1",
		compositeHosts: []compositehost.Group{
			{ID: new(int64(1)), Name: "Pool", Strategy: "roundRobin", FallbackHostID: new(int64(2)), OtherClients: "expand",
				Members: []compositehost.Member{first, fallback, mixed}},
			{ID: new(int64(2)), Name: "Empty", Strategy: "random", OtherClients: "expand",
				Members: []compositehost.Member{fallback, placeholder}},
		},
	}
	all, err := BuildConfigLinks(item, inbounds, nil, hosts, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	all = connectableConfigLinks(all)
	if got := all.forClient(false); len(got.Links) != 3 || !slices.Equal(got.Links, all.Links) {
		t.Fatal("filtering composite placeholders changed standalone VMess links")
	}
	got := all.forClient(true)
	if len(got.composites) != 1 || got.composites[0].group.Name != "Pool" || len(got.composites[0].routes) != 2 {
		t.Fatal("only the two usable VMess routes should remain in a single group")
	}
	renderer := xraySubscriptionRenderer{template: defaultV2RayClientConfig()}
	profile, err := renderer.composite(got.composites[0])
	if err != nil {
		t.Fatal(err)
	}
	outbounds := listOfMaps(profile["outbounds"])
	balancers := listOfMaps(mapValue(profile["routing"])["balancers"])
	if len(outbounds) != 2 || len(balancers) != 1 || balancers[0]["fallbackTag"] != outbounds[0]["tag"] {
		t.Fatal("a placeholder fallback should use the first eligible route")
	}
	for i, want := range []string{"first.example", "last.example"} {
		servers := listOfMaps(mapValue(outbounds[i]["settings"])["vnext"])
		if len(servers) != 1 || servers[0]["address"] != want {
			t.Fatalf("outbound %d should point to %s", i, want)
		}
	}
}

func TestCompositeRoutesPersonalization(t *testing.T) {
	const wildcard = "*.{USERNAME}.example"
	hosts := []Host{
		{ID: 1, InboundTag: "edge", ServiceIDs: []int64{7}, Address: "{USERNAME}.example", AddressOptions: []string{"other.example"},
			SNI: new(wildcard), SNIOptions: []string{"other.example"}, Host: new("old.example"), UseSNIAsHost: true},
		{ID: 2, InboundTag: "edge", ServiceIDs: []int64{7}, Address: "fallback.example"},
	}
	inbounds := map[string]ResolvedInbound{"edge": {"protocol": "vless", "network": "ws", "tls": "tls", "port": 443}}
	item := ConfigLinkUser{
		Username: "alice", ServiceID: new(int64(7)), CredentialKey: "05bfddf81eb418fa1edbce7cd286eee1",
		compositeHosts: []compositehost.Group{{
			Name: "Pool", FallbackHostID: new(int64(2)), Members: []compositehost.Member{
				{HostID: 1, Mode: "pairs", Pairs: []compositehost.Pair{{Address: "{USERNAME}.example", SNI: wildcard}}},
				{HostID: 2, Mode: "inherit"},
			},
		}},
	}
	for _, count := range []int{0, 1, 2} {
		item.HostPreferences = map[int64]AdminHostPreference{1: {Enabled: count >= 1}, 2: {Enabled: count >= 2}}
		all, err := BuildConfigLinks(item, inbounds, nil, hosts, nil, true)
		if err != nil {
			t.Fatal(err)
		}
		got := all.forClient(true)
		if len(got.Links) != 0 || len(got.composites) != min(1, count) {
			t.Fatalf("%d enabled: %d ordinary links, %d groups", count, len(got.Links), len(got.composites))
		}
		if count == 0 {
			continue
		}
		profile := got.composites[0]
		if len(profile.routes) != count || profile.group.Name != "Pool" || *profile.group.FallbackHostID != 2 {
			t.Fatal("unexpected route count or change to group settings")
		}
		u, err := url.Parse(profile.routes[0].link)
		if err != nil {
			t.Fatal(err)
		}
		sni := u.Query().Get("sni")
		if u.Host != "alice.example:443" || !strings.HasSuffix(sni, ".alice.example") || strings.Contains(sni, "*") || u.Query().Get("host") != sni {
			t.Fatalf("unexpected expanded address or SNI: %s, %q", u.Host, sni)
		}
		// Moving an option to a different position must not affect its selection.
		hosts[0].Address, hosts[0].AddressOptions[0] = hosts[0].AddressOptions[0], hosts[0].Address
		*hosts[0].SNI, hosts[0].SNIOptions[0] = hosts[0].SNIOptions[0], *hosts[0].SNI
	}
}

func TestCompositeRoutesEnforceGroupLimitAfterPortChange(t *testing.T) {
	ports := make([]string, compositehost.MaxOutbounds/2+1)
	for i := range ports {
		ports[i] = strconv.Itoa(8000 + i)
	}
	inbounds := map[string]ResolvedInbound{"edge": {"protocol": "vless", "port": strings.Join(ports, ",")}}
	hosts := []Host{
		{ID: 1, InboundTag: "edge", ServiceIDs: []int64{7}, Address: "one.example"},
		{ID: 2, InboundTag: "edge", ServiceIDs: []int64{7}, Address: "two.example"},
	}
	item := ConfigLinkUser{
		Username: "test", ServiceID: new(int64(7)), CredentialKey: "05bfddf81eb418fa1edbce7cd286eee1",
		compositeHosts: []compositehost.Group{{Name: "Pool", Members: []compositehost.Member{{HostID: 1, Mode: "inherit"}, {HostID: 2, Mode: "inherit"}}}},
	}
	got, err := BuildConfigLinks(item, inbounds, nil, hosts, nil, false)
	if !errors.Is(err, compositehost.ErrInvalid) || len(got.Links) != 0 || len(got.composites) != 0 {
		t.Fatalf("expected rejection of oversized group, got %v", err)
	}
}
