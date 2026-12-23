package nodecontroller

import (
	"context"
	"database/sql"
	"fmt"
	"path/filepath"
	"sync"
	"testing"
	"time"

	nodev1 "github.com/rebeccapanel/rebecca/internal/proto/node/v1"
	_ "modernc.org/sqlite"
)

func TestOnlineIPSamplesUseSnapshotObservationTime(t *testing.T) {
	before := time.Now().UTC()
	got := onlineIPSamplesFromBatch([]*nodev1.OnlineUserIP{{
		Uid: "42.user",
		Ips: []*nodev1.OnlineIP{{Ip: "198.51.100.10", LastSeenUnix: 1}},
	}})
	after := time.Now().UTC()
	if len(got) != 1 {
		t.Fatalf("samples=%d want=1", len(got))
	}
	if got[0].LastSeenAt.Before(before) || got[0].LastSeenAt.After(after) {
		t.Fatalf("last seen %s is outside snapshot window %s..%s", got[0].LastSeenAt, before, after)
	}
}

func TestStoreNodeOnlineIPsHandlesConcurrentThreeThousandSampleCycle(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", "file:"+filepath.Join(t.TempDir(), "online-ip-load.db")+"?_pragma=busy_timeout(30000)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(8)

	if _, err := db.ExecContext(ctx, `CREATE TABLE user_online_ips (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		node_id INTEGER NOT NULL,
		user_id INTEGER NOT NULL,
		protocol TEXT NOT NULL,
		ip TEXT NOT NULL,
		first_seen_at DATETIME NULL,
		last_seen_at DATETIME NOT NULL,
		UNIQUE(node_id, user_id, protocol, ip)
	)`); err != nil {
		t.Fatal(err)
	}

	repo := NewRepository(db, "sqlite")
	now := time.Now().UTC()
	errs := make(chan error, 8)
	var wg sync.WaitGroup
	for nodeID := int64(1); nodeID <= 8; nodeID++ {
		wg.Add(1)
		go func(nodeID int64) {
			defer wg.Done()
			samples := make([]OnlineIPSample, 375)
			for i := range samples {
				samples[i] = OnlineIPSample{
					UserID:     nodeID*1000 + int64(i),
					Protocol:   "xray",
					IP:         fmt.Sprintf("203.0.%d.%d", nodeID, i%250+1),
					LastSeenAt: now,
				}
			}
			errs <- repo.StoreNodeOnlineIPs(ctx, nodeID, samples)
		}(nodeID)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}

	var count int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM user_online_ips`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 3000 {
		t.Fatalf("stored rows = %d, want 3000", count)
	}
}

func TestXrayIPBlocksForLimiterEndpoints(t *testing.T) {
	base := time.Date(2026, 7, 10, 12, 0, 0, 0, time.UTC)
	blocks := xrayIPBlocksForLimiterEndpoints([]limiterEndpoint{
		{NodeID: 1, UserID: 42, Limit: 2, Protocol: "ov", IP: "198.51.100.10", AssignedIP: "10.66.0.2", LastSeenAt: base},
		{NodeID: 1, UserID: 42, Limit: 2, Protocol: "xray", IP: "203.0.113.20", LastSeenAt: base.Add(time.Second)},
		{NodeID: 1, UserID: 42, Limit: 2, Protocol: "xray", IP: "203.0.113.21", LastSeenAt: base.Add(2 * time.Second)},
	})

	if len(blocks) != 1 {
		t.Fatalf("expected one xray IP block, got %d", len(blocks))
	}
	if got, want := blocks[0].GetIp(), "203.0.113.21"; got != want {
		t.Fatalf("blocked IP = %q, want %q", got, want)
	}
	if got, want := blocks[0].GetUserUid(), "42"; got != want {
		t.Fatalf("blocked UID = %q, want %q", got, want)
	}
}

func TestNormalizedOnlineIPSamplesDeduplicatesAndSorts(t *testing.T) {
	base := time.Date(2026, 8, 9, 12, 0, 0, 0, time.UTC)
	got := normalizedOnlineIPSamples([]OnlineIPSample{
		{UserID: 9, Protocol: "XRay", IP: "2001:0db8::1", LastSeenAt: base},
		{UserID: 2, Protocol: "", IP: "203.0.113.2", LastSeenAt: base},
		{UserID: 9, Protocol: "xray", IP: "2001:db8::1", LastSeenAt: base.Add(time.Second)},
		{UserID: 0, Protocol: "xray", IP: "203.0.113.9", LastSeenAt: base},
		{UserID: 3, Protocol: "xray", IP: "127.0.0.1", LastSeenAt: base},
	})

	if len(got) != 2 {
		t.Fatalf("normalized sample count = %d, want 2: %#v", len(got), got)
	}
	if got[0].UserID != 2 || got[0].Protocol != "xray" || got[0].IP != "203.0.113.2" {
		t.Fatalf("first normalized sample = %#v", got[0])
	}
	if got[1].UserID != 9 || got[1].IP != "2001:db8::1" || !got[1].LastSeenAt.Equal(base.Add(time.Second)) {
		t.Fatalf("deduplicated sample = %#v", got[1])
	}
}

func TestXrayIPBlocksForLimiterEndpointsUnlimited(t *testing.T) {
	blocks := xrayIPBlocksForLimiterEndpoints([]limiterEndpoint{
		{NodeID: 1, UserID: 42, Limit: 0, Protocol: "wg", IP: "198.51.100.10", LastSeenAt: time.Now()},
		{NodeID: 1, UserID: 42, Limit: 0, Protocol: "xray", IP: "203.0.113.20", LastSeenAt: time.Now()},
	})
	if len(blocks) != 0 {
		t.Fatalf("expected no blocks for unlimited user, got %d", len(blocks))
	}
}

func TestXrayIPBlocksIgnoreTunneledVPNAssignedIP(t *testing.T) {
	base := time.Date(2026, 7, 10, 12, 0, 0, 0, time.UTC)
	blocks := xrayIPBlocksForLimiterEndpoints([]limiterEndpoint{
		{NodeID: 1, UserID: 42, Limit: 1, Protocol: "ov", IP: "198.51.100.10", AssignedIP: "10.66.0.2", LastSeenAt: base},
		{NodeID: 1, UserID: 42, Limit: 1, Protocol: "xray", IP: "10.66.0.2", LastSeenAt: base.Add(time.Second)},
	})
	if len(blocks) != 0 {
		t.Fatalf("expected tunneled VPN-assigned Xray IP to be ignored, got %d blocks", len(blocks))
	}
}

func TestXrayIPBlocksTreatSameClientIPAsOneDevice(t *testing.T) {
	base := time.Date(2026, 7, 10, 12, 0, 0, 0, time.UTC)
	blocks := xrayIPBlocksForLimiterEndpoints([]limiterEndpoint{
		{NodeID: 1, UserID: 42, Limit: 2, Protocol: "wg", IP: "198.51.100.10", AssignedIP: "10.69.0.2", LastSeenAt: base},
		{NodeID: 1, UserID: 42, Limit: 2, Protocol: "ov", IP: "198.51.100.11", AssignedIP: "10.66.0.2", LastSeenAt: base.Add(time.Second)},
		{NodeID: 1, UserID: 42, Limit: 2, Protocol: "xray", IP: "198.51.100.10", LastSeenAt: base.Add(3 * time.Second)},
		{NodeID: 1, UserID: 42, Limit: 2, Protocol: "xray", IP: "198.51.100.12", LastSeenAt: base.Add(2 * time.Second)},
	})
	if len(blocks) != 1 {
		t.Fatalf("expected one excess Xray IP block, got %d", len(blocks))
	}
	if got, want := blocks[0].GetIp(), "198.51.100.12"; got != want {
		t.Fatalf("blocked IP = %q, want %q", got, want)
	}
}

func TestActiveLimiterEndpointsForNodeCountsVPNSessionsAcrossNodes(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", "file:"+filepath.Join(t.TempDir(), "ip-limiter.db")+"?_pragma=busy_timeout(30000)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	if _, err := db.ExecContext(ctx, `
CREATE TABLE users (
	id INTEGER PRIMARY KEY,
	ip_limit INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE user_online_ips (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	node_id INTEGER NOT NULL,
	user_id INTEGER NOT NULL,
	protocol TEXT NOT NULL,
	ip TEXT NOT NULL,
	first_seen_at DATETIME NULL,
	last_seen_at DATETIME NOT NULL,
	UNIQUE(node_id, user_id, protocol, ip)
);
CREATE TABLE vpn_user_sessions (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	node_id INTEGER NOT NULL,
	user_id INTEGER NOT NULL,
	protocol TEXT NOT NULL,
	session_id TEXT NOT NULL,
	assigned_ip TEXT NULL,
	client_ip TEXT NULL,
	started_at DATETIME NULL,
	last_seen_at DATETIME NOT NULL,
	ended_at DATETIME NULL,
	UNIQUE(node_id, session_id)
);`); err != nil {
		t.Fatal(err)
	}

	base := time.Date(2026, 7, 10, 12, 0, 0, 0, time.UTC)
	ts := func(offset time.Duration) string {
		return base.Add(offset).Format("2006-01-02 15:04:05")
	}
	if _, err := db.ExecContext(ctx, `
INSERT INTO users (id, ip_limit) VALUES (42, 2), (99, 1);
INSERT INTO user_online_ips (node_id, user_id, protocol, ip, first_seen_at, last_seen_at) VALUES
	(7, 42, 'xray', '203.0.113.20', ?, ?),
	(8, 99, 'xray', '203.0.113.99', ?, ?);
INSERT INTO vpn_user_sessions (node_id, user_id, protocol, session_id, assigned_ip, client_ip, started_at, last_seen_at, ended_at) VALUES
	(70, 42, 'wg', 'wg-one', '10.1.0.2', '198.51.100.10', ?, ?, NULL),
	(71, 42, 'ov', 'ov-two', '10.2.0.2', '198.51.100.11', ?, ?, NULL),
	(72, 99, 'wg', 'wg-other-user', '10.3.0.2', '198.51.100.99', ?, ?, NULL);`,
		ts(0), ts(0), ts(0), ts(0),
		ts(-2*time.Second), ts(-2*time.Second), ts(-1*time.Second), ts(-1*time.Second), ts(-1*time.Second), ts(-1*time.Second)); err != nil {
		t.Fatal(err)
	}

	repo := NewRepository(db, "sqlite")
	endpoints, err := repo.activeLimiterEndpointsForNode(ctx, 7, base.Add(-time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if got, want := len(endpoints), 3; got != want {
		t.Fatalf("endpoint count = %d, want %d: %#v", got, want, endpoints)
	}
	for _, endpoint := range endpoints {
		if endpoint.UserID != 42 {
			t.Fatalf("unexpected endpoint for unrelated user: %#v", endpoint)
		}
	}

	blocks := xrayIPBlocksForLimiterEndpoints(endpoints)
	if len(blocks) != 1 {
		t.Fatalf("expected one xray block, got %d", len(blocks))
	}
	if got, want := blocks[0].GetIp(), "203.0.113.20"; got != want {
		t.Fatalf("blocked IP = %q, want %q", got, want)
	}
}

func resetIPLimitState() {
	ipExcessSince.Lock()
	ipExcessSince.items = map[string]time.Time{}
	ipExcessSince.Unlock()
	ipBlockHolds.Lock()
	ipBlockHolds.items = map[string]*ipBlockHold{}
	ipBlockHolds.Unlock()
}

func TestIPLimitIgnoresShortOverlapFromAnIPChange(t *testing.T) {
	resetIPLimitState()
	t.Cleanup(resetIPLimitState)
	start := time.Date(2026, 12, 23, 10, 0, 0, 0, time.UTC)
	excess := []*nodev1.IPBlockEntry{{Ip: "203.0.113.7", UserUid: "42", TtlSeconds: ipBlockTTLSeconds}}
	for elapsed := time.Duration(0); elapsed <= 20*time.Second; elapsed += 5 * time.Second {
		if confirmed := confirmedExcessBlocks(excess, start.Add(elapsed)); len(confirmed) != 0 {
			t.Fatalf("an overlap of %s must not block", elapsed)
		}
	}
	if confirmed := confirmedExcessBlocks(nil, start.Add(25*time.Second)); len(confirmed) != 0 {
		t.Fatal("nothing to block once the old IP is gone")
	}
	if confirmed := confirmedExcessBlocks(excess, start.Add(30*time.Second)); len(confirmed) != 0 {
		t.Fatal("a device that came back starts counting from zero")
	}
}

func TestIPLimitBlocksAPersistentExtraDevice(t *testing.T) {
	resetIPLimitState()
	t.Cleanup(resetIPLimitState)
	start := time.Date(2026, 12, 23, 10, 0, 0, 0, time.UTC)
	excess := []*nodev1.IPBlockEntry{{Ip: "203.0.113.7", UserUid: "42", TtlSeconds: ipBlockTTLSeconds}}
	var confirmed map[string]struct{}
	for elapsed := time.Duration(0); elapsed <= ipLimitConfirmAfter; elapsed += 5 * time.Second {
		confirmed = confirmedExcessBlocks(excess, start.Add(elapsed))
	}
	if _, ok := confirmed["42|203.0.113.7"]; !ok {
		t.Fatal("a second device that stays online past the confirmation time must be blocked")
	}
	other := &nodev1.IPBlockEntry{Ip: "198.51.100.1", UserUid: "43", TtlSeconds: ipBlockTTLSeconds}
	kept := onlyConfirmedBlocks([]*nodev1.IPBlockEntry{excess[0], other}, confirmed)
	if len(kept) != 1 || kept[0].GetIp() != "203.0.113.7" {
		t.Fatalf("only confirmed devices are sent to the node: %v", kept)
	}
}
