package nodecontroller

import (
	"context"
	"database/sql"
	"math"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	_ "modernc.org/sqlite"
)

func TestRepositoryTouchesOnlineUsersExternalMySQL(t *testing.T) {
	rawURL := strings.TrimSpace(os.Getenv("REBECCA_TEST_DATABASE_URL"))
	if !strings.HasPrefix(rawURL, "mysql+") {
		t.Skip("external MySQL or MariaDB is not configured")
	}
	parsed, err := url.Parse(strings.Replace(rawURL, "mysql+pymysql://", "mysql://", 1))
	if err != nil {
		t.Fatal(err)
	}
	password, _ := parsed.User.Password()
	dsn := parsed.User.Username() + ":" + password + "@tcp(" + parsed.Host + ")" + parsed.Path + "?parseTime=true"
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	const userID int64 = 2000000001
	const nodeID int64 = 2000000001
	const userBatchID = "external-mysql-user-stage"
	const outboundBatchID = "external-mysql-outbound-stage"
	defer func() {
		_, _ = db.ExecContext(ctx, `DELETE FROM node_usage_user_queue WHERE node_id = ? AND batch_id = ?`, nodeID, userBatchID)
		_, _ = db.ExecContext(ctx, `DELETE FROM node_usage_outbound_queue WHERE node_id = ? AND batch_id = ?`, nodeID, outboundBatchID)
		_, _ = db.ExecContext(ctx, `DELETE FROM user_presence WHERE user_id = ?`, userID)
		_, _ = db.ExecContext(ctx, `DELETE FROM users WHERE id = ?`, userID)
	}()
	_, _ = db.ExecContext(ctx, `DELETE FROM node_usage_user_queue WHERE node_id = ? AND batch_id = ?`, nodeID, userBatchID)
	_, _ = db.ExecContext(ctx, `DELETE FROM node_usage_outbound_queue WHERE node_id = ? AND batch_id = ?`, nodeID, outboundBatchID)
	_, _ = db.ExecContext(ctx, `DELETE FROM user_presence WHERE user_id = ?`, userID)
	_, _ = db.ExecContext(ctx, `DELETE FROM users WHERE id = ?`, userID)
	if _, err := db.ExecContext(ctx, `INSERT INTO users (id, username, status) VALUES (?, 'online-sql-check', 'active')`, userID); err != nil {
		t.Fatal(err)
	}
	repo := NewRepository(db, "mysql")
	if err := repo.TouchUsersOnline(ctx, []int64{userID}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `UPDATE user_presence SET online_at = DATE_SUB(online_at, INTERVAL 1 MINUTE) WHERE user_id = ?`, userID); err != nil {
		t.Fatal(err)
	}
	if err := repo.TouchUsersOnline(ctx, []int64{userID}); err != nil {
		t.Fatal(err)
	}
	assertInt64(t, db, `SELECT COUNT(*) FROM user_presence WHERE user_id = 2000000001 AND online_at >= DATE_SUB(UTC_TIMESTAMP(), INTERVAL 10 SECOND)`, 1)

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	now := time.Now().UTC()
	if err := repo.insertStagedUserUsage(ctx, tx, nodeID, userBatchID, map[int64]int64{userID: 1}, now); err != nil {
		t.Fatal(err)
	}
	if err := repo.insertStagedOutboundUsage(ctx, tx, nodeID, outboundBatchID, map[string]OutboundUsageDelta{"direct": {Up: 1}}, nil, now); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	assertInt64(t, db, `SELECT COUNT(*) FROM node_usage_user_queue WHERE node_id = 2000000001 AND batch_id = 'external-mysql-user-stage' AND history_processed_at IS NULL`, 1)
	assertInt64(t, db, `SELECT COUNT(*) FROM node_usage_outbound_queue WHERE node_id = 2000000001 AND batch_id = 'external-mysql-outbound-stage' AND history_processed_at IS NULL`, 1)
}

func TestRepositoryPersistsCollectedUsageAccounting(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", "file:"+filepath.Join(t.TempDir(), "usage.db")+"?_pragma=busy_timeout(30000)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	createUsageTables(t, ctx, db)

	_, err = db.ExecContext(ctx, `
INSERT INTO admins (id, users_usage, lifetime_usage) VALUES (1, 0, 0);
INSERT INTO services (id, used_traffic, lifetime_used_traffic, users_usage, updated_at) VALUES (2, 0, 0, 0, CURRENT_TIMESTAMP);
INSERT INTO service_admins (admin_id, service_id, used_traffic, lifetime_used_traffic, updated_at) VALUES (1, 2, 0, 0, CURRENT_TIMESTAMP);
INSERT INTO users (id, status, used_traffic, data_limit, admin_id, service_id) VALUES (10, 'active', 0, 100, 1, 2);
INSERT INTO nodes (id, status, uplink, downlink, data_limit, usage_coefficient) VALUES (7, 'connected', 0, 0, NULL, 1.5);
INSERT INTO master_usage (id, uplink, downlink) VALUES (1, 0, 0);`)
	if err != nil {
		t.Fatal(err)
	}

	repo := NewRepository(db, "sqlite")
	err = repo.PersistCollectedUsage(
		ctx,
		NodeRow{ID: 7, UsageCoefficient: 1.5},
		[]UserUsageDelta{{UserID: 10, Value: 100, InboundCoefficient: 2}},
		[]OutboundUsageDelta{{Tag: "direct", Up: 11, Down: 22}},
	)
	if err != nil {
		t.Fatal(err)
	}

	assertInt64(t, db, `SELECT used_traffic FROM users WHERE id = 10`, 300)
	assertString(t, db, `SELECT status FROM users WHERE id = 10`, "limited")
	assertInt64(t, db, `SELECT users_usage FROM admins WHERE id = 1`, 300)
	assertInt64(t, db, `SELECT lifetime_usage FROM admins WHERE id = 1`, 300)
	assertInt64(t, db, `SELECT used_traffic FROM services WHERE id = 2`, 300)
	assertInt64(t, db, `SELECT lifetime_used_traffic FROM services WHERE id = 2`, 300)
	assertInt64(t, db, `SELECT users_usage FROM services WHERE id = 2`, 300)
	assertInt64(t, db, `SELECT used_traffic FROM service_admins WHERE admin_id = 1 AND service_id = 2`, 300)
	assertInt64(t, db, `SELECT lifetime_used_traffic FROM service_admins WHERE admin_id = 1 AND service_id = 2`, 300)
	assertInt64(t, db, `SELECT used_traffic FROM node_user_usages WHERE user_id = 10 AND node_id = 7`, 300)
	assertInt64(t, db, `SELECT uplink FROM node_usages WHERE node_id = 7`, 11)
	assertInt64(t, db, `SELECT downlink FROM node_usages WHERE node_id = 7`, 22)
	assertInt64(t, db, `SELECT uplink FROM master_usage WHERE id = 1`, 11)
	assertInt64(t, db, `SELECT downlink FROM master_usage WHERE id = 1`, 22)
	assertInt64(t, db, `SELECT uplink FROM outbound_traffic WHERE target_id = 'node:7' AND outbound_id = 'tag_direct'`, 11)
	assertInt64(t, db, `SELECT downlink FROM outbound_traffic WHERE target_id = 'node:7' AND outbound_id = 'tag_direct'`, 22)
	assertInt64(t, db, `SELECT COUNT(*) FROM node_operations WHERE operation_type = 'disable_user' AND user_id = 10`, 1)
}

