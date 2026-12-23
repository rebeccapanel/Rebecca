package user

import (
	"context"
	"database/sql"
	"encoding/base64"
	"net/url"
	"strings"
	"testing"
)

func testWGPrivateKey() string {
	key := make([]byte, 32)
	for i := range key {
		key[i] = byte(i + 1)
	}
	key[0] &= 248
	key[31] &= 127
	key[31] |= 64
	return base64.StdEncoding.EncodeToString(key)
}

func TestWGIPv4AddressForUserIsUniqueAndSkipsServer(t *testing.T) {
	seen := make(map[string]struct{}, 20000)
	for id := int64(1); id <= 20000; id++ {
		address := WGIPv4AddressForUser(id, "10.69.0.0/16", "10.69.0.1/16")
		if address == "10.69.0.1" {
			t.Fatal("assigned the WireGuard server address to a user")
		}
		if _, exists := seen[address]; exists {
			t.Fatalf("duplicate WireGuard address %s for user %d", address, id)
		}
		seen[address] = struct{}{}
	}
}

func TestWGIPv4AddressesPersistsCollisionResolution(t *testing.T) {
	db, err := sql.Open("sqlite", "file:wg-addresses?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`CREATE TABLE wireguard_peer_addresses (
		inbound_tag TEXT NOT NULL,
		user_id INTEGER NOT NULL,
		pool TEXT NOT NULL,
		server_address TEXT NOT NULL,
		address TEXT NOT NULL,
		PRIMARY KEY (inbound_tag, user_id),
		UNIQUE (inbound_tag, address)
	)`); err != nil {
		t.Fatal(err)
	}

	repo := NewRepository(db, "sqlite")
	ids := []int64{103, 65636, 6120, 8692}
	first, err := repo.WGIPv4Addresses(context.Background(), "wg", ids, "10.69.0.0/16", "10.69.0.1/16")
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]struct{}{}
	for _, id := range ids {
		if _, duplicate := seen[first[id]]; duplicate {
			t.Fatalf("duplicate persisted address %s", first[id])
		}
		seen[first[id]] = struct{}{}
	}
	second, err := repo.WGIPv4Addresses(context.Background(), "wg", []int64{65636, 103}, "10.69.0.0/16", "10.69.0.1/16")
	if err != nil {
		t.Fatal(err)
	}
	if second[103] != first[103] || second[65636] != first[65636] {
		t.Fatalf("WireGuard addresses changed: first=%v second=%v", first, second)
	}
}

func TestWGIPv4AddressesOnlyTouchesRequestedUsers(t *testing.T) {
	db, err := sql.Open("sqlite", "file:wg-addresses-scoped?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`CREATE TABLE wireguard_peer_addresses (
		inbound_tag TEXT NOT NULL,
		user_id INTEGER NOT NULL,
		pool TEXT NOT NULL,
		server_address TEXT NOT NULL,
		address TEXT NOT NULL,
		PRIMARY KEY (inbound_tag, user_id),
		UNIQUE (inbound_tag, address)
	)`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO wireguard_peer_addresses (inbound_tag, user_id, pool, server_address, address) VALUES
		('wg', 999, '10.8.0.0/24', '10.8.0.1', '10.8.0.9'),
		('wg', 1000, '10.69.0.0/16', '10.69.0.1', '10.69.0.9')`); err != nil {
		t.Fatal(err)
	}

	repo := NewRepository(db, "sqlite")
	addresses, err := repo.WGIPv4Addresses(context.Background(), "wg", []int64{7}, "10.69.0.0/16", "10.69.0.1/16")
	if err != nil {
		t.Fatal(err)
	}
	if addresses[7] == "" {
		t.Fatalf("expected assigned address, got %#v", addresses)
	}
	var unrelated int
	if err := db.QueryRow(`SELECT COUNT(*) FROM wireguard_peer_addresses WHERE inbound_tag = 'wg' AND user_id IN (999, 1000)`).Scan(&unrelated); err != nil {
		t.Fatal(err)
	}
	if unrelated != 2 {
		t.Fatalf("unrelated rows were changed, count=%d", unrelated)
	}
}

