package compositehost

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
)

func TestNormalizeServiceGroups(t *testing.T) {
	// The same host can be inherited in one group and expanded in another.
	const request = `[
        {"name":"  خودکار  ","members":[{"host_id":12,"mode":"inherit"},{"host_id":11,"mode":"inherit"}],
         "strategy":"roundRobin","fallback_host_id":12},
        {"id":7,"name":"Other","members":[
            {"host_id":13,"mode":"pairs","pairs":[{"address":"c.example"}]},
            {"host_id":12,"mode":"product","addresses":["B.EXAMPLE","a.example"],"snis":["s.example"]}],
         "strategy":"leastLoad","monitoring":{"sampling":4},"other_clients":"omit","show_members_in_xray":true}
    ]`
	var groups []Group
	if err := json.Unmarshal([]byte(request), &groups); err != nil {
		t.Fatal(err)
	}
	hosts := map[int64]HostOptions{
		11: {Addresses: []string{"a.example"}, PortCount: 1},
		12: {Addresses: []string{"a.example", "b.example"}, SNIs: []string{"s.example"}, PortCount: 2},
		13: {Addresses: []string{"c.example"}, PortCount: 1},
	}
	existing := map[int64]struct{}{7: {}}
	got, err := Normalize(groups, hosts, existing)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Name != "خودکار" || got[0].ID != nil || got[1].ID == nil || *got[1].ID != 7 {
		t.Fatalf("group order or identity changed: %+v", got)
	}
	first, second := got[0], got[1]
	if first.ShowMembersInXray || first.OtherClients != OtherExpand || *first.FallbackHostID != 12 || !*first.Monitoring.Enabled ||
		!reflect.DeepEqual(first.Members, groups[0].Members) {
		t.Fatalf("unexpected first group: %+v", first)
	}
	if !second.ShowMembersInXray || second.OtherClients != OtherOmit || *second.Monitoring.Sampling != 4 ||
		second.Members[0].HostID != 13 || second.Members[1].Addresses[0] != "b.example" {
		t.Fatalf("unexpected second group: %+v", second)
	}
	if groups[1].Members[1].Addresses[0] != "B.EXAMPLE" || groups[0].Monitoring.Enabled != nil {
		t.Fatal("normalization modified the input")
	}
	data, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	var decoded []Group
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	again, err := Normalize(decoded, hosts, existing)
	if err != nil || !reflect.DeepEqual(again, got) {
		t.Fatalf("normalization changed on round trip: %+v, %v", again, err)
	}
	empty, err := Normalize([]Group{}, hosts, existing)
	if err != nil || empty == nil || len(empty) != 0 {
		t.Fatalf("explicit empty replacement: %#v, %v", empty, err)
	}
	if got, err := Normalize(nil, hosts, existing); !errors.Is(err, ErrInvalid) || got != nil {
		t.Fatalf("null replacement must be rejected: %#v, %v", got, err)
	}
}

func TestNormalizeRejectsInvalidServiceGroups(t *testing.T) {
	options := HostOptions{Addresses: []string{"a.example"}, PortCount: 1}
	hosts := map[int64]HostOptions{1: options, 2: options, 3: options}
	existing := map[int64]struct{}{7: {}}
	first := Group{ID: new(int64(7)), Name: "Existing", Strategy: StrategyRandom, Members: []Member{
		{HostID: 1, Mode: ModeInherit}, {HostID: 2, Mode: ModeInherit},
	}}
	for _, tc := range []struct {
		name   string
		change func(*Group)
		field  string
	}{
		{"blank name", func(g *Group) { g.Name = " " }, "name"},
		{"long name", func(g *Group) { g.Name = strings.Repeat("آ", 257) }, "name"},
		{"control character", func(g *Group) { g.Name = "A\nB" }, "name"},
		{"existing id from other service", func(g *Group) { g.ID = new(int64(9)) }, "id"},
		{"invalid id", func(g *Group) { g.ID = new(int64(0)) }, "id"},
		{"duplicate id", func(g *Group) { g.ID = first.ID }, "duplicate id"},
		{"single member", func(g *Group) { g.Members = g.Members[:1] }, "members"},
		{"too many members", func(g *Group) { g.Members = make([]Member, MaxOutbounds+1) }, "outbounds"},
		{"same member twice", func(g *Group) { g.Members[1].HostID = 1 }, "duplicate host_id"},
		{"unassigned member", func(g *Group) { g.Members[1].HostID = 4 }, "host_id"},
		{"invalid selection", func(g *Group) { g.Members[0].Mode = "random" }, "mode"},
		{"fallback outside group", func(g *Group) { g.FallbackHostID = new(int64(3)) }, "fallback_host_id"},
		{"invalid fallback", func(g *Group) { g.FallbackHostID = new(int64(0)) }, "fallback_host_id"},
		{"unknown client policy", func(g *Group) { g.OtherClients = "all" }, "other_clients"},
		{"invalid monitoring", func(g *Group) { g.Strategy = StrategyLeastPing; g.Monitoring.Enabled = new(false) }, "monitoring"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			second := Group{Name: "Second", Strategy: StrategyRandom, Members: []Member{
				{HostID: 1, Mode: ModeInherit}, {HostID: 2, Mode: ModeInherit},
			}}
			tc.change(&second)
			got, err := Normalize([]Group{first, second}, hosts, existing)
			if got != nil || !errors.Is(err, ErrInvalid) || !strings.Contains(err.Error(), "composite_hosts[1]") || !strings.Contains(err.Error(), tc.field) {
				t.Fatalf("got %+v, %v; want an error for %s and no partial result", got, err, tc.field)
			}
		})
	}
}

func TestNormalizeCountsAllMemberOutbounds(t *testing.T) {
	group := Group{Name: "Auto", Strategy: StrategyLeastLoad, Members: []Member{
		{HostID: 1, Mode: ModeInherit},
		{HostID: 2, Mode: ModeProduct, Addresses: []string{"a", "b"}, SNIs: []string{"x", "y"}},
	}}
	hosts := map[int64]HostOptions{
		1: {Addresses: []string{"a"}, PortCount: MaxOutbounds - 8},
		2: {Addresses: []string{"a", "b"}, SNIs: []string{"x", "y"}, PortCount: 2},
	}
	if _, err := Normalize([]Group{group}, hosts, nil); err != nil {
		t.Fatalf("exact limit rejected: %v", err)
	}
	hosts[1] = HostOptions{Addresses: []string{"a"}, PortCount: MaxOutbounds - 7}
	got, err := Normalize([]Group{group}, hosts, nil)
	if got != nil || !errors.Is(err, ErrInvalid) || !strings.Contains(err.Error(), "Auto") || !strings.Contains(err.Error(), "outbounds") {
		t.Fatalf("expected group limit error without truncation, got %+v, %v", got, err)
	}
}