func TestRepositoryUsageLifecycleBatchQueuesUserDeltas(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", "file:"+filepath.Join(t.TempDir(), "usage-batch-sync.db")+"?_pragma=busy_timeout(30000)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	createUsageTables(t, ctx, db)

	if _, err := db.ExecContext(ctx, `
INSERT INTO admins (id, users_usage, lifetime_usage) VALUES (1, 0, 0);
INSERT INTO services (id, used_traffic, lifetime_used_traffic, users_usage, updated_at) VALUES (2, 0, 0, 0, CURRENT_TIMESTAMP);
INSERT INTO service_admins (admin_id, service_id, used_traffic, lifetime_used_traffic, updated_at) VALUES (1, 2, 0, 0, CURRENT_TIMESTAMP);
INSERT INTO nodes (id, status, uplink, downlink, data_limit, usage_coefficient) VALUES (7, 'connected', 0, 0, NULL, 1);
INSERT INTO master_usage (id, uplink, downlink) VALUES (1, 0, 0);`); err != nil {
		t.Fatal(err)
	}
	const users = 25
	for i := int64(1); i <= users; i++ {
		if _, err := db.ExecContext(ctx, `INSERT INTO users (id, status, used_traffic, data_limit, admin_id, service_id) VALUES (?, 'active', 0, 1, 1, 2)`, i); err != nil {
			t.Fatal(err)
		}
	}

	deltas := make([]UserUsageDelta, 0, users)
	for i := int64(1); i <= users; i++ {
		deltas = append(deltas, UserUsageDelta{UserID: i, Value: 1})
	}
	repo := NewRepository(db, "sqlite")
	if err := repo.PersistCollectedUsage(ctx, NodeRow{ID: 7, UsageCoefficient: 1}, deltas, nil); err != nil {
		t.Fatal(err)
	}

	assertInt64(t, db, `SELECT COUNT(*) FROM node_operations WHERE operation_type = 'disable_user' AND node_id = 7 AND status = 'pending'`, users)
	assertInt64(t, db, `SELECT COUNT(*) FROM node_operations WHERE operation_type = 'sync_config' AND node_id = 7`, 0)
}

