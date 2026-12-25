package user

import (
	"testing"

	"github.com/rebeccapanel/rebecca/internal/app/compositehost"
)

func TestCompositeRouteMetadataIsIndependent(t *testing.T) {
	inherit := compositehost.Member{HostID: 1, Mode: compositehost.ModeInherit}
	pairs := compositehost.Member{HostID: 1, Mode: compositehost.ModePairs, Pairs: []compositehost.Pair{
		{Address: "edge.example", SNI: "a.example"}, {Address: "edge.example", SNI: "b.example"},
	}}
	hopping := compositehost.Member{HostID: 2, Mode: compositehost.ModeInherit}
	item := ConfigLinkUser{
		Username: "test", ServiceID: new(int64(7)), CredentialKey: "05bfddf81eb418fa1edbce7cd286eee1",
		compositeHosts: []compositehost.Group{
			{Name: "Inherited", Members: []compositehost.Member{inherit, hopping}, ShowMembersInXray: true},
			{Name: "Explicit", Members: []compositehost.Member{pairs, hopping}},
		},
	}
	inbounds := map[string]ResolvedInbound{
		"edge": {"protocol": "vless", "network": "tcp", "tls": "tls", "port": 443},
		"hy":   {"protocol": "hysteria", "network": "hysteria", "tls": "tls", "port": 8443, "hysteria_version": 2},
	}
	hosts := []Host{
		{ID: 1, InboundTag: "edge", Address: "edge.example", ServiceIDs: []int64{7}, MuxEnable: true,
			SNIOptions:     []string{"a.example", "b.example"},
			FinalMask:      map[string]any{"quicParams": map[string]any{"congestion": "bbr"}},
			ClientSettings: map[string]any{"tlsSettings": map[string]any{"minVersion": "1.2"}}},
		{ID: 2, InboundTag: "hy", Address: "hy.example", ServiceIDs: []int64{7},
			FinalMask: map[string]any{"quicParams": map[string]any{"udpHop": map[string]any{"ports": "20000-30000"}}}},
	}
	result, err := BuildConfigLinks(item, inbounds, []string{"edge", "hy"}, hosts, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	result = result.forClient(true)
	if len(result.Metadata) != 2 || len(result.composites) != 2 {
		t.Fatalf("got %d standalone links and %d groups", len(result.Metadata), len(result.composites))
	}
	for i, profile := range result.composites {
		if len(profile.routes) != i+2 {
			t.Fatalf("group %q has %d routes, want %d", profile.group.Name, len(profile.routes), i+2)
		}
		last := profile.routes[len(profile.routes)-1]
		parsed, err := parseHysteria2ShareURL(last.link)
		if err != nil || parsed.Query().Get("mport") != "8443,20000-30000" || last.metadata.hostID != 2 || last.metadata.MuxEnabled {
			t.Fatalf("group %q lost the single Hysteria hopping route or its metadata: %v", profile.group.Name, err)
		}
	}
	// Each write must leave the following routes and the original host untouched.
	for i, meta := range []ConfigLinkMetadata{
		result.Metadata[0], result.composites[0].routes[0].metadata,
		result.composites[1].routes[0].metadata, result.composites[1].routes[1].metadata,
	} {
		quic := mapValue(meta.FinalMask["quicParams"])
		tls := mapValue(meta.ClientSettings["tlsSettings"])
		if meta.hostID != 1 || !meta.MuxEnabled || quic["congestion"] != "bbr" || tls["minVersion"] != "1.2" {
			t.Fatalf("route %d lost or shared metadata: %+v", i, meta)
		}
		quic["congestion"], tls["minVersion"] = "cubic", "1.3"
	}
	if mapValue(hosts[0].FinalMask["quicParams"])["congestion"] != "bbr" ||
		mapValue(hosts[0].ClientSettings["tlsSettings"])["minVersion"] != "1.2" {
		t.Fatal("route metadata changed the original host")
	}
}
