package migrations

import (
	"context"
	"database/sql"
	"testing"
)

func assertCompositeHostSchema(t *testing.T, ctx context.Context, db *sql.DB, dialect string) {
	t.Helper()
	assertTableColumns(t, ctx, db, dialect, "service_composite_hosts", []string{
		"id", "service_id", "name", "sort", "strategy", "fallback_host_id", "monitoring", "show_members_in_xray", "other_clients",
	})
	assertTableColumns(t, ctx, db, dialect, "service_composite_host_members", []string{
		"composite_id", "host_id", "sort", "mode", "options",
	})
	assertIndex(t, ctx, db, dialect, "service_composite_hosts", "ix_service_composite_hosts_service_sort_id")
	assertIndex(t, ctx, db, dialect, "service_composite_host_members", "ix_service_composite_host_members_sort")
	assertIndex(t, ctx, db, dialect, "service_composite_host_members", "ix_service_composite_host_members_host")
}

// Exercise the actual foreign keys on SQLite and the CI MySQL/MariaDB servers.
func assertCompositeHostServiceCascade(t *testing.T, ctx context.Context, db *sql.DB) {
	t.Helper()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	insert := func(query string, args ...any) int64 {
		t.Helper()
		result, err := tx.ExecContext(ctx, query, args...)
		if err != nil {
			t.Fatal(err)
		}
		id, err := result.LastInsertId()
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	serviceID := insert(`INSERT INTO services (name) VALUES (?)`, t.Name())
	groupID := insert(`INSERT INTO service_composite_hosts (service_id, name, strategy, monitoring)
		VALUES (?, 'Auto', 'random', '{"enabled":false}')`, serviceID)
	if _, err := tx.ExecContext(ctx, `INSERT INTO service_composite_host_members (composite_id, host_id, sort, mode, options)
		VALUES (?, 12, 0, 'inherit', '{}'), (?, 11, 1, 'inherit', '{}')`, groupID, groupID); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM services WHERE id = ?`, serviceID); err != nil {
		t.Fatal(err)
	}
	var groups, members int
	if err := tx.QueryRowContext(ctx, `SELECT
		(SELECT COUNT(*) FROM service_composite_hosts WHERE id = ?),
		(SELECT COUNT(*) FROM service_composite_host_members WHERE composite_id = ?)`, groupID, groupID).Scan(&groups, &members); err != nil {
		t.Fatal(err)
	}
	if groups != 0 || members != 0 {
		t.Fatalf("deleting a service left %d composite hosts and %d members", groups, members)
	}
}

func TestServiceCompositeHostsUpgradeFromSchema83(t *testing.T) {
	ctx := context.Background()
	db := openSQLiteTestDB(t)
	db.SetMaxOpenConns(1)
	if err := RunMigrationsTo(ctx, db, "sqlite", 83); err != nil {
		t.Fatal(err)
	}
	assertNoTable(t, ctx, db, "sqlite", "service_composite_hosts")
	assertNoTable(t, ctx, db, "sqlite", "service_composite_host_members")
	exec := func(statement string) {
		t.Helper()
		if _, err := db.ExecContext(ctx, statement); err != nil {
			t.Fatalf("%s: %v", statement, err)
		}
	}
	exec(`PRAGMA foreign_keys = ON`)
	exec(`INSERT INTO services (id, name) VALUES (7, 'existing')`)
	exec(`INSERT INTO inbounds (tag) VALUES ('edge')`)
	const insertHost = `INSERT INTO hosts (id, remark, address, inbound_tag) VALUES (11, 'first', 'a.example', 'edge')`
	const assignHost = `INSERT INTO service_hosts (service_id, host_id, sort) VALUES (7, 11, 1)`
	exec(insertHost)
	exec(assignHost)
	exec(`INSERT INTO hosts (id, remark, address, inbound_tag) VALUES (12, 'second', 'b.example', 'edge')`)
	exec(`INSERT INTO service_hosts (service_id, host_id, sort) VALUES (7, 12, 0)`)
	if err := RunMigrationsTo(ctx, db, "sqlite", 84); err != nil {
		t.Fatal(err)
	}
	assertCompositeHostSchema(t, ctx, db, "sqlite")
	assertDBInt64Migration(t, db, `SELECT COUNT(*) FROM service_composite_hosts`, 0)
	assertDBInt64Migration(t, db, `SELECT COUNT(*) FROM service_composite_host_members`, 0)
	assertDBInt64Migration(t, db, `SELECT sort FROM service_hosts WHERE service_id = 7 AND host_id = 11`, 1)

	// Groups may overlap and may temporarily share names and sort positions.
	exec(`INSERT INTO service_composite_hosts (service_id, name, strategy, fallback_host_id, monitoring)
		VALUES (7, 'Auto', 'roundRobin', 11, '{"enabled":true}'), (7, 'Auto', 'random', NULL, '{}')`)
	exec(`INSERT INTO service_composite_host_members (composite_id, host_id, sort, mode, options)
		VALUES (1, 11, 0, 'pairs', '{"pairs":[{"address":"a.example"}]}'), (1, 12, 1, 'inherit', '{}'),
		       (2, 11, 0, 'inherit', '{}'), (2, 12, 0, 'inherit', '{}')`)
	if _, err := db.ExecContext(ctx, `INSERT INTO service_composite_host_members (composite_id, host_id, sort, mode, options)
		VALUES (1, 11, 2, 'inherit', '{}')`); err == nil {
		t.Fatal("duplicate host in the same composite was accepted")
	}

	// Snapshot restores replace the original rows while retaining their IDs.
	exec(`DELETE FROM service_hosts WHERE host_id = 11`)
	exec(`DELETE FROM hosts WHERE id = 11`)
	exec(insertHost)
	exec(assignHost)
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if err := up000084ServiceCompositeHosts(ctx, tx); err != nil {
		t.Fatalf("reapply migration: %v", err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	assertDBInt64Migration(t, db, `SELECT COUNT(*) FROM service_composite_host_members`, 4)
	assertDBInt64Migration(t, db, `SELECT fallback_host_id FROM service_composite_hosts WHERE id = 1`, 11)
	assertDBStringMigration(t, db, `SELECT options FROM service_composite_host_members WHERE composite_id = 1 AND host_id = 11`, `{"pairs":[{"address":"a.example"}]}`)
	exec(`DELETE FROM service_composite_hosts WHERE id = 1`)
	assertDBInt64Migration(t, db, `SELECT COUNT(*) FROM service_composite_host_members WHERE composite_id = 1`, 0)
	assertDBInt64Migration(t, db, `SELECT COUNT(*) FROM service_composite_host_members WHERE composite_id = 2`, 2)
	assertDBInt64Migration(t, db, `SELECT COUNT(*) FROM service_hosts WHERE service_id = 7`, 2)
	assertCompositeHostServiceCascade(t, ctx, db)
}
