package api

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"github.com/rebeccapanel/rebecca/internal/app/compositehost"
	"github.com/rebeccapanel/rebecca/internal/app/xrayconfig"
)

func newCompositeHostDependencyServer(t *testing.T) (*Server, string) {
	t.Helper()
	server, token := newLabelsMigratedServer(t)
	execIntegritySQL(t, server.db,
		`INSERT INTO xray_config (id, data) VALUES (1, '{"inbounds":[
			{"tag":"label-in","protocol":"vless","port":443,"settings":{"clients":[],"decryption":"none"}},
			{"tag":"other-in","protocol":"vless","port":8443,"settings":{"clients":[],"decryption":"none"}}
		],"outbounds":[{"tag":"DIRECT","protocol":"freedom"}]}') ON CONFLICT(id) DO UPDATE SET data = excluded.data`,
		`INSERT INTO inbounds (tag) VALUES ('other-in')`,
		`INSERT INTO services (id, name) VALUES (7, 'team')`,
		`INSERT INTO hosts (id, remark, address, inbound_tag, address_options) VALUES
			(11, 'first', 'a.example', 'label-in', '["alt.example"]'), (12, 'second', 'b.example', 'other-in', NULL)`,
		`INSERT INTO service_hosts (service_id, host_id, sort) VALUES (7, 11, 0), (7, 12, 1)`,
		`INSERT INTO service_composite_hosts (id, service_id, name, strategy, fallback_host_id, monitoring)
			VALUES (9, 7, 'Auto Edge', 'roundRobin', 11, '{"enabled":true,"url":"https://example.com/health","interval_seconds":30}')`,
		`INSERT INTO service_composite_host_members (composite_id, host_id, sort, mode, options) VALUES
			(9, 11, 0, 'pairs', '{"pairs":[{"address":"alt.example"}]}'), (9, 12, 1, 'inherit', '{}')`,
	)
	return server, token
}

func assertCompositeHostDependencies(t *testing.T, server *Server, remark string) {
	t.Helper()
	sqliteAssertCount(t, server.db, `SELECT COUNT(*) FROM hosts
		WHERE id = 11 AND inbound_tag = 'label-in' AND remark = ? AND address_options = '["alt.example"]'`, 1, remark)
	sqliteAssertCount(t, server.db, `SELECT COUNT(*) FROM service_hosts WHERE service_id = 7 AND host_id IN (11, 12)`, 2)
	groups, err := compositehost.List(t.Context(), server.db, 7)
	if err != nil {
		t.Fatal(err)
	}
	if len(groups) != 1 || groups[0].ID == nil || *groups[0].ID != 9 ||
		groups[0].FallbackHostID == nil || *groups[0].FallbackHostID != 11 {
		t.Fatalf("group or fallback changed: %+v", groups)
	}
	members := groups[0].Members
	if len(members) != 2 || members[0].HostID != 11 || members[1].HostID != 12 ||
		len(members[0].Pairs) != 1 || members[0].Pairs[0].Address != "alt.example" {
		t.Fatalf("members changed: %+v", members)
	}
}

func TestCompositeHostDependenciesRejectBreakingChanges(t *testing.T) {
	for _, tt := range []struct{ name, method, path, body string }{
		{"delete host", http.MethodPut, "/api/hosts", `{"label-in":[]}`},
		{"remove selected address", http.MethodPut, "/api/hosts", `{"label-in":[{"id":11,"remark":"first","address":"a.example","address_options":[],"security":"inbound_default"}]}`},
		{"delete inbound", http.MethodDelete, "/api/inbounds/label-in", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			server, token := newCompositeHostDependencyServer(t)
			rec := sqliteJSONRequest(server, tt.method, tt.path, token, tt.body)
			if rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "Auto Edge") {
				t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
			}
			assertCompositeHostDependencies(t, server, "first")
			if _, err := server.configRepo.GetInbound(t.Context(), "label-in"); err != nil {
				t.Fatal(err)
			}
			sqliteAssertCount(t, server.db, `SELECT COUNT(*) FROM inbounds WHERE tag = 'label-in'`, 1)
			sqliteAssertCount(t, server.db, `SELECT COUNT(*) FROM node_operations WHERE operation_type = 'sync_config'`, 0)
		})
	}
}

