package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/rebeccapanel/rebecca/internal/app/compositehost"
	"github.com/rebeccapanel/rebecca/internal/app/nodecontroller"
)

func compositeServiceRequest(t *testing.T, server *Server, token, method, path, body string, want int) serviceDetailResponse {
	t.Helper()
	rec := sqliteJSONRequest(server, method, path, token, body)
	if rec.Code != want {
		t.Fatalf("%s %s: got %d, want %d: %s", method, path, rec.Code, want, rec.Body.String())
	}
	var detail serviceDetailResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &detail); err != nil {
		t.Fatal(err)
	}
	if detail.CompositeHosts == nil {
		t.Fatalf("missing composite_hosts: %s", rec.Body.String())
	}
	return detail
}

func TestServiceCompositeHostLifecycle(t *testing.T) {
	server, token := newCompositeHostDependencyServer(t)
	execIntegritySQL(t, server.db,
		`INSERT INTO hosts(id,remark,address,inbound_tag,security,sni,sni_options,is_disabled) VALUES (13,'third','c.example','other-in','tls','a.test','["b.test"]',1)`)
	const root = "/api/v2/services"
	created := compositeServiceRequest(t, server, token, http.MethodPost, root, `{
        "name":"Combo","hosts":[{"host_id":11},{"host_id":12},{"host_id":13}],
        "composite_hosts":[
            {"name":"Auto","strategy":"leastLoad","fallback_host_id":13,
             "members":[{"host_id":13,"mode":"product","addresses":["c.example"],"snis":["b.test","a.test"]},
                        {"host_id":11,"mode":"pairs","pairs":[{"address":"alt.example"}]}]},
            {"name":"Alternate","strategy":"random","show_members_in_xray":true,"other_clients":"omit",
             "members":[{"host_id":11,"mode":"inherit"},{"host_id":12,"mode":"inherit"}]}
        ]}`, http.StatusCreated)
	groups := *created.CompositeHosts
	if len(groups) != 2 || groups[0].ID == nil || groups[1].ID == nil || groups[0].Name != "Auto" ||
		*groups[0].FallbackHostID != 13 || *groups[0].Monitoring.Sampling != 3 || groups[0].OtherClients != "expand" ||
		!slices.Equal(groups[0].Members[0].SNIs, []string{"b.test", "a.test"}) || !groups[1].ShowMembersInXray || groups[1].OtherClients != "omit" {
		t.Fatalf("unexpected generated groups: %+v", groups)
	}
	path := root + "/" + itoa(created.ID)
	for _, body := range []string{`{"description":"legacy client"}`, `{"hosts":[{"host_id":13},{"host_id":12},{"host_id":11}]}`} {
		updated := compositeServiceRequest(t, server, token, http.MethodPut, path, body, http.StatusOK)
		if !reflect.DeepEqual(*updated.CompositeHosts, groups) {
			t.Fatalf("legacy update changed groups: %s", body)
		}
	}
	db := server.db
	repo := nodecontroller.NewRepository(db, "sqlite")
	before, err := repo.ServiceAllowedTags(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	replacement := `{"composite_hosts":[{"id":` + itoa(*groups[1].ID) + `,"name":"Renamed","strategy":"roundRobin",
        "members":[{"host_id":12,"mode":"inherit"},{"host_id":11,"mode":"inherit"}]}]}`
	updated := compositeServiceRequest(t, server, token, http.MethodPut, path, replacement, http.StatusOK)
	kept := *updated.CompositeHosts
	if len(kept) != 1 || *kept[0].ID != *groups[1].ID || kept[0].Name != "Renamed" || kept[0].Members[0].HostID != 12 {
		t.Fatalf("unexpected replacement: %+v", kept)
	}
	after, err := repo.ServiceAllowedTags(t.Context())
	if err != nil || !reflect.DeepEqual(after, before) {
		t.Fatalf("node access changed: %v -> %v, %v", before, after, err)
	}
	sqliteAssertCount(t, db, `SELECT COUNT(*) FROM node_operations WHERE operation_type = 'sync_config'`, 0)
	detail := compositeServiceRequest(t, server, token, http.MethodGet, path, "", http.StatusOK)
	if !reflect.DeepEqual(detail, updated) {
		t.Fatal("read after replacement differs from PUT response")
	}
	cleared := compositeServiceRequest(t, server, token, http.MethodPut, path, `{"hosts":[{"host_id":11}],"composite_hosts":[]}`, http.StatusOK)
	if len(*cleared.CompositeHosts) != 0 || !slices.Equal(cleared.HostIDs, []int64{11}) {
		t.Fatalf("clear: %+v", cleared)
	}
	sqliteAssertCount(t, db, `SELECT COUNT(*) FROM service_composite_host_members WHERE composite_id IN (?,?)`, 0, *groups[0].ID, *groups[1].ID)
	assertCompositeHostDependencies(t, server, "first")
}

func TestServiceCompositeHostWritesAreAtomic(t *testing.T) {
	server, token := newCompositeHostDependencyServer(t)
	const path = "/api/v2/services/7"
	for _, tc := range []struct {
		name, body string
		status     int
	}{
		{"legacy removal", `{"name":"lost","hosts":[{"host_id":12}]}`, 409},
		{"null replacement", `{"composite_hosts":null}`, 400},
		{"invalid host", `{"name":"lost","hosts":[{"host_id":11}],"composite_hosts":[{"name":"Bad","strategy":"leastPing","members":[{"host_id":11,"mode":"inherit"},{"host_id":12,"mode":"inherit"}]}]}`, 400},
		{"foreign group", `{"composite_hosts":[{"id":10,"name":"Bad","strategy":"random","members":[{"host_id":11,"mode":"inherit"},{"host_id":12,"mode":"inherit"}]}]}`, 400},
		{"unknown address", `{"composite_hosts":[{"name":"Bad","strategy":"random","members":[{"host_id":11,"mode":"pairs","pairs":[{"address":"other.example"}]},{"host_id":12,"mode":"inherit"}]}]}`, 400},
		{"raw fallback tag", `{"composite_hosts":[{"name":"Bad","strategy":"random","fallbackTag":"direct","members":[{"host_id":11,"mode":"inherit"},{"host_id":12,"mode":"inherit"}]}]}`, 400},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := sqliteJSONRequest(server, http.MethodPut, path, token, tc.body)
			if rec.Code != tc.status || (tc.status == 409 && !strings.Contains(rec.Body.String(), "Auto Edge")) {
				t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
			}
			assertCompositeHostDependencies(t, server, "first")
			sqliteAssertCount(t, server.db, `SELECT COUNT(*) FROM services WHERE id=7 AND name='team'`, 1)
			sqliteAssertCount(t, server.db, `SELECT COUNT(*) FROM node_operations WHERE operation_type = 'sync_config'`, 0)
		})
	}
	rec := sqliteJSONRequest(server, http.MethodPost, "/api/v2/services", token, `{"name":"Should roll back","hosts":[{"host_id":11}],
        "composite_hosts":[{"name":"Invalid","strategy":"random","members":[{"host_id":11,"mode":"inherit"},{"host_id":12,"mode":"inherit"}]}]}`)
	if rec.Code != 400 {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	sqliteAssertCount(t, server.db, `SELECT COUNT(*) FROM services WHERE name='Should roll back'`, 0)
	// Fail after the old members have been deleted, to check rollback of the
	// service update and the normalized group replacement together.
	execIntegritySQL(t, server.db, `CREATE TRIGGER fail_member BEFORE INSERT ON service_composite_host_members
        BEGIN SELECT RAISE(ABORT,'member write failed'); END`)
	rec = sqliteJSONRequest(server, http.MethodPut, path, token, `{"name":"lost","composite_hosts":[{"id":9,"name":"New","strategy":"random",
        "members":[{"host_id":11,"mode":"inherit"},{"host_id":12,"mode":"inherit"}]}]}`)
	if rec.Code != 500 || !strings.Contains(rec.Body.String(), "member write failed") {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	assertCompositeHostDependencies(t, server, "first")
	sqliteAssertCount(t, server.db, `SELECT COUNT(*) FROM services WHERE id=7 AND name='team'`, 1)
}

func TestServiceCompositeHostPermissionsAndDeletion(t *testing.T) {
	server, owner := newCompositeHostDependencyServer(t)
	db := server.db
	execIntegritySQL(t, db, `INSERT INTO admins (id, username, hashed_password, role, permissions, status)
		SELECT 2, 'seller', hashed_password, 'standard', '{}', 'active' FROM admins WHERE id=1`)
	rec := sqliteJSONRequest(server, http.MethodPost, "/api/admin/token", "", `{"username":"seller","password":"pass123"}`)
	var login struct {
		Token string `json:"access_token"`
	}
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &login) != nil || login.Token == "" {
		t.Fatalf("seller login status=%d", rec.Code)
	}
	token := "Bearer " + login.Token
	const path = "/api/v2/services/7"
	rec = sqliteJSONRequest(server, http.MethodGet, path, token, "")
	if rec.Code != http.StatusForbidden || strings.Contains(rec.Body.String(), "Auto Edge") {
		t.Fatalf("unassigned service: %d %s", rec.Code, rec.Body.String())
	}
	execIntegritySQL(t, db, `INSERT INTO service_admins (service_id,admin_id) VALUES (7,2)`)
	rec = sqliteJSONRequest(server, http.MethodGet, path, token, "")
	if rec.Code != 200 || strings.Contains(rec.Body.String(), "composite_hosts") {
		t.Fatalf("seller detail: %d %s", rec.Code, rec.Body.String())
	}
	execIntegritySQL(t, db, `UPDATE admins SET permissions='{"sections":{"hosts":true}}' WHERE id=2`)
	detail := compositeServiceRequest(t, server, token, http.MethodGet, path, "", http.StatusOK)
	if len(*detail.CompositeHosts) != 1 || (*detail.CompositeHosts)[0].Name != "Auto Edge" {
		t.Fatal("assigned admin with Hosts permission should see the group")
	}
	rec = sqliteJSONRequest(server, http.MethodPut, "/api/hosts", token, `{"label-in":[]}`)
	if rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "Auto Edge") {
		t.Fatalf("assigned host editor should see the conflict: %d %s", rec.Code, rec.Body.String())
	}
	rec = sqliteJSONRequest(server, http.MethodPut, path, token, `{"composite_hosts":[]}`)
	if rec.Code != 403 {
		t.Fatalf("seller replaced groups: %d %s", rec.Code, rec.Body.String())
	}
	assertCompositeHostDependencies(t, server, "first")
	execIntegritySQL(t, db, `DELETE FROM service_admins WHERE service_id=7 AND admin_id=2`)
	rec = sqliteJSONRequest(server, http.MethodGet, path, token, "")
	if rec.Code != http.StatusForbidden || strings.Contains(rec.Body.String(), "Auto Edge") {
		t.Fatalf("Hosts permission granted access to an unassigned service: %d %s", rec.Code, rec.Body.String())
	}
	rec = sqliteJSONRequest(server, http.MethodPut, "/api/hosts", token, `{"label-in":[]}`)
	if rec.Code != http.StatusConflict || strings.Contains(rec.Body.String(), "Auto Edge") || strings.Contains(rec.Body.String(), "service 7") {
		t.Fatalf("host edit disclosed another service's group: %d %s", rec.Code, rec.Body.String())
	}
	assertCompositeHostDependencies(t, server, "first")
	execIntegritySQL(t, db, `INSERT INTO service_admins (service_id,admin_id) VALUES (7,2)`)
	rec = sqliteJSONRequest(server, http.MethodDelete, path, owner, `{"mode":"delete_users","unlink_admins":true}`)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("delete: %d %s", rec.Code, rec.Body.String())
	}
	sqliteAssertCount(t, db, `SELECT COUNT(*) FROM service_composite_host_members WHERE composite_id=9`, 0)
	sqliteAssertCount(t, db, `SELECT COUNT(*) FROM service_composite_hosts WHERE service_id=7`, 0)
}