func TestRepositoryUsageNodesOnlyReturnsConnectedNodes(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", "file:"+filepath.Join(t.TempDir(), "usage-nodes.db")+"?_pragma=busy_timeout(30000)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	_, err = db.ExecContext(ctx, `
CREATE TABLE nodes (
	id INTEGER PRIMARY KEY,
	name TEXT,
	address TEXT,
	port INTEGER,
	api_port INTEGER,
	status TEXT,
	xray_version TEXT,
	message TEXT,
	certificate TEXT,
	certificate_key TEXT,
	xray_config_mode TEXT,
	xray_config TEXT,
	usage_coefficient REAL DEFAULT 1,
	proxy_enabled INTEGER DEFAULT 0,
	proxy_type TEXT,
	proxy_host TEXT,
	proxy_port INTEGER,
	proxy_username TEXT,
	proxy_password TEXT
);
INSERT INTO nodes (id, name, address, port, api_port, status, usage_coefficient)
VALUES
	(1, 'connected-node', '127.0.0.1', 62051, 62052, 'connected', 1),
	(2, 'error-node', '127.0.0.1', 62053, 62054, 'error', 1),
	(3, 'connecting-node', '127.0.0.1', 62055, 62056, 'connecting', 1),
	(4, 'disabled-node', '127.0.0.1', 62057, 62058, 'disabled', 1);
`)
	if err != nil {
		t.Fatal(err)
	}

	repo := NewRepository(db, "sqlite")
	nodes, err := repo.UsageNodes(ctx, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(nodes) != 1 || nodes[0].ID != 1 {
		t.Fatalf("expected only connected node, got %#v", nodes)
	}
	nodes, err = repo.UsageNodes(ctx, 2, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(nodes) != 0 {
		t.Fatalf("expected explicit error node to be skipped for usage collection, got %#v", nodes)
	}
}

func TestRepositoryPersistsOnlineOnlyUserUsage(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", "file:"+filepath.Join(t.TempDir(), "usage-online.db")+"?_pragma=busy_timeout(30000)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	createUsageTables(t, ctx, db)

	_, err = db.ExecContext(ctx, `
INSERT INTO admins (id, users_usage, lifetime_usage) VALUES (1, 0, 0);
INSERT INTO services (id, used_traffic, lifetime_used_traffic, users_usage, updated_at) VALUES (2, 0, 0, 0, CURRENT_TIMESTAMP);
INSERT INTO service_admins (admin_id, service_id, used_traffic, lifetime_used_traffic, updated_at) VALUES (1, 2, 0, 0, CURRENT_TIMESTAMP);
INSERT INTO users (id, status, used_traffic, data_limit, admin_id, service_id) VALUES (10, 'active', 0, 100000, 1, 2);
INSERT INTO nodes (id, status, uplink, downlink, data_limit, usage_coefficient) VALUES (7, 'connected', 0, 0, NULL, 1);
INSERT INTO master_usage (id, uplink, downlink) VALUES (1, 0, 0);`)
	if err != nil {
		t.Fatal(err)
	}

	repo := NewRepository(db, "sqlite")
	err = repo.PersistCollectedUsage(
		ctx,
		NodeRow{ID: 7, UsageCoefficient: 1},
		[]UserUsageDelta{{UserID: 10, Online: true}},
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}

	assertInt64(t, db, `SELECT used_traffic FROM users WHERE id = 10`, 0)
	assertInt64(t, db, `SELECT users_usage FROM admins WHERE id = 1`, 0)
	assertInt64(t, db, `SELECT used_traffic FROM services WHERE id = 2`, 0)
	assertInt64(t, db, `SELECT COUNT(*) FROM node_user_usages WHERE user_id = 10 AND node_id = 7`, 0)
	assertInt64(t, db, `SELECT COUNT(*) FROM user_presence WHERE user_id = 10 AND online_at IS NOT NULL`, 1)
}

func TestRepositoryTouchesOnlyEligibleOnlineUsers(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", "file:"+filepath.Join(t.TempDir(), "online-users.db")+"?_pragma=busy_timeout(30000)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	createUsageTables(t, ctx, db)

	if _, err := db.ExecContext(ctx, `
INSERT INTO users (id, status) VALUES
	(1, 'active'),
	(2, 'on_hold'),
	(3, 'disabled');`); err != nil {
		t.Fatal(err)
	}

	if err := NewRepository(db, "sqlite").TouchUsersOnline(ctx, []int64{1, 2, 3}); err != nil {
		t.Fatal(err)
	}
	assertInt64(t, db, `SELECT COUNT(*) FROM user_presence WHERE user_id IN (1, 2) AND online_at IS NOT NULL`, 2)
	assertInt64(t, db, `SELECT COUNT(*) FROM user_presence WHERE user_id = 3`, 0)
	assertInt64(t, db, `SELECT COUNT(*) FROM users WHERE online_at IS NOT NULL`, 0)
}

func TestRepositoryDoesNotFullSyncWhenNodeReportsDeletedRuntimeUser(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", "file:"+filepath.Join(t.TempDir(), "usage-stale-user.db")+"?_pragma=busy_timeout(30000)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	createUsageTables(t, ctx, db)

	_, err = db.ExecContext(ctx, `
INSERT INTO admins (id, users_usage, lifetime_usage) VALUES (1, 0, 0);
INSERT INTO services (id, used_traffic, lifetime_used_traffic, users_usage, updated_at) VALUES (2, 0, 0, 0, CURRENT_TIMESTAMP);
INSERT INTO service_admins (admin_id, service_id, used_traffic, lifetime_used_traffic, updated_at) VALUES (1, 2, 0, 0, CURRENT_TIMESTAMP);
INSERT INTO users (id, status, used_traffic, data_limit, admin_id, service_id) VALUES (10, 'deleted', 0, 100000, 1, 2);
INSERT INTO nodes (id, status, uplink, downlink, data_limit, usage_coefficient) VALUES (7, 'connected', 0, 0, NULL, 1);
INSERT INTO master_usage (id, uplink, downlink) VALUES (1, 0, 0);`)
	if err != nil {
		t.Fatal(err)
	}

	repo := NewRepository(db, "sqlite")
	if err := repo.PersistCollectedUsage(ctx, NodeRow{ID: 7, UsageCoefficient: 1}, []UserUsageDelta{{UserID: 10, Value: 128, Online: true}}, nil); err != nil {
		t.Fatal(err)
	}

	assertInt64(t, db, `SELECT used_traffic FROM users WHERE id = 10`, 0)
	assertInt64(t, db, `SELECT COUNT(*) FROM node_user_usages WHERE user_id = 10`, 0)
	assertInt64(t, db, `SELECT COUNT(*) FROM node_operations WHERE node_id = 7`, 0)

	if err := repo.PersistCollectedUsage(ctx, NodeRow{ID: 7, UsageCoefficient: 1}, []UserUsageDelta{{UserID: 999, Online: true}}, nil); err != nil {
		t.Fatal(err)
	}
	assertInt64(t, db, `SELECT COUNT(*) FROM node_operations WHERE node_id = 7`, 0)
}

func TestRepositoryDoesNotStageFullSyncWhenNodeReportsHardDeletedRuntimeUser(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", "file:"+filepath.Join(t.TempDir(), "usage-stale-stage.db")+"?_pragma=busy_timeout(30000)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	createUsageTables(t, ctx, db)

	_, err = db.ExecContext(ctx, `
INSERT INTO nodes (id, status, uplink, downlink, data_limit, usage_coefficient) VALUES (7, 'connected', 0, 0, NULL, 1);
INSERT INTO master_usage (id, uplink, downlink) VALUES (1, 0, 0);`)
	if err != nil {
		t.Fatal(err)
	}

	repo := NewRepository(db, "sqlite")
	if err := repo.StoreCollectedUsage(ctx, NodeRow{ID: 7, UsageCoefficient: 1}, "users-batch-stale", []UserUsageDelta{{UserID: 404, Online: true}}, "", nil); err != nil {
		t.Fatal(err)
	}

	assertInt64(t, db, `SELECT COUNT(*) FROM node_usage_user_queue`, 0)
	assertInt64(t, db, `SELECT COUNT(*) FROM node_operations WHERE node_id = 7`, 0)
}

func TestRepositorySkipsUsageHistoryTables(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", "file:"+filepath.Join(t.TempDir(), "usage-skip-history.db")+"?_pragma=busy_timeout(30000)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	createUsageTables(t, ctx, db)

	_, err = db.ExecContext(ctx, `
INSERT INTO admins (id, users_usage, lifetime_usage) VALUES (1, 0, 0);
INSERT INTO services (id, used_traffic, lifetime_used_traffic, users_usage, updated_at) VALUES (2, 0, 0, 0, CURRENT_TIMESTAMP);
INSERT INTO service_admins (admin_id, service_id, used_traffic, lifetime_used_traffic, updated_at) VALUES (1, 2, 0, 0, CURRENT_TIMESTAMP);
INSERT INTO users (id, status, used_traffic, data_limit, admin_id, service_id) VALUES (10, 'active', 0, 100000, 1, 2);
INSERT INTO nodes (id, status, uplink, downlink, data_limit, usage_coefficient) VALUES (7, 'connected', 0, 0, NULL, 2);
INSERT INTO inbounds (tag) VALUES ('direct');
INSERT INTO master_usage (id, uplink, downlink) VALUES (1, 0, 0);`)
	if err != nil {
		t.Fatal(err)
	}

	repo := NewRepository(db, "sqlite")
	err = repo.PersistCollectedUsage(
		ctx,
		NodeRow{ID: 7, UsageCoefficient: 2},
		[]UserUsageDelta{{UserID: 10, Value: 100, Online: true}},
		[]OutboundUsageDelta{{Tag: "direct", Up: 11, Down: 22}},
		UsagePersistOptions{
			SkipNodeUsageHistory:     true,
			SkipNodeUserUsageHistory: true,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	assertInt64(t, db, `SELECT used_traffic FROM users WHERE id = 10`, 200)
	assertInt64(t, db, `SELECT users_usage FROM admins WHERE id = 1`, 200)
	assertInt64(t, db, `SELECT COUNT(*) FROM user_presence WHERE user_id = 10 AND online_at IS NOT NULL`, 1)
	assertInt64(t, db, `SELECT COUNT(*) FROM node_user_usages WHERE node_id = 7`, 0)
	assertInt64(t, db, `SELECT COUNT(*) FROM node_usages WHERE node_id = 7`, 0)
	assertInt64(t, db, `SELECT uplink FROM nodes WHERE id = 7`, 11)
	assertInt64(t, db, `SELECT downlink FROM nodes WHERE id = 7`, 22)
	assertInt64(t, db, `SELECT uplink FROM master_usage WHERE id = 1`, 11)
	assertInt64(t, db, `SELECT downlink FROM master_usage WHERE id = 1`, 22)
	assertInt64(t, db, `SELECT uplink FROM outbound_traffic WHERE target_id = 'node:7' AND outbound_id = 'tag_direct'`, 11)
	assertInt64(t, db, `SELECT downlink FROM outbound_traffic WHERE target_id = 'node:7' AND outbound_id = 'tag_direct'`, 22)
}

func TestRepositoryPersistsCollectedUsageInChunks(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", "file:"+filepath.Join(t.TempDir(), "usage-chunks.db")+"?_pragma=busy_timeout(30000)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	createUsageTables(t, ctx, db)

	_, err = db.ExecContext(ctx, `
INSERT INTO admins (id, users_usage, lifetime_usage) VALUES (1, 0, 0);
INSERT INTO services (id, used_traffic, lifetime_used_traffic, users_usage, updated_at) VALUES (2, 0, 0, 0, CURRENT_TIMESTAMP);
INSERT INTO service_admins (admin_id, service_id, used_traffic, lifetime_used_traffic, updated_at) VALUES (1, 2, 0, 0, CURRENT_TIMESTAMP);
INSERT INTO nodes (id, status, uplink, downlink, data_limit, usage_coefficient) VALUES (7, 'connected', 0, 0, NULL, 1);
INSERT INTO master_usage (id, uplink, downlink) VALUES (1, 0, 0);`)
	if err != nil {
		t.Fatal(err)
	}

	count := usagePersistBatchSize + 5
	deltas := make([]UserUsageDelta, 0, count)
	for i := 0; i < count; i++ {
		userID := int64(1000 + i)
		if _, err := db.ExecContext(ctx, `INSERT INTO users (id, status, used_traffic, data_limit, admin_id, service_id) VALUES (?, 'active', 0, 100000, 1, 2)`, userID); err != nil {
			t.Fatal(err)
		}
		deltas = append(deltas, UserUsageDelta{UserID: userID, Value: 10, Online: true})
	}

	repo := NewRepository(db, "sqlite")
	if err := repo.PersistCollectedUsage(ctx, NodeRow{ID: 7, UsageCoefficient: 1}, deltas, nil); err != nil {
		t.Fatal(err)
	}

	expected := int64(count * 10)
	assertInt64(t, db, `SELECT COALESCE(SUM(used_traffic), 0) FROM users`, expected)
	assertInt64(t, db, `SELECT COUNT(*) FROM user_presence WHERE online_at IS NOT NULL`, int64(count))
	assertInt64(t, db, `SELECT users_usage FROM admins WHERE id = 1`, expected)
	assertInt64(t, db, `SELECT lifetime_usage FROM admins WHERE id = 1`, expected)
	assertInt64(t, db, `SELECT used_traffic FROM services WHERE id = 2`, expected)
	assertInt64(t, db, `SELECT lifetime_used_traffic FROM services WHERE id = 2`, expected)
	assertInt64(t, db, `SELECT users_usage FROM services WHERE id = 2`, expected)
	assertInt64(t, db, `SELECT used_traffic FROM service_admins WHERE admin_id = 1 AND service_id = 2`, expected)
	assertInt64(t, db, `SELECT COUNT(*) FROM node_user_usages WHERE node_id = 7`, int64(count))
	assertInt64(t, db, `SELECT COALESCE(SUM(used_traffic), 0) FROM node_user_usages WHERE node_id = 7`, expected)
}

func TestRepositoryStagesAndFlushesCollectedUsageIdempotently(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", "file:"+filepath.Join(t.TempDir(), "usage-stage.db")+"?_pragma=busy_timeout(30000)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	createUsageTables(t, ctx, db)

	_, err = db.ExecContext(ctx, `
INSERT INTO admins (id, users_usage, lifetime_usage) VALUES (1, 0, 0);
INSERT INTO services (id, used_traffic, lifetime_used_traffic, users_usage, updated_at) VALUES (2, 0, 0, 0, CURRENT_TIMESTAMP);
INSERT INTO service_admins (admin_id, service_id, used_traffic, lifetime_used_traffic, updated_at) VALUES (1, 2, 0, 0, CURRENT_TIMESTAMP);
INSERT INTO users (id, status, used_traffic, data_limit, admin_id, service_id) VALUES (10, 'active', 0, 100000, 1, 2);
INSERT INTO nodes (id, status, uplink, downlink, data_limit, usage_coefficient) VALUES (7, 'connected', 0, 0, NULL, 2);
INSERT INTO inbounds (tag) VALUES ('direct');
INSERT INTO master_usage (id, uplink, downlink) VALUES (1, 0, 0);`)
	if err != nil {
		t.Fatal(err)
	}

	repo := NewRepository(db, "sqlite")
	for i := 0; i < 2; i++ {
		if err := repo.StoreCollectedUsageWithInbounds(
			ctx,
			NodeRow{ID: 7, UsageCoefficient: 2},
			"users-batch-1",
			[]UserUsageDelta{{UserID: 10, Value: 100, Online: true}},
			"out-batch-1",
			[]OutboundUsageDelta{{Tag: "direct", Up: 11, Down: 22}},
			[]InboundUsageDelta{{Tag: "direct", Up: 5, Down: 6}},
		); err != nil {
			t.Fatal(err)
		}
	}

	assertInt64(t, db, `SELECT used_traffic FROM users WHERE id = 10`, 0)
	assertInt64(t, db, `SELECT COUNT(*) FROM node_usage_user_queue WHERE processed_at IS NULL`, 1)
	assertInt64(t, db, `SELECT COUNT(*) FROM node_usage_outbound_queue WHERE processed_at IS NULL`, 1)

	result, err := repo.FlushStagedUsage(ctx, 100)
	if err != nil {
		t.Fatal(err)
	}
	if result.UserRows != 1 || result.OutboundRows != 1 {
		t.Fatalf("unexpected flush result: %#v", result)
	}
	assertInt64(t, db, `SELECT used_traffic FROM users WHERE id = 10`, 200)
	assertInt64(t, db, `SELECT users_usage FROM admins WHERE id = 1`, 200)
	assertInt64(t, db, `SELECT COUNT(*) FROM node_user_usages WHERE user_id = 10 AND node_id = 7`, 0)
	historyResult, err := repo.FlushStagedUsageHistory(ctx, 100, UsagePersistOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if historyResult.UserRows != 1 || historyResult.OutboundRows != 1 {
		t.Fatalf("unexpected history flush result: %#v", historyResult)
	}
	assertInt64(t, db, `SELECT used_traffic FROM node_user_usages WHERE user_id = 10 AND node_id = 7`, 200)
	assertInt64(t, db, `SELECT COUNT(*) FROM node_usage_user_queue WHERE history_processed_at IS NULL`, 0)
	assertInt64(t, db, `SELECT COUNT(*) FROM node_usage_outbound_queue WHERE history_processed_at IS NULL`, 0)
	assertInt64(t, db, `SELECT uplink FROM nodes WHERE id = 7`, 11)
	assertInt64(t, db, `SELECT downlink FROM nodes WHERE id = 7`, 22)
	assertInt64(t, db, `SELECT uplink FROM inbounds WHERE tag = 'direct'`, 5)
	assertInt64(t, db, `SELECT downlink FROM inbounds WHERE tag = 'direct'`, 6)
	assertInt64(t, db, `SELECT COUNT(*) FROM node_usage_user_queue WHERE processed_at IS NULL`, 0)
	assertInt64(t, db, `SELECT COUNT(*) FROM node_usage_outbound_queue WHERE processed_at IS NULL`, 0)

	if err := repo.StoreCollectedUsageWithInbounds(
		ctx,
		NodeRow{ID: 7, UsageCoefficient: 2},
		"users-batch-1",
		[]UserUsageDelta{{UserID: 10, Value: 100, Online: true}},
		"out-batch-1",
		[]OutboundUsageDelta{{Tag: "direct", Up: 111, Down: 222}},
		[]InboundUsageDelta{{Tag: "direct", Up: 50, Down: 60}},
	); err != nil {
		t.Fatal(err)
	}
	assertInt64(t, db, `SELECT inbound_uplink FROM node_usage_outbound_queue WHERE node_id = 7 AND batch_id = 'out-batch-1' AND tag = 'direct'`, 5)
	assertInt64(t, db, `SELECT inbound_downlink FROM node_usage_outbound_queue WHERE node_id = 7 AND batch_id = 'out-batch-1' AND tag = 'direct'`, 6)

	result, err = repo.FlushStagedUsage(ctx, 100)
	if err != nil {
		t.Fatal(err)
	}
	if result.UserRows != 0 || result.OutboundRows != 0 {
		t.Fatalf("second flush should be empty: %#v", result)
	}
	assertInt64(t, db, `SELECT used_traffic FROM users WHERE id = 10`, 200)
	assertInt64(t, db, `SELECT uplink FROM inbounds WHERE tag = 'direct'`, 5)
	assertInt64(t, db, `SELECT downlink FROM inbounds WHERE tag = 'direct'`, 6)
}

func TestRepositoryDropsOrphanedUsageHistoryRows(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", "file:"+filepath.Join(t.TempDir(), "usage-orphan.db")+"?_pragma=busy_timeout(30000)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	createUsageTables(t, ctx, db)

	if _, err := db.ExecContext(ctx, `
INSERT INTO nodes (id, status, uplink, downlink, data_limit, usage_coefficient) VALUES (7, 'connected', 0, 0, NULL, 1);
INSERT INTO node_usage_user_queue (node_id, batch_id, user_id, used_traffic, online, created_at, processed_at)
VALUES (7, 'orphan-batch', 404, 123, 0, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);`); err != nil {
		t.Fatal(err)
	}

	result, err := NewRepository(db, "sqlite").FlushStagedUsageHistory(ctx, 100, UsagePersistOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if result.OrphanUserRows != 1 {
		t.Fatalf("expected one orphan row to be discarded, got %#v", result)
	}
	assertInt64(t, db, `SELECT COUNT(*) FROM node_usage_user_queue`, 0)
}

func TestRepositoryAggregatesInboundUsageAcrossNodesAndBatches(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", "file:"+filepath.Join(t.TempDir(), "inbound-usage.db")+"?_pragma=busy_timeout(30000)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	createUsageTables(t, ctx, db)
	if _, err := db.ExecContext(ctx, `
INSERT INTO nodes (id, status, usage_coefficient) VALUES (7, 'connected', 1), (8, 'connected', 1);
INSERT INTO inbounds (tag) VALUES ('shared'), ('upload-only'), ('download-only');`); err != nil {
		t.Fatal(err)
	}

	repo := NewRepository(db, "sqlite")
	store := func(nodeID int64, batchID string, deltas []InboundUsageDelta) {
		t.Helper()
		if err := repo.StoreCollectedUsageWithInbounds(ctx, NodeRow{ID: nodeID, UsageCoefficient: 1}, "", nil, batchID, nil, deltas); err != nil {
			t.Fatal(err)
		}
	}
	for range 2 {
		store(7, "batch-1", []InboundUsageDelta{
			{Tag: "shared", Up: 10, Down: 20},
			{Tag: "upload-only", Up: 5},
			{Tag: "download-only", Down: 6},
			{Tag: "unknown", Up: 999, Down: 999},
			{Tag: "shared", Up: -1, Down: -1},
		})
	}
	store(8, "batch-1", []InboundUsageDelta{{Tag: "shared", Up: 3, Down: 4}})

	if result, err := repo.FlushStagedUsage(ctx, 100); err != nil {
		t.Fatal(err)
	} else if result.OutboundRows != 5 {
		t.Fatalf("unexpected staged traffic rows: %#v", result)
	}
	assertInt64(t, db, `SELECT uplink FROM inbounds WHERE tag = 'shared'`, 13)
	assertInt64(t, db, `SELECT downlink FROM inbounds WHERE tag = 'shared'`, 24)
	assertInt64(t, db, `SELECT uplink FROM inbounds WHERE tag = 'upload-only'`, 5)
	assertInt64(t, db, `SELECT downlink FROM inbounds WHERE tag = 'upload-only'`, 0)
	assertInt64(t, db, `SELECT uplink FROM inbounds WHERE tag = 'download-only'`, 0)
	assertInt64(t, db, `SELECT downlink FROM inbounds WHERE tag = 'download-only'`, 6)

	for range 2 {
		store(7, "batch-2", []InboundUsageDelta{{Tag: "shared", Up: 2, Down: 3}})
	}
	if _, err := repo.FlushStagedUsage(ctx, 100); err != nil {
		t.Fatal(err)
	}
	assertInt64(t, db, `SELECT uplink FROM inbounds WHERE tag = 'shared'`, 15)
	assertInt64(t, db, `SELECT downlink FROM inbounds WHERE tag = 'shared'`, 27)

	if err := repo.StoreCollectedUsageWithInbounds(ctx, NodeRow{ID: 7}, "", nil, "", nil, nil); err != nil {
		t.Fatalf("old node payload should be a no-op: %v", err)
	}
}

func TestRepositoryInboundUsageSaturatesWithoutOverflow(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", "file:"+filepath.Join(t.TempDir(), "inbound-overflow.db")+"?_pragma=busy_timeout(30000)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	createUsageTables(t, ctx, db)
	if _, err := db.ExecContext(ctx, `INSERT INTO inbounds (tag, uplink, downlink) VALUES ('near-max', ?, ?), ('negative', -5, -6)`, math.MaxInt64-2, math.MaxInt64-3); err != nil {
		t.Fatal(err)
	}
	repo := NewRepository(db, "sqlite")
	if err := repo.StoreCollectedUsageWithInbounds(ctx, NodeRow{ID: 7}, "", nil, "", nil, []InboundUsageDelta{{Tag: "near-max", Up: 10, Down: 10}, {Tag: "negative", Up: 7, Down: 8}}); err != nil {
		t.Fatal(err)
	}
	assertInt64(t, db, `SELECT uplink FROM inbounds WHERE tag = 'near-max'`, math.MaxInt64)
	assertInt64(t, db, `SELECT downlink FROM inbounds WHERE tag = 'near-max'`, math.MaxInt64)
	assertInt64(t, db, `SELECT uplink FROM inbounds WHERE tag = 'negative'`, 7)
	assertInt64(t, db, `SELECT downlink FROM inbounds WHERE tag = 'negative'`, 8)
}

func TestRepositoryNormalizesVirtualTunnelInboundTags(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", "file:"+filepath.Join(t.TempDir(), "virtual-tunnel-inbound-usage.db")+"?_pragma=busy_timeout(30000)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	createUsageTables(t, ctx, db)
	if _, err := db.ExecContext(ctx, `
INSERT INTO nodes (id, status, usage_coefficient) VALUES (7, 'connected', 1);
INSERT INTO inbounds (tag) VALUES ('AmneziaWG (Nord US T)'), ('wg-main'), ('gre-main'), ('ov-main');`); err != nil {
		t.Fatal(err)
	}

	repo := NewRepository(db, "sqlite")
	if err := repo.StoreCollectedUsageWithInbounds(ctx, NodeRow{ID: 7, UsageCoefficient: 1}, "", nil, "batch-1", nil, []InboundUsageDelta{
		{Tag: "__rebecca_awg_tunnel__AmneziaWG (Nord US T)", Up: 100, Down: 200},
		{Tag: "__rebecca_wg_tunnel__wg-main", Up: 30, Down: 40},
		{Tag: "__rebecca_gre_tunnel__gre-main", Up: 50, Down: 60},
		{Tag: "__rebecca_ov_tunnel__ov-main", Up: 70, Down: 80},
	}); err != nil {
		t.Fatal(err)
	}
	// Staged queue rows must use the canonical inbound tag so ResetInboundUsage matches.
	assertInt64(t, db, `SELECT COUNT(*) FROM node_usage_outbound_queue WHERE tag = 'AmneziaWG (Nord US T)' AND inbound_uplink = 100 AND inbound_downlink = 200`, 1)

	// Simulate an already-staged legacy row written before the panel upgrade.
	if _, err := db.ExecContext(ctx, `
INSERT INTO node_usage_outbound_queue (node_id, batch_id, tag, uplink, downlink, inbound_uplink, inbound_downlink, created_at)
VALUES (7, 'legacy-batch', '__rebecca_awg_tunnel__AmneziaWG (Nord US T)', 0, 0, 15, 25, CURRENT_TIMESTAMP)`); err != nil {
		t.Fatal(err)
	}

	if _, err := repo.FlushStagedUsage(ctx, 100); err != nil {
		t.Fatal(err)
	}
	assertInt64(t, db, `SELECT uplink FROM inbounds WHERE tag = 'AmneziaWG (Nord US T)'`, 115)
	assertInt64(t, db, `SELECT downlink FROM inbounds WHERE tag = 'AmneziaWG (Nord US T)'`, 225)
	assertInt64(t, db, `SELECT uplink FROM inbounds WHERE tag = 'wg-main'`, 30)
	assertInt64(t, db, `SELECT downlink FROM inbounds WHERE tag = 'wg-main'`, 40)
	assertInt64(t, db, `SELECT uplink FROM inbounds WHERE tag = 'gre-main'`, 50)
	assertInt64(t, db, `SELECT downlink FROM inbounds WHERE tag = 'gre-main'`, 60)
	assertInt64(t, db, `SELECT uplink FROM inbounds WHERE tag = 'ov-main'`, 70)
	assertInt64(t, db, `SELECT downlink FROM inbounds WHERE tag = 'ov-main'`, 80)
}

func TestRepositoryFlushesOnHoldUsageWithLongExpireDuration(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", "file:"+filepath.Join(t.TempDir(), "usage-on-hold-long-expire.db")+"?_pragma=busy_timeout(30000)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	createUsageTables(t, ctx, db)

	_, err = db.ExecContext(ctx, `
INSERT INTO admins (id, users_usage, lifetime_usage) VALUES (1, 0, 0);
INSERT INTO services (id, used_traffic, lifetime_used_traffic, users_usage, updated_at) VALUES (2, 0, 0, 0, CURRENT_TIMESTAMP);
INSERT INTO service_admins (admin_id, service_id, used_traffic, lifetime_used_traffic, updated_at) VALUES (1, 2, 0, 0, CURRENT_TIMESTAMP);
INSERT INTO users (id, status, used_traffic, data_limit, expire, on_hold_expire_duration, admin_id, service_id)
VALUES (10, 'on_hold', 0, 100000, NULL, 864000000, 1, 2);
INSERT INTO user_presence (user_id, online_at) VALUES (10, CURRENT_TIMESTAMP);
INSERT INTO nodes (id, status, uplink, downlink, data_limit, usage_coefficient) VALUES (7, 'connected', 0, 0, NULL, 1);
INSERT INTO master_usage (id, uplink, downlink) VALUES (1, 0, 0);`)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := db.ExecContext(ctx, `INSERT INTO node_usage_user_queue (node_id, batch_id, user_id, used_traffic, online, created_at) VALUES (7, 'users-batch-long-hold', 10, 1, 1, CURRENT_TIMESTAMP)`); err != nil {
		t.Fatal(err)
	}
	repo := NewRepository(db, "sqlite")
	result, err := repo.FlushStagedUsage(ctx, 100)
	if err != nil {
		t.Fatal(err)
	}
	if result.UserRows != 1 {
		t.Fatalf("unexpected flush result: %#v", result)
	}
	assertString(t, db, `SELECT status FROM users WHERE id = 10`, "active")
	assertInt64(t, db, `SELECT COUNT(*) FROM node_usage_user_queue WHERE processed_at IS NULL`, 0)
	var expire int64
	if err := db.QueryRowContext(ctx, `SELECT expire FROM users WHERE id = 10`).Scan(&expire); err != nil {
		t.Fatal(err)
	}
	if expire <= 2147483647 {
		t.Fatalf("expected long expire to survive as bigint-range timestamp, got %d", expire)
	}
}

func TestParseUserUsageSampleUID(t *testing.T) {
	userID, onlineOnly, ok := parseUserUsageSampleUID("online:42")
	if !ok || userID != 42 || !onlineOnly {
		t.Fatalf("unexpected online marker parse: id=%d onlineOnly=%v ok=%v", userID, onlineOnly, ok)
	}

	userID, onlineOnly, ok = parseUserUsageSampleUID("42")
	if !ok || userID != 42 || onlineOnly {
		t.Fatalf("unexpected traffic marker parse: id=%d onlineOnly=%v ok=%v", userID, onlineOnly, ok)
	}

	if _, _, ok := parseUserUsageSampleUID("online:"); ok {
		t.Fatal("empty online marker should be ignored")
	}

	userID, onlineOnly, ok = parseUserUsageSampleUID("42.alice")
	if !ok || userID != 42 || onlineOnly {
		t.Fatalf("unexpected email-style marker parse: id=%d onlineOnly=%v ok=%v", userID, onlineOnly, ok)
	}

	userID, onlineOnly, ok = parseUserUsageSampleUID("online:42.alice")
	if !ok || userID != 42 || !onlineOnly {
		t.Fatalf("unexpected online email-style marker parse: id=%d onlineOnly=%v ok=%v", userID, onlineOnly, ok)
	}

	userID, onlineOnly, ok = parseUserUsageSampleUID("user>>>42.alice>>>traffic>>>downlink")
	if !ok || userID != 42 || onlineOnly {
		t.Fatalf("unexpected xray stat marker parse: id=%d onlineOnly=%v ok=%v", userID, onlineOnly, ok)
	}

	userID, onlineOnly, ok = parseUserUsageSampleUID("openvpn:42")
	if !ok || userID != 42 || onlineOnly {
		t.Fatalf("unexpected OV marker parse: id=%d onlineOnly=%v ok=%v", userID, onlineOnly, ok)
	}

	userID, onlineOnly, ok = parseUserUsageSampleUID("online:openvpn:42")
	if !ok || userID != 42 || !onlineOnly {
		t.Fatalf("unexpected online OV marker parse: id=%d onlineOnly=%v ok=%v", userID, onlineOnly, ok)
	}
}

func TestUsageUint64ToInt64RejectsOverflow(t *testing.T) {
	if value, ok := usageUint64ToInt64(uint64(math.MaxInt64)); !ok || value != math.MaxInt64 {
		t.Fatalf("max int64 should be accepted: value=%d ok=%v", value, ok)
	}
	if value, ok := usageUint64ToInt64(uint64(math.MaxInt64) + 1); ok || value != 0 {
		t.Fatalf("overflowing delta should be rejected: value=%d ok=%v", value, ok)
	}
}

func TestScaleUserUsageCombinesFactorsAndSaturates(t *testing.T) {
	if got := scaleUserUsage(100, 1.5, 2); got != 300 {
		t.Fatalf("combined usage=%d want=300", got)
	}
	if got := scaleUserUsage(math.MaxInt64, 100, 100); got != math.MaxInt64 {
		t.Fatalf("overflow wrapped: %d", got)
	}
	if got := scaleUserUsage(100, 0, 2); got != 200 {
		t.Fatalf("invalid factor should fall back to one: %d", got)
	}
}

func TestCompactOldNodeUserUsageDayPreservesTraffic(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", "file:"+filepath.Join(t.TempDir(), "usage-compaction.db")+"?_pragma=busy_timeout(30000)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	createUsageTables(t, ctx, db)

	repo := NewRepository(db, "sqlite")
	oldDay := time.Date(2026, time.January, 2, 0, 0, 0, 0, time.UTC)
	recent := time.Date(2026, time.January, 12, 4, 0, 0, 0, time.UTC)
	rows := []struct {
		created time.Time
		userID  int64
		nodeID  int64
		traffic int64
	}{
		{oldDay, 10, 7, 5},
		{oldDay.Add(time.Hour), 10, 7, 7},
		{oldDay.Add(23 * time.Hour), 10, 7, 8},
		{oldDay.Add(2 * time.Hour), 11, 7, 11},
		{oldDay.Add(3 * time.Hour), 10, 8, 13},
		{recent, 10, 7, 17},
	}
	for _, row := range rows {
		if _, err := db.ExecContext(ctx, `INSERT INTO node_user_usages (created_at, user_id, node_id, used_traffic) VALUES (?, ?, ?, ?)`, repo.timeArg(row.created), row.userID, row.nodeID, row.traffic); err != nil {
			t.Fatal(err)
		}
	}

	compacted, err := repo.CompactOldNodeUserUsageDay(ctx, time.Date(2026, time.January, 10, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if compacted != 5 {
		t.Fatalf("compacted source rows=%d want=5", compacted)
	}
	assertInt64(t, db, `SELECT COUNT(*) FROM node_user_usages`, 4)
	assertInt64(t, db, `SELECT COALESCE(SUM(used_traffic), 0) FROM node_user_usages`, 61)
	assertInt64(t, db, `SELECT used_traffic FROM node_user_usages WHERE created_at = '2026-01-02 00:00:00.000000' AND user_id = 10 AND node_id = 7`, 20)
	assertInt64(t, db, `SELECT used_traffic FROM node_user_usages WHERE created_at = '2026-01-02 00:00:00.000000' AND user_id = 11 AND node_id = 7`, 11)
	assertInt64(t, db, `SELECT used_traffic FROM node_user_usages WHERE created_at = '2026-01-02 00:00:00.000000' AND user_id = 10 AND node_id = 8`, 13)
	assertInt64(t, db, `SELECT used_traffic FROM node_user_usages WHERE created_at = '2026-01-12 04:00:00.000000'`, 17)

	compacted, err = repo.CompactOldNodeUserUsageDay(ctx, time.Date(2026, time.January, 10, 0, 0, 0, 0, time.UTC))
	if err != nil || compacted != 0 {
		t.Fatalf("second compaction rows=%d error=%v", compacted, err)
	}
}

func TestRepositoryChargesAdminUsageWithServiceCoefficient(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", "file:"+filepath.Join(t.TempDir(), "usage-admin-coefficient.db")+"?_pragma=busy_timeout(30000)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	createUsageTables(t, ctx, db)

	_, err = db.ExecContext(ctx, `
INSERT INTO admins (id, users_usage, lifetime_usage) VALUES (1, 0, 0), (2, 0, 0);
INSERT INTO services (id, used_traffic, lifetime_used_traffic, users_usage, usage_coefficient, updated_at) VALUES (5, 0, 0, 0, 2, CURRENT_TIMESTAMP);
INSERT INTO service_admins (admin_id, service_id, used_traffic, lifetime_used_traffic, usage_coefficient, updated_at) VALUES (1, 5, 0, 0, NULL, CURRENT_TIMESTAMP), (2, 5, 0, 0, 3, CURRENT_TIMESTAMP);
INSERT INTO users (id, status, used_traffic, data_limit, admin_id, service_id) VALUES (10, 'active', 0, NULL, 1, 5), (11, 'active', 0, NULL, 2, 5);
INSERT INTO nodes (id, status, uplink, downlink, data_limit, usage_coefficient) VALUES (7, 'connected', 0, 0, NULL, 1);
INSERT INTO master_usage (id, uplink, downlink) VALUES (1, 0, 0);`)
	if err != nil {
		t.Fatal(err)
	}

	repo := NewRepository(db, "sqlite")
	err = repo.PersistCollectedUsage(
		ctx,
		NodeRow{ID: 7, UsageCoefficient: 1},
		[]UserUsageDelta{{UserID: 10, Value: 1000}, {UserID: 11, Value: 1000}},
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}

	assertInt64(t, db, `SELECT used_traffic FROM users WHERE id = 10`, 1000)
	assertInt64(t, db, `SELECT used_traffic FROM users WHERE id = 11`, 1000)
	assertInt64(t, db, `SELECT used_traffic FROM services WHERE id = 5`, 2000)
	assertInt64(t, db, `SELECT used_traffic FROM service_admins WHERE admin_id = 1 AND service_id = 5`, 2000)
	assertInt64(t, db, `SELECT used_traffic FROM service_admins WHERE admin_id = 2 AND service_id = 5`, 3000)
	assertInt64(t, db, `SELECT users_usage FROM admins WHERE id = 1`, 2000)
	assertInt64(t, db, `SELECT users_usage FROM admins WHERE id = 2`, 3000)
}

func createUsageTables(t *testing.T, ctx context.Context, db *sql.DB) {
	t.Helper()
	statements := []string{
		`CREATE TABLE node_usage_receipts (node_id INTEGER NOT NULL, kind TEXT NOT NULL, batch_key TEXT NOT NULL, sequence INTEGER NOT NULL, PRIMARY KEY (node_id, kind, batch_key))`,
		`CREATE TABLE admins (id INTEGER PRIMARY KEY, users_usage INTEGER NOT NULL DEFAULT 0, lifetime_usage INTEGER NOT NULL DEFAULT 0)`,
		`CREATE TABLE services (id INTEGER PRIMARY KEY, used_traffic INTEGER NOT NULL DEFAULT 0, lifetime_used_traffic INTEGER NOT NULL DEFAULT 0, users_usage INTEGER NOT NULL DEFAULT 0, usage_coefficient REAL NOT NULL DEFAULT 1, updated_at DATETIME NULL)`,
		`CREATE TABLE service_admins (admin_id INTEGER NOT NULL, service_id INTEGER NOT NULL, used_traffic INTEGER NOT NULL DEFAULT 0, lifetime_used_traffic INTEGER NOT NULL DEFAULT 0, usage_coefficient REAL NULL, updated_at DATETIME NULL, PRIMARY KEY (admin_id, service_id))`,
		`CREATE TABLE users (id INTEGER PRIMARY KEY, status TEXT NOT NULL, used_traffic INTEGER NOT NULL DEFAULT 0, data_limit INTEGER NULL, expire INTEGER NULL, online_at DATETIME NULL, on_hold_expire_duration INTEGER NULL, on_hold_timeout DATETIME NULL, edit_at DATETIME NULL, created_at DATETIME NULL, last_status_change DATETIME NULL, admin_id INTEGER NULL, service_id INTEGER NULL)`,
		`CREATE TABLE user_presence (user_id INTEGER PRIMARY KEY, online_at DATETIME NOT NULL)`,
		`CREATE TABLE nodes (id INTEGER PRIMARY KEY, status TEXT NOT NULL, uplink INTEGER NOT NULL DEFAULT 0, downlink INTEGER NOT NULL DEFAULT 0, data_limit INTEGER NULL, message TEXT NULL, last_status_change DATETIME NULL, usage_coefficient REAL NOT NULL DEFAULT 1)`,
		`CREATE TABLE node_user_usages (id INTEGER PRIMARY KEY AUTOINCREMENT, created_at DATETIME NOT NULL, user_id INTEGER NOT NULL, node_id INTEGER NOT NULL, used_traffic INTEGER NOT NULL DEFAULT 0, UNIQUE(created_at, user_id, node_id))`,
		`CREATE TABLE node_usages (id INTEGER PRIMARY KEY AUTOINCREMENT, created_at DATETIME NOT NULL, node_id INTEGER NOT NULL, uplink INTEGER NOT NULL DEFAULT 0, downlink INTEGER NOT NULL DEFAULT 0, UNIQUE(created_at, node_id))`,
		`CREATE TABLE outbound_traffic (id INTEGER PRIMARY KEY AUTOINCREMENT, target_id TEXT NOT NULL, node_id INTEGER NULL, outbound_id TEXT NOT NULL, tag TEXT NULL, uplink INTEGER NOT NULL DEFAULT 0, downlink INTEGER NOT NULL DEFAULT 0, created_at DATETIME NULL, updated_at DATETIME NULL, UNIQUE(target_id, outbound_id))`,
		`CREATE TABLE inbounds (id INTEGER PRIMARY KEY AUTOINCREMENT, tag TEXT NOT NULL UNIQUE, uplink INTEGER NOT NULL DEFAULT 0, downlink INTEGER NOT NULL DEFAULT 0)`,
		`CREATE TABLE master_usage (id INTEGER PRIMARY KEY, uplink INTEGER NOT NULL DEFAULT 0, downlink INTEGER NOT NULL DEFAULT 0)`,
		`CREATE TABLE node_operations (id INTEGER PRIMARY KEY AUTOINCREMENT, operation_type TEXT NOT NULL, node_id INTEGER NULL, user_id INTEGER NULL, payload TEXT NOT NULL, status TEXT NOT NULL DEFAULT 'pending', attempts INTEGER NOT NULL DEFAULT 0, last_error TEXT NULL, idempotency_key TEXT NOT NULL UNIQUE, created_at DATETIME NOT NULL, updated_at DATETIME NOT NULL)`,
		`CREATE TABLE node_usage_user_queue (id INTEGER PRIMARY KEY AUTOINCREMENT, node_id INTEGER NOT NULL, batch_id TEXT NOT NULL, user_id INTEGER NOT NULL, used_traffic INTEGER NOT NULL DEFAULT 0, online INTEGER NOT NULL DEFAULT 0, created_at DATETIME NOT NULL, processed_at DATETIME NULL, history_processed_at DATETIME NULL, UNIQUE(node_id, batch_id, user_id))`,
		`CREATE TABLE node_usage_outbound_queue (id INTEGER PRIMARY KEY AUTOINCREMENT, node_id INTEGER NOT NULL, batch_id TEXT NOT NULL, tag TEXT NOT NULL, uplink INTEGER NOT NULL DEFAULT 0, downlink INTEGER NOT NULL DEFAULT 0, inbound_uplink INTEGER NOT NULL DEFAULT 0, inbound_downlink INTEGER NOT NULL DEFAULT 0, created_at DATETIME NOT NULL, processed_at DATETIME NULL, history_processed_at DATETIME NULL, UNIQUE(node_id, batch_id, tag))`,
	}
	for _, stmt := range statements {
		if _, err := db.ExecContext(ctx, stmt); err != nil {
			t.Fatal(err)
		}
	}
}

func assertInt64(t *testing.T, db *sql.DB, query string, expected int64) {
	t.Helper()
	var actual int64
	if err := db.QueryRow(query).Scan(&actual); err != nil {
		t.Fatal(err)
	}
	if actual != expected {
		t.Fatalf("%s: expected %d, got %d", query, expected, actual)
	}
}

func assertString(t *testing.T, db *sql.DB, query string, expected string) {
	t.Helper()
	var actual string
	if err := db.QueryRow(query).Scan(&actual); err != nil {
		t.Fatal(err)
	}
	if actual != expected {
		t.Fatalf("%s: expected %q, got %q", query, expected, actual)
	}
}

func TestRepositoryAdminUsageFollowsNodeInboundAndServiceCoefficients(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", "file:"+filepath.Join(t.TempDir(), "usage-admin-chain.db")+"?_pragma=busy_timeout(30000)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	createUsageTables(t, ctx, db)

	_, err = db.ExecContext(ctx, `
INSERT INTO admins (id, users_usage, lifetime_usage) VALUES (1, 0, 0), (2, 0, 0), (3, 0, 0);
INSERT INTO services (id, used_traffic, lifetime_used_traffic, users_usage, usage_coefficient, updated_at) VALUES (5, 0, 0, 0, 5, CURRENT_TIMESTAMP);
INSERT INTO services (id, used_traffic, lifetime_used_traffic, users_usage, updated_at) VALUES (6, 0, 0, 0, CURRENT_TIMESTAMP);
INSERT INTO service_admins (admin_id, service_id, used_traffic, lifetime_used_traffic, usage_coefficient, updated_at) VALUES (1, 5, 0, 0, NULL, CURRENT_TIMESTAMP), (2, 5, 0, 0, 7, CURRENT_TIMESTAMP), (3, 6, 0, 0, NULL, CURRENT_TIMESTAMP);
INSERT INTO users (id, status, used_traffic, data_limit, admin_id, service_id) VALUES (10, 'active', 0, NULL, 1, 5), (11, 'active', 0, NULL, 2, 5), (12, 'active', 0, NULL, 3, 6);
INSERT INTO nodes (id, status, uplink, downlink, data_limit, usage_coefficient) VALUES (7, 'connected', 0, 0, NULL, 2);
INSERT INTO master_usage (id, uplink, downlink) VALUES (1, 0, 0);`)
	if err != nil {
		t.Fatal(err)
	}

	repo := NewRepository(db, "sqlite")
	err = repo.PersistCollectedUsage(
		ctx,
		NodeRow{ID: 7, UsageCoefficient: 2},
		[]UserUsageDelta{
			{UserID: 10, Value: 100, InboundCoefficient: 3},
			{UserID: 11, Value: 100, InboundCoefficient: 3},
			{UserID: 12, Value: 100, InboundCoefficient: 3},
		},
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}

	assertInt64(t, db, `SELECT used_traffic FROM users WHERE id = 10`, 600)
	assertInt64(t, db, `SELECT used_traffic FROM services WHERE id = 5`, 1200)
	assertInt64(t, db, `SELECT used_traffic FROM service_admins WHERE admin_id = 1 AND service_id = 5`, 3000)
	assertInt64(t, db, `SELECT used_traffic FROM service_admins WHERE admin_id = 2 AND service_id = 5`, 4200)
	assertInt64(t, db, `SELECT users_usage FROM admins WHERE id = 1`, 3000)
	assertInt64(t, db, `SELECT users_usage FROM admins WHERE id = 2`, 4200)
	assertInt64(t, db, `SELECT used_traffic FROM service_admins WHERE admin_id = 3 AND service_id = 6`, 600)
	assertInt64(t, db, `SELECT users_usage FROM admins WHERE id = 3`, 600)
}

func TestUsageReceiptSurvivesQueuePruning(t *testing.T) {
	ctx := t.Context()
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "usage.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	createUsageTables(t, ctx, db)
	if _, err := db.Exec("INSERT INTO nodes (id,status) VALUES (7,'connected')"); err != nil {
		t.Fatal(err)
	}
	repo := NewRepository(db, "sqlite")
	record := func(batch string) {
		t.Helper()
		err := repo.StoreCollectedUsage(ctx, NodeRow{ID: 7}, "", nil, batch, []OutboundUsageDelta{{Tag: "fixture", Up: 123, Down: 456}})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := repo.FlushStagedUsage(ctx, 100); err != nil {
			t.Fatal(err)
		}
		if _, err := repo.FlushStagedUsageHistory(ctx, 100, UsagePersistOptions{}); err != nil {
			t.Fatal(err)
		}
	}
	first := "v2.a179732a-48dd-41e3-88ce-bb1f54017628.1"
	second := "v2.a179732a-48dd-41e3-88ce-bb1f54017628.7"
	record(first)
	record(second)
	record("legacy-batch")
	if count, err := repo.PruneProcessedUsageQueue(ctx, time.Now().Add(time.Hour), 100); err != nil || count != 3 {
		t.Fatalf("expected all processed rows pruned, got %d %v", count, err)
	}
	record(first)
	record(second)
	record("legacy-batch")
	assertInt64(t, db, "SELECT uplink FROM nodes WHERE id=7", 369)
	assertInt64(t, db, "SELECT COUNT(*) FROM node_usage_receipts", 2)
}
