package compositehost

import (
	"errors"
	"math"
	"slices"
	"strings"
	"testing"
)

func TestMemberSelections(t *testing.T) {
	host := HostOptions{Addresses: []string{"a", "{SERVER_IP}"}, SNIs: []string{"x", "y"}, PortCount: 2}
	plain := HostOptions{Addresses: host.Addresses, PortCount: 2}
	product := Member{Mode: ModeProduct, Addresses: []string{"{server_ip}", "a"}, SNIs: []string{"Y", "x"}}
	for _, tc := range []struct {
		name string
		host HostOptions
		m    Member
		want []Pair
	}{
		{"inherit", host, Member{Mode: ModeInherit}, nil},
		{"pairs", host, Member{Mode: ModePairs, Pairs: []Pair{{"{server_ip}", "Y"}, {"a", "x"}}},
			[]Pair{{"{SERVER_IP}", "y"}, {"a", "x"}}},
		{"address then SNI", host, product,
			[]Pair{{"{SERVER_IP}", "y"}, {"{SERVER_IP}", "x"}, {"a", "y"}, {"a", "x"}}},
		{"addresses only", plain, Member{Mode: ModeProduct, Addresses: product.Addresses},
			[]Pair{{Address: "{SERVER_IP}"}, {Address: "a"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.m.Selections(tc.host)
			if err != nil || (got == nil) != (tc.want == nil) || !slices.Equal(got, tc.want) {
				t.Fatalf("got %+v, %v, want %+v", got, err, tc.want)
			}
		})
	}
	for _, changed := range []HostOptions{
		{Addresses: []string{"a"}, SNIs: host.SNIs, PortCount: 2},
		{Addresses: host.Addresses, SNIs: []string{"y"}, PortCount: 2},
		{Addresses: host.Addresses, SNIs: host.SNIs, PortCount: MaxOutbounds/4 + 1},
	} {
		if got, err := product.Selections(changed); err == nil || got != nil {
			t.Errorf("stale selection for %+v returned %+v, %v", changed, got, err)
		}
	}
}

func TestMemberNormalize(t *testing.T) {
	const address, sni = "{SERVER_IP}", "*.{USERNAME}.example"
	host := HostOptions{Addresses: []string{"192.0.2.1", address}, SNIs: []string{"edge.example", sni}}
	plain := HostOptions{Addresses: host.Addresses}
	inherit := Member{HostID: 7, Mode: ModeInherit}
	pairs := Member{HostID: 7, Mode: ModePairs, Pairs: []Pair{
		{Address: " {server_ip} ", SNI: "*.{username}.EXAMPLE"},
		{Address: "192.0.2.1", SNI: " Edge.Example "},
	}}
	wantPairs := Member{HostID: 7, Mode: ModePairs, Pairs: []Pair{
		{Address: address, SNI: sni}, {Address: "192.0.2.1", SNI: "edge.example"},
	}}
	product := Member{HostID: 7, Mode: ModeProduct,
		Addresses: []string{" {server_ip} ", "192.0.2.1"}, SNIs: []string{"*.{username}.EXAMPLE", " Edge.Example "}}
	wantProduct := Member{HostID: 7, Mode: ModeProduct,
		Addresses: []string{address, "192.0.2.1"}, SNIs: []string{sni, "edge.example"}}
	subset := Member{HostID: 7, Mode: ModeProduct, Addresses: []string{address}, SNIs: []string{sni}}
	sharedAddress := Member{HostID: 7, Mode: ModePairs, Pairs: []Pair{
		{Address: address, SNI: sni}, {Address: address, SNI: "edge.example"},
	}}
	plainPairs := Member{HostID: 7, Mode: ModePairs, Pairs: []Pair{{Address: address}, {Address: "192.0.2.1"}}}
	plainProduct := Member{HostID: 7, Mode: ModeProduct, Addresses: host.Addresses}
	for _, tc := range []struct {
		name  string
		host  HostOptions
		ports int
		input Member
		want  Member
		count int
	}{
		{"inherit one port", host, 1, inherit, inherit, 1},
		{"inherit two ports", host, 2, inherit, inherit, 2},
		{"explicit pairs", host, 1, pairs, wantPairs, 2},
		{"same address with different SNIs", host, 1, sharedAddress, sharedAddress, 2},
		{"pairs two ports", host, 2, pairs, wantPairs, 4},
		{"product", host, 1, product, wantProduct, 4},
		{"product subset", host, 2, subset, subset, 2},
		{"product two ports", host, 2, product, wantProduct, 8},
		{"pairs without SNI", plain, 2, plainPairs, plainPairs, 4},
		{"product without SNI", plain, 2, plainProduct, plainProduct, 4},
		{"exact limit", host, MaxOutbounds / 4, product, wantProduct, MaxOutbounds},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.host.PortCount = tc.ports
			before := tc.input
			before.Pairs = slices.Clone(before.Pairs)
			before.Addresses = slices.Clone(before.Addresses)
			before.SNIs = slices.Clone(before.SNIs)
			got, count, err := tc.input.normalize(tc.host)
			if err != nil {
				t.Fatal(err)
			}
			if count != tc.count || got.HostID != tc.want.HostID || got.Mode != tc.want.Mode ||
				!slices.Equal(got.Pairs, tc.want.Pairs) || !slices.Equal(got.Addresses, tc.want.Addresses) || !slices.Equal(got.SNIs, tc.want.SNIs) {
				t.Fatalf("got %+v (%d routes), want %+v (%d routes)", got, count, tc.want, tc.count)
			}
			if !slices.Equal(before.Pairs, tc.input.Pairs) || !slices.Equal(before.Addresses, tc.input.Addresses) || !slices.Equal(before.SNIs, tc.input.SNIs) {
				t.Fatal("normalization changed the input selections")
			}
		})
	}
}