func TestServiceCompositeHostTransferRollsBackOnQueueFailure(t *testing.T) {
	server, token := newCompositeHostDependencyServer(t)
	db := server.db
	const root = "/api/v2/services"
	target := compositeServiceRequest(t, server, token, http.MethodPost, root,
		`{"name":"Legacy","hosts":[{"host_id":11},{"host_id":12}]}`, http.StatusCreated)
	if len(*target.CompositeHosts) != 0 {
		t.Fatal("a legacy service creation must start without groups")
	}
	id := itoa(target.ID)
	target = compositeServiceRequest(t, server, token, http.MethodPut, root+"/"+id,
		`{"composite_hosts":[{"name":"Target","strategy":"random","members":[{"host_id":12,"mode":"inherit"},{"host_id":11,"mode":"inherit"}]}]}`, http.StatusOK)
	execIntegritySQL(t, db,
		`INSERT INTO users (id, username, admin_id, status, service_id) VALUES (23, 'transferred', 1, 'active', 7)`,
		`CREATE TRIGGER fail_transfer BEFORE INSERT ON node_operations WHEN NEW.operation_type='update_user'
			BEGIN SELECT RAISE(ABORT,'transfer queue failed'); END`)
	body := `{"mode":"transfer_users","target_service_id":` + id + `}`
	rec := sqliteJSONRequest(server, http.MethodDelete, root+"/7", token, body)
	if rec.Code != http.StatusInternalServerError || !strings.Contains(rec.Body.String(), "transfer queue failed") {
		t.Fatalf("failed transfer status=%d body=%s", rec.Code, rec.Body.String())
	}
	assertCompositeHostDependencies(t, server, "first")
	sqliteAssertCount(t, db, `SELECT COUNT(*) FROM users WHERE id=23 AND service_id=7`, 1)
	sqliteAssertCount(t, db, `SELECT COUNT(*) FROM node_operations WHERE user_id=23`, 0)

	execIntegritySQL(t, db, `DROP TRIGGER fail_transfer`)
	rec = sqliteJSONRequest(server, http.MethodDelete, root+"/7", token, body)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("transfer status=%d body=%s", rec.Code, rec.Body.String())
	}
	sqliteAssertCount(t, db, `SELECT COUNT(*) FROM users WHERE id=23 AND service_id=?`, 1, target.ID)
	sqliteAssertCount(t, db, `SELECT COUNT(*) FROM node_operations WHERE user_id=23 AND operation_type='update_user'`, 1)
	sqliteAssertCount(t, db, `SELECT COUNT(*) FROM service_composite_host_members WHERE composite_id=9`, 0)
	sqliteAssertCount(t, db, `SELECT COUNT(*) FROM service_composite_hosts WHERE service_id=7`, 0)
	after := compositeServiceRequest(t, server, token, http.MethodGet, root+"/"+id, "", http.StatusOK)
	if !reflect.DeepEqual(target.CompositeHosts, after.CompositeHosts) {
		t.Fatal("transferring users changed the target service's groups")
	}
}