func TestOVIPv4AddressesPersistUniqueAssignments(t *testing.T) {
	db, err := sql.Open("sqlite", "file:ov-addresses?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`CREATE TABLE wireguard_peer_addresses (
		inbound_tag TEXT NOT NULL,
		user_id INTEGER NOT NULL,
		pool TEXT NOT NULL,
		server_address TEXT NOT NULL,
		address TEXT NOT NULL,
		PRIMARY KEY (inbound_tag, user_id),
		UNIQUE (inbound_tag, address)
	)`); err != nil {
		t.Fatal(err)
	}

	repo := NewRepository(db, "sqlite")
	addresses, err := repo.OVIPv4Addresses(context.Background(), "ov-main", []int64{1, 2, 3}, "10.66.0.0/29")
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]struct{}{}
	for _, id := range []int64{1, 2, 3} {
		if addresses[id] == "" || addresses[id] == "10.66.0.1" {
			t.Fatalf("bad OV address for user %d: %#v", id, addresses)
		}
		if _, duplicate := seen[addresses[id]]; duplicate {
			t.Fatalf("duplicate OV address %s", addresses[id])
		}
		seen[addresses[id]] = struct{}{}
	}
	var rows int
	if err := db.QueryRow(`SELECT COUNT(*) FROM wireguard_peer_addresses WHERE inbound_tag = 'openvpn:ov-main'`).Scan(&rows); err != nil {
		t.Fatal(err)
	}
	if rows != 3 {
		t.Fatalf("expected three persisted OV addresses, got %d", rows)
	}
}

func TestWGSubscriptionPathUsesHostTag(t *testing.T) {
	req, ok := resolvePrefixedSubscriptionPath("/sub/alice-token/wg/germany-12.conf", "/sub/")
	if !ok {
		t.Fatal("expected WG subscription path to resolve")
	}
	if req.ClientType != "wireguard" {
		t.Fatalf("client type = %q", req.ClientType)
	}
	if req.HostTag != "germany-12" {
		t.Fatalf("host tag = %q", req.HostTag)
	}
}

func TestWGProfileFilenameIsAndroidCompatible(t *testing.T) {
	filename := WGProfileFilename("alice", "slalwow-wireguard")
	name := strings.TrimSuffix(filename, ".conf")
	if len(name) > wgAndroidTunnelNameMaxLength {
		t.Fatalf("WireGuard tunnel name is too long: %q", name)
	}
	if strings.ContainsAny(name, "-.+=~") {
		t.Fatalf("WireGuard tunnel name contains a non-portable character: %q", name)
	}
	if filename != WGProfileFilename("another-user", "slalwow-wireguard") {
		t.Fatalf("profile filename must not depend on username: %q", filename)
	}
	if filename == WGProfileFilename("alice", "slalwow-wireguard-two") {
		t.Fatalf("long host names must keep distinct profile filenames: %q", filename)
	}
}

func TestBuildWGProfileMaterialBuildsConfAndURI(t *testing.T) {
	material, err := buildWGProfileMaterial(
		ConfigLinkUser{ID: 42, Username: "alice", CredentialKey: "0123456789abcdef0123456789abcdef"},
		"WG Edge",
		"vpn.example.com",
		ResolvedInbound{
			"protocol": "wireguard",
			"port":     51820,
			"settings": map[string]any{
				"private_key":  testWGPrivateKey(),
				"address_pool": "10.69.0.0/16",
				"dns_servers":  []string{"1.1.1.1"},
				"mtu":          1420,
			},
		},
		Host{DNSPrimary: "9.9.9.9", DNSSecondary: "149.112.112.112"},
		true,
	)
	if err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{
		"[Interface]\n",
		"PrivateKey = ",
		"Address = ",
		"DNS = 9.9.9.9, 149.112.112.112\n",
		"MTU = 1420\n",
		"[Peer]\n",
		"Endpoint = vpn.example.com:51820\n",
		"AllowedIPs = 0.0.0.0/0\n",
		"PersistentKeepalive = 25\n",
	} {
		if !strings.Contains(material.Body, expected) {
			t.Fatalf("expected %q in WireGuard profile:\n%s", expected, material.Body)
		}
	}
	parsed, err := url.Parse(material.Link)
	if err != nil {
		t.Fatalf("parse wg link: %v", err)
	}
	if parsed.Scheme != "wireguard" || parsed.Host != "vpn.example.com:51820" || parsed.User == nil || parsed.User.Username() == "" {
		t.Fatalf("unexpected wg URI endpoint: %s", material.Link)
	}
	query := parsed.Query()
	if query.Get("publickey") == "" {
		t.Fatalf("wg URI is missing keys: %s", material.Link)
	}
	if local := query.Get("address"); !strings.HasSuffix(local, "/32") {
		t.Fatalf("address should be a client /32, got %q", local)
	}
	if reserved := query.Get("reserved"); reserved != "" {
		t.Fatalf("reserved must be absent unless configured, got %q", reserved)
	}
	if dns := query.Get("dns"); dns != "9.9.9.9,149.112.112.112" {
		t.Fatalf("DNS must come from host settings, got %q", dns)
	}
}

func TestBuildConfigLinksEmitsWireGuardURI(t *testing.T) {
	serviceID := int64(1)
	links, err := BuildConfigLinks(
		ConfigLinkUser{
			ID:            7,
			Username:      "alice",
			Status:        "active",
			ServiceID:     &serviceID,
			CredentialKey: "0123456789abcdef0123456789abcdef",
			ServiceHostOrders: map[int64]int64{
				1: 0,
			},
		},
		map[string]ResolvedInbound{
			"wg-main": {
				"tag":      "wg-main",
				"protocol": "wireguard",
				"port":     int64(51820),
				"settings": map[string]any{
					"private_key":  testWGPrivateKey(),
					"address_pool": "10.69.0.0/16",
				},
			},
		},
		[]string{"wg-main"},
		[]Host{{
			ID:           1,
			InboundTag:   "wg-main",
			Remark:       "WG Edge",
			Address:      "vpn.example.com",
			DNSPrimary:   "1.1.1.1",
			DNSSecondary: "8.8.8.8",
			ServiceIDs:   []int64{1},
		}},
		map[string][]byte{},
		false,
	)
	if err != nil {
		t.Fatalf("BuildConfigLinks error: %v", err)
	}
	if len(links.Links) != 1 {
		t.Fatalf("expected one WireGuard link, got %#v", links.Links)
	}
	if !strings.HasPrefix(links.Links[0], "wireguard://") || !strings.Contains(links.Links[0], "@vpn.example.com:51820?") {
		t.Fatalf("unexpected WireGuard link: %s", links.Links[0])
	}
	for _, want := range []string{"address=", "publickey=", "dns=1.1.1.1%2C8.8.8.8"} {
		if !strings.Contains(links.Links[0], want) {
			t.Fatalf("WireGuard link missing %q: %s", want, links.Links[0])
		}
	}
	if strings.Contains(links.Links[0], "reserved=") {
		t.Fatalf("WireGuard link must not carry reserved bytes unless configured: %s", links.Links[0])
	}
}

func TestBuildWGURIReservedOnlyWhenConfigured(t *testing.T) {
	plain := buildWGURI("r", "vpn.example.com", "51820", "priv", "10.0.0.2/32", "pub", map[string]any{})
	if strings.Contains(plain, "reserved=") {
		t.Fatalf("unexpected reserved in %s", plain)
	}
	configured := buildWGURI("r", "vpn.example.com", "51820", "priv", "10.0.0.2/32", "pub", map[string]any{"reserved": "1,2,3"})
	if !strings.Contains(configured, "reserved=1%2C2%2C3") {
		t.Fatalf("configured reserved missing in %s", configured)
	}
}

func TestWGConfigBodyCarriesPresharedKey(t *testing.T) {
	settings := map[string]any{"pre_shared_key": "psk-value", "allowed_ips": []string{"0.0.0.0/0"}}
	body := buildWGConfigBody("priv", "10.0.0.2/32", "pub", "example.com:51820", settings)
	if !strings.Contains(body, "PublicKey = pub\nPresharedKey = psk-value\n") {
		t.Fatalf("missing preshared key:\n%s", body)
	}
	if strings.Contains(buildWGConfigBody("priv", "10.0.0.2/32", "pub", "example.com:51820", map[string]any{}), "PresharedKey") {
		t.Fatal("no preshared key line without a key")
	}
}
