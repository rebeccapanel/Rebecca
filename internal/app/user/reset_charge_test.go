//go:build cgo

package user

import (
	"context"
	"strings"
	"testing"

	adminapp "github.com/rebeccapanel/rebecca/internal/app/admin"
)

func TestManualUsageResetChargesTheOwnerCreatedTraffic(t *testing.T) {
	ctx := context.Background()
	db := newLifecycleTestDB(t)
	repo := NewRepository(db, "sqlite")

	for _, statement := range []string{
		`CREATE TABLE user_credentials (id INTEGER PRIMARY KEY, user_id INTEGER, type TEXT, settings TEXT)`,
		`ALTER TABLE users ADD COLUMN credential_key TEXT`,
		`ALTER TABLE users ADD COLUMN speed_limit_kbps BIGINT DEFAULT 0`,
		`ALTER TABLE users ADD COLUMN ip_limit BIGINT DEFAULT 0`,
		`ALTER TABLE admins ADD COLUMN traffic_limit_mode TEXT`,
		`ALTER TABLE admins ADD COLUMN data_limit BIGINT NULL`,
		`INSERT INTO admins (id, role, created_traffic, traffic_limit_mode, data_limit) VALUES (7, 'standard', 1000, 'created_traffic', 1500)`,
		`INSERT INTO users (id, username, status, used_traffic, data_limit, admin_id) VALUES (1, 'fits', 'active', 400, 1000, 7), (2, 'too_big', 'active', 400, 1000, 7)`,
	} {
		if _, err := db.ExecContext(ctx, statement); err != nil && !strings.Contains(err.Error(), "duplicate column") {
			t.Fatal(err)
		}
	}
	owner := adminapp.Admin{ID: 9, Role: adminapp.RoleSudo, Permissions: adminapp.AdminPermissions{Users: adminapp.UserPermissionSettings{ResetUsage: true}}}

	if _, err := repo.resetUserMutation(ctx, owner, UserTarget{ID: 1}); err != nil {
		t.Fatal(err)
	}
	assertLifecycleInt64(t, db, `SELECT created_traffic FROM admins WHERE id = 7`, 1400)

	if _, err := repo.resetUserMutation(ctx, owner, UserTarget{ID: 2}); err == nil {
		t.Fatal("a reset that does not fit in the owner's quota must be refused")
	}
	assertLifecycleInt64(t, db, `SELECT used_traffic FROM users WHERE id = 2`, 400)
	assertLifecycleInt64(t, db, `SELECT created_traffic FROM admins WHERE id = 7`, 1400)
}
