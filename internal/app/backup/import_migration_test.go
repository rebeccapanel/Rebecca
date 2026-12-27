package backup

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/rebeccapanel/rebecca/internal/app/compositehost"
	"github.com/rebeccapanel/rebecca/internal/app/migrations"
)

func TestImportOldBackupIsMigratedToCurrentSchema(t *testing.T) {
	ctx := context.Background()
	sourcePath := filepath.Join(t.TempDir(), "source.sqlite3")
	sourceDB := openSQLiteForBackupTest(t, sourcePath)
	defer sourceDB.Close()
	if err := migrations.RunMigrationsTo(ctx, sourceDB, "sqlite", 59); err != nil {
		t.Fatal(err)
	}
	if _, err := sourceDB.Exec(`INSERT INTO admins (id, username, hashed_password, role, status) VALUES (9001, 'admin', 'hash', 'standard', 'active')`); err != nil {
		t.Fatal(err)
	}
	if _, err := sourceDB.Exec(`INSERT INTO users (id, username, admin_id, status, credential_key, subadress) VALUES (9001, 'alice', 9001, 'active', '0123456789abcdef0123456789abcdef', 'tok-alice')`); err != nil {
		t.Fatal(err)
	}
	exported, err := NewService(sourceDB, "sqlite", sqliteURL(sourcePath)).Export(ctx, ScopeDatabase)
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(exported.Path)

	targetPath := filepath.Join(t.TempDir(), "target.sqlite3")
	targetDB := openSQLiteForBackupTest(t, targetPath)
	defer targetDB.Close()
	if err := migrations.RunMigrations(ctx, targetDB, "sqlite"); err != nil {
		t.Fatal(err)
	}
	expected, err := migrations.Version(ctx, targetDB, "sqlite")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := NewService(targetDB, "sqlite", sqliteURL(targetPath)).Import(ctx, exported.Path); err != nil {
		t.Fatalf("import v59 backup into current schema: %v", err)
	}
	var token string
	if err := targetDB.QueryRowContext(ctx, `SELECT subscription_token FROM users WHERE id = 9001`).Scan(&token); err != nil {
		t.Fatal(err)
	}
	if token != "tok-alice" {
		t.Fatalf("subscription token after restore = %q", token)
	}
	version, err := migrations.Version(ctx, targetDB, "sqlite")
	if err != nil {
		t.Fatal(err)
	}
	if version.GooseVersion != expected.GooseVersion {
		t.Fatalf("restored database schema version = %d, want %d", version.GooseVersion, expected.GooseVersion)
	}
	var tables int
	if err := targetDB.QueryRowContext(ctx, `SELECT COUNT(*) FROM sqlite_master WHERE type='table'
		AND name IN ('node_control_transports','node_revoked_control_identities','node_usage_receipts')`).Scan(&tables); err != nil || tables != 3 {
		t.Fatalf("control transport tables missing after restore: %d %v", tables, err)
	}
	if groups, err := compositehost.List(ctx, targetDB, 1); err != nil || len(groups) != 0 {
		t.Fatalf("legacy backup should migrate with no composite hosts: %v, %v", groups, err)
	}
}

