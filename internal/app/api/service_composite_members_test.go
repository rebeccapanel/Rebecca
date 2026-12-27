package api

import (
	"net/http"
	"strings"
	"testing"
)

func TestServiceCompositeHostRejectsIneligibleMembers(t *testing.T) {
	server, token := newCompositeHostDependencyServer(t)
	execIntegritySQL(t, server.db,
		`UPDATE xray_config SET data=json_insert(data,
			'$.inbounds[#]',json('{"tag":"info","protocol":"vless","port":9443}'),
			'$.inbounds[#]',json('{"tag":"vpn-in","protocol":"masque","port":4443}')) WHERE id=1`,
		`INSERT INTO inbounds (tag) VALUES ('info'), ('vpn-in')`,
		`INSERT INTO hosts (id, remark, address, inbound_tag) VALUES
			(13,'status','status.example','info'), (14,'vpn','vpn.example','vpn-in')`)

	const root = "/api/v2/services"
	const hosts = `"hosts":[{"host_id":11},{"host_id":12},{"host_id":13},{"host_id":14}]`
	// Both hosts can still be assigned alongside an existing group.
	compositeServiceRequest(t, server, token, http.MethodPut, root+"/7", "{"+hosts+"}", http.StatusOK)
	for _, tt := range []struct{ id, reason string }{{"13", "info"}, {"14", "masque"}} {
		t.Run(tt.reason, func(t *testing.T) {
			group := `"name":"Invalid","strategy":"random","members":[{"host_id":11,"mode":"inherit"},{"host_id":` + tt.id + `,"mode":"inherit"}]`
			for _, request := range []struct{ method, path, body string }{
				{http.MethodPost, root, `{"name":"Rejected",` + hosts + `,"composite_hosts":[{` + group + `}]}`},
				{http.MethodPut, root + "/7", `{"composite_hosts":[{"id":9,` + group + `}]}`},
			} {
				rec := sqliteJSONRequest(server, request.method, request.path, token, request.body)
				if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), tt.reason) {
					t.Fatalf("%s: status=%d body=%s", request.method, rec.Code, rec.Body.String())
				}
			}
			sqliteAssertCount(t, server.db, `SELECT COUNT(*) FROM services WHERE name='Rejected'`, 0)
			assertCompositeHostDependencies(t, server, "first")
		})
	}
}
