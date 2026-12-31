//go:build cgo

package api

import (
	"net/http"
	"strings"
	"testing"

	adminapp "github.com/rebeccapanel/rebecca/internal/app/admin"
)

func TestAbuseBlockerSaveQueuesNodeSync(t *testing.T) {
	server, db := testAdminServer(t)
	insertMasterAPIAdmin(t, db, 1, "pouria", "pass123", adminapp.RoleFullAccess, adminapp.StatusActive)
	token := adminBearerToken(t, server, "pouria", "pass123")

	rec := adminJSONRequest(t, server, http.MethodGet, "/api/core/abuse-blocker", token, "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"enabled":false`) {
		t.Fatalf("get status = %d body=%s", rec.Code, rec.Body.String())
	}
	rec = adminJSONRequest(t, server, http.MethodPut, "/api/core/abuse-blocker", token, `{"enabled":true,"ips":["0.0.0.0/0"],"domains":[]}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("unsafe put status = %d body=%s", rec.Code, rec.Body.String())
	}
	assertMasterAPICount(t, db, `SELECT COUNT(*) FROM node_operations WHERE operation_type = 'sync_config'`, 0)
	for range 2 {
		rec = adminJSONRequest(t, server, http.MethodPut, "/api/core/abuse-blocker", token, `{"enabled":true,"ips":["25.0.0.0/8"],"domains":[]}`)
		if rec.Code != http.StatusOK {
			t.Fatalf("put status = %d body=%s", rec.Code, rec.Body.String())
		}
	}
	rec = adminJSONRequest(t, server, http.MethodGet, "/api/core/abuse-blocker", token, "")
	if !strings.Contains(rec.Body.String(), `"enabled":true,"ips":["25.0.0.0/8"]`) {
		t.Fatalf("saved settings = %s", rec.Body.String())
	}
	assertMasterAPICount(t, db, `SELECT COUNT(*) FROM node_operations WHERE operation_type = 'sync_config' AND node_id IS NULL`, 2)
}