func TestServiceCompositeHostUsesEffectivePorts(t *testing.T) {
	server, token := newCompositeHostDependencyServer(t)
	db := server.db
	var ports []string
	for i := range compositehost.MaxOutbounds {
		ports = append(ports, itoa(int64(8000+i)))
	}
	if _, err := db.Exec(`UPDATE xray_config SET data=json_set(data,'$.inbounds[0].port',?) WHERE id=1`, strings.Join(ports, ",")); err != nil {
		t.Fatal(err)
	}
	execIntegritySQL(t, db,
		`INSERT INTO haproxy_configs (id,name,enabled,settings,created_at,updated_at)
		 VALUES (1,'test',1,'{}',CURRENT_TIMESTAMP,CURRENT_TIMESTAMP)`,
		`INSERT INTO haproxy_targets (config_id,node_id,listeners) VALUES (1,1,
		 '[{"listen_port":443,"routes":[{"source":"xray","inbound_tag":"label-in"}]}]')`)
	// One public port replaces the list. Removing it would leave 32+1 routes.
	compositeServiceRequest(t, server, token, http.MethodPut, "/api/v2/services/7",
		`{"hosts":[{"host_id":12},{"host_id":11}]}`, http.StatusOK)
	repo := server.haproxyRepository()
	if _, err := repo.DeleteHAProxyConfig(t.Context(), 1); !errors.Is(err, compositehost.ErrInvalid) || !strings.Contains(err.Error(), "Auto Edge") {
		t.Fatalf("expected a conflict on removing the public port, got %v", err)
	}
	sqliteAssertCount(t, db, `SELECT COUNT(*) FROM haproxy_targets WHERE config_id = 1`, 1)
	execIntegritySQL(t, db, `UPDATE hosts SET port=8443 WHERE id=11`)
	if _, err := repo.DeleteHAProxyConfig(t.Context(), 1); err != nil {
		t.Fatalf("explicit host port should still limit the member to one port: %v", err)
	}
}
