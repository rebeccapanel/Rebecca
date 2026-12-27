package user

import (
	"net/url"
	"slices"
	"strconv"
	"testing"

	"github.com/rebeccapanel/rebecca/internal/app/compositehost"
)

func TestCompositeRoutesExpandSelectionsBeforePorts(t *testing.T) {
	const ip1, ip2 = "192.0.2.1", "192.0.2.2"
	const a, b = "a.example", "b.example"
	inbounds := map[string]ResolvedInbound{
		"edge": {"protocol": "vless", "network": "ws", "tls": "tls", "port": "8443,443", "sni": []string{a, b}},
	}
	host := Host{
		ID: 11, ServiceIDs: []int64{7}, InboundTag: "edge", Address: ip1, AddressOptions: []string{ip2},
		Host: new(b), HostOptions: []string{a}, AddressMode: "ttl", SNIMode: "ttl",
	}
	inherited := compositehost.Member{HostID: 11, Mode: "inherit"}
	other := compositehost.Member{HostID: 12, Mode: "inherit"}
	pairs := compositehost.Member{HostID: 11, Mode: "pairs", Pairs: []compositehost.Pair{
		{Address: ip2, SNI: b}, {Address: ip1, SNI: a},
	}}
	product := compositehost.Member{HostID: 11, Mode: "product", Addresses: []string{ip2, ip1}, SNIs: []string{b, a}}
	item := ConfigLinkUser{
		Username: "test", ServiceID: new(int64(7)), CredentialKey: "05bfddf81eb418fa1edbce7cd286eee1",
		HostPreferences: map[int64]AdminHostPreference{12: {Enabled: false}},
		compositeHosts: []compositehost.Group{
			{Name: "Inherited", Members: []compositehost.Member{inherited, other}, ShowMembersInXray: true},
			{Name: "Pairs", Members: []compositehost.Member{pairs, other}},
			{Name: "Product", Members: []compositehost.Member{product, other}},
		},
	}
	for _, tc := range []struct {
		name     string
		override *int64
		ports    []string
	}{
		{"inbound ports", nil, []string{"8443", "443"}},
		{"host override", new(int64(9443)), []string{"9443"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			primary, hidden := host, host
			primary.Port, hidden.ID = tc.override, 12
			all, err := BuildConfigLinks(item, inbounds, nil, []Host{primary, hidden}, nil, false)
			if err != nil {
				t.Fatal(err)
			}
			got := all.forClient(true)
			if len(got.composites) != 3 || len(got.Links) != len(tc.ports) || len(got.Metadata) != len(tc.ports) {
				t.Fatalf("got %d profiles, %d links, %d metadata", len(got.composites), len(got.Links), len(got.Metadata))
			}
			inheritedRoutes := got.composites[0].routes
			if len(inheritedRoutes) != len(tc.ports) {
				t.Fatalf("inherit: %d routes", len(inheritedRoutes))
			}
			for i, route := range inheritedRoutes {
				if route.link != got.Links[i] {
					t.Fatal("inherit did not reuse the ordinary link")
				}
			}
			for i, want := range [][]string{
				{ip2 + "/" + b, ip1 + "/" + a},
				{ip2 + "/" + b, ip2 + "/" + a, ip1 + "/" + b, ip1 + "/" + a},
			} {
				var actual, expected []string
				for _, pair := range want {
					for _, port := range tc.ports {
						expected = append(expected, pair+":"+port)
					}
				}
				for _, route := range got.composites[i+1].routes {
					u, err := url.Parse(route.link)
					if err != nil {
						t.Fatal(err)
					}
					sni := u.Query().Get("sni")
					if route.metadata.hostID != 11 || u.Query().Get("host") != sni {
						t.Fatalf("wrong member or Host header: %v", u)
					}
					actual = append(actual, u.Hostname()+"/"+sni+":"+u.Port())
				}
				if !slices.Equal(actual, expected) {
					t.Errorf("%s: got %v, want %v", got.composites[i+1].group.Name, actual, expected)
				}
			}
		})
	}
}

func TestInboundMultiplePortsYieldOneLinkPerPort(t *testing.T) {
	const key = "05bfddf81eb418fa1edbce7cd286eee1"
	inbound := map[string]any{"tag": "test", "protocol": "vless", "port": "443,8443", "settings": map[string]any{"decryption": "none"}, "streamSettings": map[string]any{"network": "tcp", "security": "tls"}}
	resolved, err := resolveInbound(inbound)
	if err != nil {
		t.Fatal(err)
	}
	serviceID := int64(1)
	user := ConfigLinkUser{Username: "test", ServiceID: &serviceID, CredentialKey: key}
	hosts := []Host{{InboundTag: "test", Address: "example.com", ServiceIDs: []int64{1}}}
	links, err := BuildConfigLinks(user, map[string]ResolvedInbound{"test": resolved}, []string{"test"}, hosts, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(links.Links) != 2 || len(links.Metadata) != 2 {
		t.Fatalf("links=%v, want one per port", links.Links)
	}
	for i, want := range []string{"443", "8443"} {
		parsed, err := url.Parse(links.Links[i])
		if err != nil {
			t.Fatal(err)
		}
		if got := parsed.Port(); got != want {
			t.Fatalf("link %d port=%q, want %q", i, got, want)
		}
	}

	overridePort := int64(9443)
	hosts[0].Port = &overridePort
	links, err = BuildConfigLinks(user, map[string]ResolvedInbound{"test": resolved}, []string{"test"}, hosts, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(links.Links) != 1 {
		t.Fatalf("host port override should keep a single link, got %v", links.Links)
	}
	if parsed, _ := url.Parse(links.Links[0]); parsed.Port() != strconv.FormatInt(overridePort, 10) {
		t.Fatalf("override link port=%q, want %d", parsed.Port(), overridePort)
	}
}

func TestInboundLinkPortsSplitsCommaList(t *testing.T) {
	got := inboundLinkPorts(ResolvedInbound{"port": "443, 8443"})
	if len(got) != 2 || got[0] != 443 || got[1] != 8443 {
		t.Fatalf("got %#v, want [443 8443]", got)
	}
	if got := inboundLinkPorts(ResolvedInbound{"port": 2053}); len(got) != 1 || got[0] != 2053 {
		t.Fatalf("single numeric port: got %#v", got)
	}
}