func TestCompositeHostDependenciesAllowDisableAndEnable(t *testing.T) {
	server, token := newCompositeHostDependencyServer(t)
	for _, tt := range []struct {
		body     string
		disabled int64
	}{
		{`{"is_disabled":true}`, 1},
		{`{"is_disabled":false}`, 0},
	} {
		rec := sqliteJSONRequest(server, http.MethodPut, "/api/hosts/11/status", token, tt.body)
		if rec.Code != http.StatusOK {
			t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
		}
		sqliteAssertCount(t, server.db, `SELECT is_disabled FROM hosts WHERE id = 11`, tt.disabled)
		assertCompositeHostDependencies(t, server, "first")
	}
}

func TestCompositeHostDependenciesSnapshotRestore(t *testing.T) {
	for _, tt := range []struct {
		name        string
		foreignKeys bool
		invalidate  func(*xrayconfig.MutationSnapshot)
	}{
		{"restore with foreign keys", true, nil},
		{"restore without foreign keys", false, nil},
		{"remove selected address", true, func(s *xrayconfig.MutationSnapshot) { s.Hosts[0].AddressOptions = nil }},
		{"unassign member", true, func(s *xrayconfig.MutationSnapshot) { s.ServiceHosts = nil }},
	} {
		t.Run(tt.name, func(t *testing.T) {
			server, _ := newCompositeHostDependencyServer(t)
			server.db.SetMaxOpenConns(1)
			execIntegritySQL(t, server.db, `PRAGMA foreign_keys = `+strconv.FormatBool(tt.foreignKeys),
				`INSERT INTO hosts (id, remark, address, inbound_tag) VALUES (13, 'new', 'new.example', 'label-in')`,
				`INSERT INTO service_hosts (service_id, host_id, sort) VALUES (7, 13, 2)`,
				`INSERT INTO admin_host_preferences (admin_id, host_id, enabled) VALUES (1, 11, 0), (1, 13, 0)`,
				`INSERT INTO recent_actions
				(id, action_type, resource_type, resource_key, actor_username, auth_source, summary, after_hash, created_at)
				VALUES (42, 'update', 'hosts', 'label-in', 'root', 'api', 'Update hosts', '', CURRENT_TIMESTAMP)`)
			ctx := context.WithValue(t.Context(), adminContextKey, adminPrincipal{ID: 1})
			tx, err := server.db.BeginTx(ctx, nil)
			if err != nil {
				t.Fatal(err)
			}
			snapshot, err := server.configRepo.CaptureMutationSnapshotTx(ctx, tx, xrayconfig.SnapshotScope{HostTags: []string{"label-in"}})
			_ = tx.Rollback()
			if err != nil {
				t.Fatal(err)
			}
			if len(snapshot.Hosts) != 2 || len(snapshot.ServiceHosts) != 2 {
				t.Fatalf("unexpected snapshot: %+v", snapshot)
			}
			hash, err := xrayconfig.SnapshotHash(snapshot)
			if err != nil {
				t.Fatal(err)
			}
			snapshot.Hosts[0].Remark = "restored"
			// The original list contained host 14 instead of newly added host 13.
			snapshot.Hosts[1].ID, snapshot.ServiceHosts[1].HostID = 14, 14
			retainedTemplate := `{"dns":{"servers":["1.1.1.1"]}}`
			recreatedTemplate := `{"dns":{"servers":["9.9.9.9"]}}`
			snapshot.Hosts[0].XrayJSONTemplate, snapshot.Hosts[1].XrayJSONTemplate = &retainedTemplate, &recreatedTemplate
			if tt.invalidate != nil {
				tt.invalidate(&snapshot)
			}
			err = server.configRepo.RestoreMutationSnapshot(ctx, 42, hash, snapshot, nil)
			sqliteAssertCount(t, server.db, `SELECT COUNT(*) FROM admin_host_preferences WHERE admin_id = 1 AND host_id = 11 AND enabled = 0`, 1)
			if tt.invalidate != nil {
				if !errors.Is(err, compositehost.ErrInvalid) || !strings.Contains(err.Error(), "Auto Edge") {
					t.Fatalf("expected invalid Auto Edge dependency, got %v", err)
				}
				assertCompositeHostDependencies(t, server, "first")
				sqliteAssertCount(t, server.db, `SELECT COUNT(*) FROM hosts WHERE id=11 AND xray_json_template IS NULL`, 1)
				sqliteAssertCount(t, server.db, `SELECT COUNT(*) FROM admin_host_preferences WHERE host_id=13`, 1)
				sqliteAssertCount(t, server.db, `SELECT COUNT(*) FROM hosts WHERE id=14`, 0)
				sqliteAssertCount(t, server.db, `SELECT COUNT(*) FROM recent_actions WHERE id = 42 AND rollback_status = 'available'`, 1)
				sqliteAssertCount(t, server.db, `SELECT COUNT(*) FROM node_operations WHERE operation_type = 'sync_config'`, 0)
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			assertCompositeHostDependencies(t, server, "restored")
			sqliteAssertCount(t, server.db, `SELECT COUNT(*) FROM hosts WHERE id=11 AND xray_json_template=?`, 1, retainedTemplate)
			sqliteAssertCount(t, server.db, `SELECT COUNT(*) FROM hosts WHERE id=14 AND xray_json_template=?`, 1, recreatedTemplate)
			sqliteAssertCount(t, server.db, `SELECT COUNT(*) FROM hosts WHERE id=13`, 0)
			sqliteAssertCount(t, server.db, `SELECT COUNT(*) FROM admin_host_preferences WHERE host_id=13`, 0)
			sqliteAssertCount(t, server.db, `SELECT COUNT(*) FROM service_hosts JOIN hosts ON hosts.id=host_id WHERE service_id=7 AND host_id=14`, 1)
			sqliteAssertCount(t, server.db, `SELECT COUNT(*) FROM recent_actions WHERE id = 42 AND rollback_status = 'undone'`, 1)
		})
	}
}

func TestCompositeHostDependenciesInboundRollback(t *testing.T) {
	server, token := newCompositeHostDependencyServer(t)
	db := server.db
	db.SetMaxOpenConns(1)
	execIntegritySQL(t, db, `PRAGMA foreign_keys = ON`)
	// Restoring the old port list fits one selected address but not two.
	var ports []string
	for i := range compositehost.MaxOutbounds / 2 {
		ports = append(ports, strconv.Itoa(8000+i))
	}
	oldPorts := strings.Join(ports, ",")
	if _, err := db.Exec(`UPDATE xray_config SET data=json_set(data,'$.inbounds[0].port',?) WHERE id=1`, oldPorts); err != nil {
		t.Fatal(err)
	}
	rec := sqliteJSONRequest(server, http.MethodPut, "/api/inbounds/label-in", token,
		`{"tag":"label-in","protocol":"vless","port":9443,"settings":{"clients":[],"decryption":"none"}}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("update status=%d body=%s", rec.Code, rec.Body.String())
	}
	var actionID int64
	if err := db.QueryRow(`SELECT id FROM recent_actions WHERE action_type='inbound.update' AND resource_key='label-in'`).Scan(&actionID); err != nil {
		t.Fatal(err)
	}
	path := "/api/core/recent-actions/" + strconv.FormatInt(actionID, 10) + "/rollback"
	execIntegritySQL(t, db,
		`INSERT INTO admin_host_preferences (admin_id, host_id, remark, sort, enabled) VALUES (1, 11, 'personal', 5, 0)`,
		`UPDATE service_composite_host_members SET options='{"pairs":[{"address":"alt.example"},{"address":"a.example"}]}' WHERE composite_id=9 AND host_id=11`,
		`DELETE FROM node_operations`)
	rec = sqliteJSONRequest(server, http.MethodPost, path, token, "")
	if rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "Auto Edge") {
		t.Fatalf("conflicting rollback status=%d body=%s", rec.Code, rec.Body.String())
	}
	sqliteAssertCount(t, db, `SELECT COUNT(*) FROM xray_config WHERE id=1 AND json_extract(data,'$.inbounds[0].port')=9443`, 1)
	sqliteAssertCount(t, db, `SELECT COUNT(*) FROM recent_actions WHERE id=? AND rollback_status='available'`, 1, actionID)
	sqliteAssertCount(t, db, `SELECT COUNT(*) FROM node_operations`, 0)

	execIntegritySQL(t, db, `UPDATE service_composite_host_members SET options='{"pairs":[{"address":"alt.example"}]}' WHERE composite_id=9 AND host_id=11`)
	rec = sqliteJSONRequest(server, http.MethodPost, path, token, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("rollback status=%d body=%s", rec.Code, rec.Body.String())
	}
	assertCompositeHostDependencies(t, server, "first")
	sqliteAssertCount(t, db, `SELECT COUNT(*) FROM recent_actions WHERE id=? AND rollback_status='undone'`, 1, actionID)
	sqliteAssertCount(t, db, `SELECT COUNT(*) FROM xray_config WHERE id=1 AND json_extract(data,'$.inbounds[0].port')=?`, 1, oldPorts)
	sqliteAssertCount(t, db, `SELECT COUNT(*) FROM admin_host_preferences WHERE admin_id=1 AND host_id=11 AND enabled=0 AND remark='personal' AND sort=5`, 1)
}
