package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	adminapp "github.com/rebeccapanel/rebecca/internal/app/admin"
	"github.com/rebeccapanel/rebecca/internal/app/migrations"
	_ "modernc.org/sqlite"
)

func TestCanManageAdminAPIKeys(t *testing.T) {
	roles := []adminapp.AdminRole{
		adminapp.RoleFullAccess,
		adminapp.RoleSudo,
		adminapp.RoleReseller,
		adminapp.RoleStandard,
	}
	for _, actorRole := range roles {
		for _, targetRole := range roles {
			want := (actorRole == adminapp.RoleFullAccess || actorRole == adminapp.RoleSudo) && targetRole != adminapp.RoleFullAccess
			if actorRole == adminapp.RoleSudo && targetRole == adminapp.RoleSudo {
				want = false
			}
			if got := canManageAdminAPIKeys(sudoWithEdit(actorRole), adminapp.Admin{Role: targetRole}); got != want {
				t.Fatalf("actor=%s target=%s got=%v want=%v", actorRole, targetRole, got, want)
			}
		}
	}
}

func TestAdminAPIKeyHelpersKeepSecretOutOfStorageAndEnforceOwner(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if _, err := db.Exec(`CREATE TABLE admin_api_keys (
		id INTEGER PRIMARY KEY, admin_id INTEGER NOT NULL, key_hash TEXT NOT NULL UNIQUE,
		created_at DATETIME NOT NULL, expires_at DATETIME NULL, last_used_at DATETIME NULL
	)`); err != nil {
		t.Fatal(err)
	}

	tx, err := db.BeginTx(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	created, err := createAdminAPIKeyTx(context.Background(), tx, 42, "1m", time.Date(2026, 8, 11, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if created.APIKey == nil || created.MaskedKey == nil || created.ExpiresAt == nil {
		t.Fatalf("incomplete create response: %#v", created)
	}
	var storedHash string
	if err := tx.QueryRow(`SELECT key_hash FROM admin_api_keys WHERE id = ? AND admin_id = ?`, created.ID, 42).Scan(&storedHash); err != nil {
		t.Fatal(err)
	}
	if storedHash == *created.APIKey || storedHash != adminapp.APIKeyTokenHash(*created.APIKey) {
		t.Fatal("database must contain only the keyed hash, never the API key secret")
	}

	err = deleteAdminAPIKeyTx(context.Background(), tx, 99, created.ID)
	var notFound statusError
	if !errors.As(err, &notFound) || notFound.status != http.StatusNotFound {
		t.Fatalf("wrong owner delete error = %v", err)
	}
	if err := deleteAdminAPIKeyTx(context.Background(), tx, 42, created.ID); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
}

func TestManagedAdminAPIKeyRouteWithModernSQLite(t *testing.T) {
	db, err := sql.Open("sqlite", "file:"+filepath.Join(t.TempDir(), "managed-api-keys.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := migrations.RunMigrations(context.Background(), db, "sqlite"); err != nil {
		t.Fatal(err)
	}

	insertAdmin := func(id int64, username string, role adminapp.AdminRole) {
		permissions, err := json.Marshal(adminapp.RoleDefaultPermissions(role))
		if err != nil {
			t.Fatal(err)
		}
		_, err = db.Exec(`INSERT INTO admins (
			id, username, hashed_password, role, permissions, status, subscription_settings,
			users_usage, lifetime_usage, created_traffic, deleted_users_usage,
			traffic_limit_mode, use_service_traffic_limits, show_user_traffic, delete_user_usage_limit_enabled
		) VALUES (?, ?, 'unused', ?, ?, 'active', '{}', 0, 0, 0, 0, 'used_traffic', 0, 1, 0)`,
			id, username, string(role), string(permissions))
		if err != nil {
			t.Fatal(err)
		}
	}
	insertAdmin(1, "operator", adminapp.RoleSudo)
	insertAdmin(2, "seller", adminapp.RoleReseller)
	insertAdmin(3, "owner", adminapp.RoleFullAccess)

	actor := sudoWithEdit(adminapp.RoleSudo)
	actor.ID, actor.Username = 1, "operator"
	server := &Server{db: db, dialect: "sqlite", adminRepo: adminapp.NewRepository(db, "sqlite")}
	request := func(method, path, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		principal := adminPrincipal{
			ID:       actor.ID,
			Username: actor.Username,
			Role:     string(actor.Role),
			Context:  adminapp.EffectiveAdminContext{Admin: actor, Source: adminapp.AuthSourceSession},
		}
		req = req.WithContext(context.WithValue(req.Context(), adminContextKey, principal))
		rec := httptest.NewRecorder()
		server.handleAdminMutationPath(rec, req)
		return rec
	}

	rec := request(http.MethodPost, "/api/admin/seller/api-keys", `{"lifetime":"forever"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("create status=%d body=%s", rec.Code, rec.Body.String())
	}
	var created apiKeyResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if created.APIKey == nil {
		t.Fatal("create response omitted one-time API key")
	}

	rec = request(http.MethodGet, "/api/admin/seller/api-keys", "")
	if rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), *created.APIKey) || strings.Contains(rec.Body.String(), `"api_key"`) {
		t.Fatalf("unsafe list status=%d body=%s", rec.Code, rec.Body.String())
	}
	rec = request(http.MethodPost, "/api/admin/owner/api-keys", `{"lifetime":"forever"}`)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("full access target status=%d body=%s", rec.Code, rec.Body.String())
	}
	rec = request(http.MethodDelete, "/api/admin/seller/api-keys/"+strconv.FormatInt(created.ID, 10), "")
	if rec.Code != http.StatusNoContent {
		t.Fatalf("delete status=%d body=%s", rec.Code, rec.Body.String())
	}

	var actionCount int
	if err := db.QueryRow(`SELECT COUNT(*) FROM recent_actions WHERE resource_key = 'seller' AND action_type IN ('admin.api_key.create', 'admin.api_key.delete')`).Scan(&actionCount); err != nil {
		t.Fatal(err)
	}
	if actionCount != 2 {
		t.Fatalf("recent action count=%d", actionCount)
	}
}

func TestCanManageAdminAPIKeysGatedBySudoAndTwoFactorPermissions(t *testing.T) {
	sudo := sudoWithEdit(adminapp.RoleSudo)
	if canManageAdminAPIKeys(sudo, adminapp.Admin{Role: adminapp.RoleSudo}) {
		t.Fatal("sudo must not manage keys of another sudo by default")
	}
	sudo.Permissions.AdminManagement.CanManageSudo = true
	if !canManageAdminAPIKeys(sudo, adminapp.Admin{Role: adminapp.RoleSudo}) {
		t.Fatal("sudo with can_manage_sudo may manage keys of another sudo")
	}
	protected := adminapp.Admin{Role: adminapp.RoleReseller, Require2FA: true}
	if canManageAdminAPIKeys(sudo, protected) {
		t.Fatal("keys for a 2FA protected admin need manage_2fa")
	}
	sudo.Permissions.AdminManagement.Manage2FA = true
	if !canManageAdminAPIKeys(sudo, protected) {
		t.Fatal("manage_2fa allows keys for a 2FA protected admin")
	}
	if !canManageAdminAPIKeys(adminapp.Admin{Role: adminapp.RoleFullAccess}, adminapp.Admin{Role: adminapp.RoleSudo, TOTPEnabled: true}) {
		t.Fatal("full access may manage any non full access admin")
	}
}

func TestAdminSelfEditAndGrantLimits(t *testing.T) {
	sudo := adminapp.Admin{Role: adminapp.RoleSudo}
	fields := map[string]json.RawMessage{"role": json.RawMessage(`"full_access"`)}
	if ensureSelfEditAllowed(sudo, fields) == nil {
		t.Fatal("non full access admins must not change their own role")
	}
	if ensureSelfEditAllowed(sudo, map[string]json.RawMessage{"permissions": json.RawMessage(`{}`)}) == nil {
		t.Fatal("non full access admins must not change their own permissions")
	}
	if err := ensureSelfEditAllowed(sudo, map[string]json.RawMessage{"password": json.RawMessage(`"secret1"`)}); err != nil {
		t.Fatalf("own password change must stay allowed: %v", err)
	}
	if err := ensureCanManageAdmin(sudo, adminapp.Admin{Role: adminapp.RoleSudo}); err == nil {
		t.Fatal("sudo without can_manage_sudo must not manage another sudo")
	}
	if ensureCanGrantAdminAccess(sudo, adminapp.RoleSudo, adminapp.AdminPermissions{}, nil) == nil {
		t.Fatal("sudo without can_manage_sudo must not create a sudo")
	}
	var perms adminapp.AdminPermissions
	perms.AdminManagement.CanManageSudo = true
	if ensureCanGrantAdminAccess(sudo, adminapp.RoleReseller, perms, nil) == nil {
		t.Fatal("can_manage_sudo cannot be granted without holding it")
	}
	if err := ensureCanGrantAdminAccess(adminapp.Admin{Role: adminapp.RoleFullAccess}, adminapp.RoleSudo, perms, nil); err != nil {
		t.Fatal(err)
	}
}

func sudoWithEdit(role adminapp.AdminRole) adminapp.Admin {
	admin := adminapp.Admin{Role: role}
	admin.Permissions.AdminManagement.CanEdit = true
	return admin
}

func TestAdminAPIKeysNeedAdminEditPermission(t *testing.T) {
	sudo := adminapp.Admin{Role: adminapp.RoleSudo}
	if canManageAdminAPIKeys(sudo, adminapp.Admin{Role: adminapp.RoleStandard}) {
		t.Fatal("sudo without can_edit must not manage admin API keys")
	}
}