func TestCompositeHostsSQLiteBackup(t *testing.T) {
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "source.sqlite3")
	source := openSQLiteForBackupTest(t, path)
	defer source.Close()
	if err := migrations.RunMigrations(ctx, source, "sqlite"); err != nil {
		t.Fatal(err)
	}
	// Both group and member order differ from their numeric IDs.
	if _, err := source.ExecContext(ctx, `
		INSERT INTO services (id, name) VALUES (7, 'Team');
		INSERT INTO inbounds (tag) VALUES ('edge');
		INSERT INTO hosts (id, remark, address, inbound_tag) VALUES
			(11, 'first', 'a.example', 'edge'), (12, 'second', 'b.example', 'edge');
		INSERT INTO service_hosts (service_id, host_id, sort) VALUES (7, 11, 0), (7, 12, 1);
		INSERT INTO service_composite_hosts (id, service_id, name, sort, strategy, fallback_host_id,
			monitoring, show_members_in_xray, other_clients) VALUES
			(10, 7, 'Backup', 1, 'random', NULL, '{"enabled":false}', 0, 'expand'),
			(20, 7, 'اروپا', 0, 'leastPing', 12, '{"enabled":true,"url":"https://probe.example/","interval_seconds":30}', 1, 'omit');
		INSERT INTO service_composite_host_members (composite_id, host_id, sort, mode, options) VALUES
			(10, 11, 0, 'inherit', '{}'), (10, 12, 1, 'inherit', '{}'),
			(20, 12, 0, 'pairs', '{"pairs":[{"address":"b.example"}]}'),
			(20, 11, 1, 'product', '{"addresses":["a.example"]}');
	`); err != nil {
		t.Fatal(err)
	}
	want, err := compositehost.List(ctx, source, 7)
	if err != nil || len(want) != 2 || want[0].Name != "اروپا" || len(want[0].Members) != 2 || want[0].Members[0].HostID != 12 {
		t.Fatalf("unexpected source groups: %+v, %v", want, err)
	}
	exported, err := NewService(source, "sqlite", sqliteURL(path)).Export(ctx, ScopeDatabase)
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(exported.Path)

	for _, foreignKeys := range []string{"OFF", "ON"} {
		t.Run("foreign_keys="+foreignKeys, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "target.sqlite3")
			target := openSQLiteForBackupTest(t, path)
			defer target.Close()
			target.SetMaxOpenConns(1)
			if _, err := target.ExecContext(ctx, `PRAGMA journal_mode=WAL; PRAGMA wal_autocheckpoint=0;
				CREATE TABLE stale(id INTEGER PRIMARY KEY); PRAGMA wal_checkpoint(TRUNCATE);
				PRAGMA foreign_keys=`+foreignKeys); err != nil {
				t.Fatal(err)
			}
			backup := NewService(target, "sqlite", sqliteURL(path))
			if _, err := backup.Import(ctx, exported.Path); err != nil {
				t.Fatal(err)
			}
			// Restoring over a migrated database must also replace existing groups.
			if _, err := target.ExecContext(ctx, `UPDATE service_composite_hosts SET name = 'stale'`); err != nil {
				t.Fatal(err)
			}
			if _, err := backup.Import(ctx, exported.Path); err != nil {
				t.Fatalf("restore over existing groups: %v", err)
			}
			got, err := compositehost.List(ctx, target, 7)
			if err != nil || !reflect.DeepEqual(got, want) {
				t.Fatalf("restored composite hosts: %+v, %v", got, err)
			}
			var indexes int
			if err := target.QueryRowContext(ctx, `SELECT COUNT(*) FROM sqlite_master WHERE type = 'index' AND name IN (
				'ix_service_composite_hosts_service_sort_id', 'ix_service_composite_host_members_sort',
				'ix_service_composite_host_members_host')`).Scan(&indexes); err != nil || indexes != 3 {
				t.Errorf("restored %d of 3 composite host indexes: %v", indexes, err)
			}
			// A second connection must see the import even before a WAL checkpoint.
			reader := openSQLiteForBackupTest(t, path)
			defer reader.Close()
			if got, err := compositehost.List(ctx, reader, 7); err != nil || !reflect.DeepEqual(got, want) {
				t.Errorf("new connection cannot read restored composite hosts: %+v, %v", got, err)
			}
			if foreignKeys == "ON" {
				if _, err := target.ExecContext(ctx, `DELETE FROM services WHERE id = 7`); err != nil {
					t.Fatal(err)
				}
				var members int
				if err := target.QueryRowContext(ctx, `SELECT COUNT(*) FROM service_composite_host_members`).Scan(&members); err != nil || members != 0 {
					t.Fatalf("post-restore cascade left %d members: %v", members, err)
				}
			}
		})
	}
}
