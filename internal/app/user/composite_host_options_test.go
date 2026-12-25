package user

import (
	"slices"
	"testing"
)

func TestCompositeHostOptionsUsesRawHostAndInboundChoices(t *testing.T) {
	inbound := ResolvedInbound{
		"protocol": "vless", "port": "8443,443", "tls": "reality",
		"sni": []string{"a.example", "b.example"},
	}
	host := Host{
		ID: 12, IsDisabled: true, Address: "192.0.2.1, 192.0.2.2",
		AddressOptions: []string{"192.0.2.2", "{USERNAME}.*.example"},
		SNI:            new(" "), SNIOptions: []string{"A.example", "*.example"},
		HostOptions: []string{"header.example"}, AddressMode: "ttl",
	}
	options, err := CompositeHostOptions(host, inbound)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(options.Addresses, []string{"192.0.2.1", "192.0.2.2", "{USERNAME}.*.example"}) ||
		!slices.Equal(options.SNIs, []string{"a.example", "b.example", "*.example"}) || options.PortCount != 2 {
		t.Fatalf("unexpected inherited choices: %+v", options)
	}

	host.Port = new(int64(9443))
	host.SNI = new("primary.example")
	options, err = CompositeHostOptions(host, inbound)
	if err != nil {
		t.Fatal(err)
	}
	if options.PortCount != 1 || !slices.Equal(options.SNIs, []string{"primary.example", "A.example", "*.example"}) {
		t.Fatalf("unexpected host overrides: %+v", options)
	}
	if inbound["port"] != "8443,443" || joinStringList(inbound["sni"]) != "a.example,b.example" {
		t.Fatal("host overrides changed the source inbound")
	}
}

func TestCompositeHostOptionsUsesEffectiveSecurity(t *testing.T) {
	host := Host{ID: 1, Address: "example.com", SNI: new("a.example")}
	for _, tc := range []struct {
		protocol, security string
		wantSNI            bool
	}{
		{"vless", "", false},
		{"vmess", "tls", true},
		{"trojan", "tls", true},
		{"shadowsocks", "", false},
		{"hysteria", "", true},
	} {
		t.Run(tc.protocol, func(t *testing.T) {
			host.Security = tc.security
			inbound := ResolvedInbound{"protocol": tc.protocol, "port": 443, "tls": "none", "mport": "8443,9443-9450"}
			options, err := CompositeHostOptions(host, inbound)
			if err != nil {
				t.Fatal(err)
			}
			if options.PortCount != 1 || (len(options.SNIs) > 0) != tc.wantSNI {
				t.Fatalf("unexpected choices: %+v", options)
			}
		})
	}
}

func TestCompositeHostOptionsRejectsInvalidPortsAndUnsupportedProtocols(t *testing.T) {
	for _, inbound := range []ResolvedInbound{
		{"protocol": "vless"}, {"protocol": "vless", "port": "443,443"},
		{"protocol": "vless", "port": "443,invalid"}, {"protocol": "trojan", "port": 65536},
		{"protocol": "ssh", "port": 22}, {"protocol": "wireguard", "port": 51820},
		{"protocol": "masque", "port": 443},
	} {
		if _, err := CompositeHostOptions(Host{ID: 1, Address: "example.com"}, inbound); err == nil {
			t.Errorf("accepted invalid inbound: %v", inbound)
		}
	}
}

func TestCompositeHostOptionsReservedInboundTag(t *testing.T) {
	inbound := ResolvedInbound{"protocol": "vless", "port": 443}
	for _, tag := range []string{"info", " InFo\t"} {
		if _, err := CompositeHostOptions(Host{ID: 1, InboundTag: tag}, inbound); err == nil {
			t.Errorf("accepted reserved tag %q", tag)
		}
	}
	if _, err := CompositeHostOptions(Host{ID: 1, InboundTag: "info-edge"}, inbound); err != nil {
		t.Fatal(err)
	}
}