func TestMemberRejectsInvalidSelections(t *testing.T) {
	addresses, snis := []string{"a.example"}, []string{"*.example"}
	host := HostOptions{Addresses: addresses, SNIs: snis, PortCount: 1}
	plain := HostOptions{Addresses: addresses, PortCount: 1}
	pairs := []Pair{{Address: "a.example", SNI: "*.example"}}
	for _, tc := range []struct {
		name string
		host HostOptions
		m    Member
		want string
	}{
		{"missing port", HostOptions{Addresses: addresses}, Member{Mode: ModeInherit}, "effective port"},
		{"missing address", HostOptions{PortCount: 1}, Member{Mode: ModeInherit}, "address"},
		{"unknown mode", host, Member{Mode: "random"}, "mode"},
		{"inherit with pairs", host, Member{Mode: ModeInherit, Pairs: pairs}, "inherit"},
		{"inherit with addresses", host, Member{Mode: ModeInherit, Addresses: addresses}, "inherit"},
		{"inherit with SNIs", host, Member{Mode: ModeInherit, SNIs: snis}, "inherit"},
		{"empty pairs", host, Member{Mode: ModePairs}, "pairs"},
		{"pairs with addresses", host, Member{Mode: ModePairs, Pairs: pairs, Addresses: addresses}, "pairs"},
		{"pairs with SNIs", host, Member{Mode: ModePairs, Pairs: pairs, SNIs: snis}, "pairs"},
		{"unknown address", host, Member{Mode: ModePairs, Pairs: []Pair{{Address: "other", SNI: "*.example"}}}, "pairs[0].address"},
		{"missing SNI", host, Member{Mode: ModePairs, Pairs: []Pair{{Address: "a.example"}}}, "pairs[0].sni"},
		{"unexpected SNI", plain, Member{Mode: ModePairs, Pairs: pairs}, "pairs[0].sni"},
		{"duplicate pair", host, Member{Mode: ModePairs, Pairs: []Pair{pairs[0], {Address: " A.EXAMPLE ", SNI: "*.EXAMPLE"}}}, "pairs[1] is a duplicate"},
		{"product with pairs", host, Member{Mode: ModeProduct, Pairs: pairs, Addresses: addresses, SNIs: snis}, "product"},
		{"product missing addresses", host, Member{Mode: ModeProduct, SNIs: snis}, "addresses"},
		{"product missing SNIs", host, Member{Mode: ModeProduct, Addresses: addresses}, "snis"},
		{"product unexpected SNIs", plain, Member{Mode: ModeProduct, Addresses: addresses, SNIs: snis}, "snis"},
		{"blank address", plain, Member{Mode: ModeProduct, Addresses: []string{" "}}, "addresses[0]"},
		{"expanded wildcard", host, Member{Mode: ModeProduct, Addresses: addresses, SNIs: []string{"edge.example"}}, "snis[0]"},
		{"duplicate address", plain, Member{Mode: ModeProduct, Addresses: []string{"a.example", " A.EXAMPLE "}}, "addresses[1] is a duplicate"},
		{"duplicate SNI", host, Member{Mode: ModeProduct, Addresses: addresses, SNIs: []string{"*.example", "*.EXAMPLE"}}, "snis[1] is a duplicate"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, count, err := tc.m.normalize(tc.host); err == nil || !strings.Contains(err.Error(), tc.want) || count != 0 {
				t.Fatalf("got %d routes and %v, want no routes and error containing %q", count, err, tc.want)
			}
		})
	}
}

func TestMemberOutboundLimit(t *testing.T) {
	host := HostOptions{Addresses: []string{"a", "b"}, SNIs: []string{"x", "y"}}
	for _, tc := range []struct {
		ports int
		m     Member
	}{
		{math.MaxInt, Member{Mode: ModeInherit}},
		{MaxOutbounds/2 + 1, Member{Mode: ModePairs, Pairs: []Pair{{Address: "a", SNI: "x"}, {Address: "a", SNI: "y"}}}},
		{MaxOutbounds/4 + 1, Member{Mode: ModeProduct, Addresses: host.Addresses, SNIs: host.SNIs}},
	} {
		t.Run(tc.m.Mode, func(t *testing.T) {
			host.PortCount = tc.ports
			if _, count, err := tc.m.normalize(host); !errors.Is(err, errTooManyOutbounds) || count != 0 {
				t.Fatalf("got %d routes and %v, want outbound limit error", count, err)
			}
		})
	}
}
