//go:build cgo

package user

import (
	"context"
	"database/sql"
	"path/filepath"
	"strings"
	"testing"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

func TestUserOnlineCountFromTrackingTables(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite3", "file:"+filepath.Join(t.TempDir(), "online.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	now := time.Now().UTC()
	recent := now.Format("2006-01-02 15:04:05.000000")
	stale := now.Add(-time.Hour).Format("2006-01-02 15:04:05.000000")
	statements := []string{
		`CREATE TABLE nodes (id INTEGER PRIMARY KEY, status TEXT)`,
		`INSERT INTO nodes (id, status) VALUES (1, 'connected'), (2, 'deleted')`,
		`CREATE TABLE user_online_ips (node_id INTEGER, user_id INTEGER, protocol TEXT, ip TEXT, last_seen_at DATETIME)`,
		`CREATE TABLE vpn_user_sessions (node_id INTEGER, user_id INTEGER, protocol TEXT, session_id TEXT, assigned_ip TEXT, client_ip TEXT, ended_at DATETIME, last_seen_at DATETIME)`,
	}
	for _, statement := range statements {
		if _, err := db.ExecContext(ctx, statement); err != nil {
			t.Fatal(err)
		}
	}
	inserts := []struct {
		query string
		args  []any
	}{
		// Two distinct recent Xray IPs (one duplicated across nodes).
		{`INSERT INTO user_online_ips VALUES (1, 7, 'xray', '198.51.100.1', ?)`, []any{recent}},
		{`INSERT INTO user_online_ips VALUES (1, 7, 'xray', '198.51.100.1', ?)`, []any{recent}},
		{`INSERT INTO user_online_ips VALUES (1, 7, 'xray', '198.51.100.2', ?)`, []any{recent}},
		// Stale, deleted-node and other-user rows must not count.
		{`INSERT INTO user_online_ips VALUES (1, 7, 'xray', '198.51.100.3', ?)`, []any{stale}},
		{`INSERT INTO user_online_ips VALUES (2, 7, 'xray', '198.51.100.4', ?)`, []any{recent}},
		{`INSERT INTO user_online_ips VALUES (1, 8, 'xray', '198.51.100.5', ?)`, []any{recent}},
		// Session sharing an Xray client IP is not double counted;
		// a session with a new client IP and one without client IP count.
		{`INSERT INTO vpn_user_sessions VALUES (1, 7, 'wireguard', 's1', '10.0.0.2', '198.51.100.1', NULL, ?)`, []any{recent}},
		{`INSERT INTO vpn_user_sessions VALUES (1, 7, 'openvpn', 's2', '10.0.0.3', '203.0.113.9', NULL, ?)`, []any{recent}},
		{`INSERT INTO vpn_user_sessions VALUES (1, 7, 'l2tp', 's3', '10.0.0.4', '', NULL, ?)`, []any{recent}},
		{`INSERT INTO vpn_user_sessions VALUES (1, 7, 'l2tp', 's4', '10.0.0.5', '', ?, ?)`, []any{recent, recent}},
	}
	for _, insert := range inserts {
		if _, err := db.ExecContext(ctx, insert.query, insert.args...); err != nil {
			t.Fatal(err)
		}
	}
	count, err := NewRepository(db, "sqlite").UserOnlineCount(ctx, 7)
	if err != nil {
		t.Fatal(err)
	}
	if count != 4 {
		t.Fatalf("expected 4 online endpoints, got %d", count)
	}
}

func TestUserOnlineCountMissingTables(t *testing.T) {
	db, err := sql.Open("sqlite3", "file:"+filepath.Join(t.TempDir(), "empty.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	count, err := NewRepository(db, "sqlite").UserOnlineCount(context.Background(), 7)
	if err != nil || count != 0 {
		t.Fatalf("expected 0 without tracking tables, got %d, %v", count, err)
	}
}

func TestSubscriptionAnnounceAndContext(t *testing.T) {
	settings := SubscriptionSettings{
		SubscriptionAnnounce:    "Hello {USERNAME}",
		SubscriptionAnnounceURL: "https://example.com/{USERNAME}",
	}
	user := UserDetail{ID: 7, Username: "alice", Status: "limited", OnlineCount: 3}
	announce, announceURL := subscriptionAnnounce(user, settings, "https://panel.example/sub/token")
	if announce != "Hello alice" || announceURL != "https://example.com/alice" {
		t.Fatalf("unexpected announce %q %q", announce, announceURL)
	}
	html, err := renderSubscriptionPageTemplate(
		`{{ user.online_count }}|{{ announce }}|{{ announce_url }}`,
		user, nil, "", "", "", "token",
		map[string]any{"online_count": int64(3), "announce": announce, "announce_url": announceURL},
	)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(html, "3|Hello alice|https://example.com/alice") {
		t.Fatalf("unexpected rendered context %q", html)
	}
}

func TestRedactPlaceholderUserDropsRealConfigs(t *testing.T) {
	user := UserDetail{
		configUser:    &ConfigLinkUser{CredentialKey: "key"},
		Links:         []string{"vless://real"},
		Proxies:       map[string]map[string]any{"vless": {"id": "secret"}},
		Credentials:   map[string]string{"pass": "secret"},
		CredentialKey: "key",
		LinkData:      []map[string]any{{"a": 1}},
	}
	out := redactPlaceholderUser(user, "disabled")
	if len(out.Links) != 1 || out.Links[0] == "vless://real" {
		t.Fatalf("links not replaced: %v", out.Links)
	}
	if out.configUser != nil || len(out.Proxies) != 0 || out.Credentials != nil || out.CredentialKey != "" || out.LinkData != nil {
		t.Fatalf("secrets left in placeholder user: %+v", out)
	}
}
