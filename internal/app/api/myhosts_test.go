//go:build cgo

package api

import (
	"encoding/json"
	"net/http"
	"testing"

	adminapp "github.com/rebeccapanel/rebecca/internal/app/admin"
)

func TestMyHostsPermissionsAndAtomicSave(t *testing.T) {
	s := newMigratedAPIServer(t)
	insertMasterAPIAdmin(t, s.db, 1, "seller", "fixture", adminapp.RoleStandard, adminapp.StatusActive)
	insertMasterAPIAdmin(t, s.db, 2, "owner", "fixture", adminapp.RoleFullAccess, adminapp.StatusActive)
	for _, query := range []string{
		`INSERT INTO inbounds (tag) VALUES ('myhosts')`,
		`INSERT INTO services (id, name) VALUES (1, 'assigned'), (2, 'other')`,
		`INSERT INTO service_admins (service_id, admin_id) VALUES (1, 1)`,
		`INSERT INTO hosts (id, inbound_tag, remark, address) VALUES (1, 'myhosts', 'one', 'one.example'), (2, 'myhosts', 'two', 'two.example'), (3, 'myhosts', 'other', 'other.example')`,
		`INSERT INTO service_hosts (service_id, host_id, sort) VALUES (1, 1, 0), (1, 2, 1), (2, 3, 0)`,
	} {
		if _, err := s.db.Exec(query); err != nil {
			t.Fatal(err)
		}
	}
	seller := adminBearerToken(t, s, "seller", "fixture")
	owner := adminBearerToken(t, s, "owner", "fixture")
	for _, method := range []string{http.MethodGet, http.MethodPut, http.MethodDelete} {
		if rec := adminJSONRequest(t, s, method, "/api/myhosts", owner, ""); rec.Code != http.StatusForbidden {
			t.Fatalf("global admin %s: %d %s", method, rec.Code, rec.Body)
		}
	}
	saved := `{"hosts":[{"id":2,"enabled":true,"remark":"custom"},{"id":1,"enabled":false}]}`
	if rec := adminJSONRequest(t, s, http.MethodPut, "/api/myhosts", seller, saved); rec.Code != http.StatusOK {
		t.Fatalf("save: %d %s", rec.Code, rec.Body)
	}
	for _, payload := range []string{
		`{"hosts":[{"id":1,"enabled":true},{"id":3,"enabled":true}]}`,
		`{"hosts":[{"id":1,"enabled":true},{"id":1,"enabled":true}]}`,
	} {
		if rec := adminJSONRequest(t, s, http.MethodPut, "/api/myhosts", seller, payload); rec.Code != http.StatusConflict {
			t.Fatalf("invalid host set: %d %s", rec.Code, rec.Body)
		}
	}
	rec := adminJSONRequest(t, s, http.MethodGet, "/api/myhosts", seller, "")
	var result struct {
		Hosts      []myHost `json:"hosts"`
		Customized bool     `json:"customized"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if len(result.Hosts) != 2 || result.Hosts[0].ID != 2 || result.Hosts[0].Remark != "custom" || result.Hosts[1].Enabled || !result.Customized {
		t.Fatalf("invalid requests changed preferences: %+v", result)
	}
	sqliteAssertCount(t, s.db, `SELECT COUNT(*) FROM hosts WHERE id = 2 AND remark = 'two'`, 1)
	if _, err := s.db.Exec(`UPDATE admins SET permissions = '{"self_permissions":{"self_myhosts":false}}' WHERE id = 1`); err != nil {
		t.Fatal(err)
	}
	if rec := adminJSONRequest(t, s, http.MethodGet, "/api/myhosts", seller, ""); rec.Code != http.StatusForbidden {
		t.Fatalf("revoked permission: %d %s", rec.Code, rec.Body)
	}
}
