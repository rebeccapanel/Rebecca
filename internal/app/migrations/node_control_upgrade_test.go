package migrations

import (
	"context"
	"testing"
)

func TestNodeControlMigrationsUpgradeFromSchema71(t *testing.T) {
	ctx := context.Background()
	db := openSQLiteTestDB(t)
	if err := RunMigrationsTo(ctx, db, "sqlite", 71); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO mcp_memories (id, title, content, updated_at) VALUES (9, 'example', 'preserve me', 100)`); err != nil {
		t.Fatal(err)
	}

	if err := RunMigrations(ctx, db, "sqlite"); err != nil {
		t.Fatal(err)
	}
	version, err := Version(ctx, db, "sqlite")
	if err != nil || version.GooseVersion < 73 {
		t.Fatalf("expected the control transport migrations, got %#v: %v", version, err)
	}
	assertDBStringMigration(t, db, `SELECT content FROM mcp_memories WHERE id = 9`, "preserve me")
	assertTableColumns(t, ctx, db, "sqlite", "user_push_subscriptions", []string{"user_id", "endpoint"})
	assertTableColumns(t, ctx, db, "sqlite", "node_control_transports", []string{"node_id", "desired_generation", "active_generation"})
	assertTableColumns(t, ctx, db, "sqlite", "node_revoked_control_identities", []string{"certificate_fingerprint"})
	assertTableColumns(t, ctx, db, "sqlite", "node_usage_receipts", []string{"node_id", "batch_key", "sequence"})
}
