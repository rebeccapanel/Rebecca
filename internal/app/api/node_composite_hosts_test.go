package api

import (
	"net/http"
	"strings"
	"testing"
)

func TestCompositeHostDependenciesProtectNodeOnlyInbound(t *testing.T) {
	server, token := newCompositeHostDependencyServer(t)
	// Only the node now supplies the inbound used by the second member.
	execIntegritySQL(t, server.db,
		`INSERT INTO nodes (id, name, address, port, api_port, status, xray_config_mode, xray_config)
			SELECT 42, 'edge', '192.0.2.1', 62050, 62051, 'connected', 'custom', data FROM xray_config WHERE id = 1`,
		`UPDATE xray_config SET data = json_remove(data, '$.inbounds[1]') WHERE id = 1`,
	)
	for _, tt := range []struct{ method, body string }{
		{http.MethodPut, `{"xray_config":{"inbounds":[]}}`},
		{http.MethodDelete, ""},
	} {
		rec := sqliteJSONRequest(server, tt.method, "/api/node/42", token, tt.body)
		if rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "Auto Edge") {
			t.Fatalf("%s status=%d body=%s", tt.method, rec.Code, rec.Body.String())
		}
		sqliteAssertCount(t, server.db, `SELECT COUNT(*) FROM nodes WHERE id = 42 AND name = 'edge' AND status = 'connected'
			AND xray_config_mode = 'custom' AND json_extract(xray_config, '$.inbounds[1].tag') = 'other-in'`, 1)
		sqliteAssertCount(t, server.db, `SELECT COUNT(*) FROM node_operations WHERE node_id = 42`, 0)
		assertCompositeHostDependencies(t, server, "first")
	}

	execIntegritySQL(t, server.db, `UPDATE xray_config SET data = (SELECT xray_config FROM nodes WHERE id = 42) WHERE id = 1`)
	rec := sqliteJSONRequest(server, http.MethodDelete, "/api/node/42", token, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("delete with shared inbound status=%d body=%s", rec.Code, rec.Body.String())
	}
	sqliteAssertCount(t, server.db, `SELECT COUNT(*) FROM nodes WHERE id = 42 AND status = 'deleted'`, 1)
	assertCompositeHostDependencies(t, server, "first")
}

func TestCompositeHostDependenciesRejectNodeSNIConflict(t *testing.T) {
	server, token := newCompositeHostDependencyServer(t)
	// A second definition of label-in would add an SNI to an address-only pair.
	const config = `{"inbounds":[{"tag":"label-in","protocol":"vless","port":443,
		"settings":{"clients":[],"decryption":"none"},
		"streamSettings":{"security":"tls","tlsSettings":{"serverName":"new.example"}}}]}`
	execIntegritySQL(t, server.db,
		`INSERT INTO nodes (id, name, address, port, api_port, status, xray_config_mode, xray_config)
			VALUES (42, 'existing', '192.0.2.1', 62050, 62051, 'connected', 'default', '`+config+`')`,
	)
	for _, tt := range []struct{ method, path, body string }{
		{http.MethodPost, "/api/node", `{"name":"new","address":"192.0.2.2","xray_config_mode":"custom","xray_config":` + config + `}`},
		{http.MethodPut, "/api/node/42", `{"xray_config_mode":"custom"}`},
	} {
		rec := sqliteJSONRequest(server, tt.method, tt.path, token, tt.body)
		if rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "Auto Edge") {
			t.Fatalf("%s status=%d body=%s", tt.method, rec.Code, rec.Body.String())
		}
		sqliteAssertCount(t, server.db, `SELECT COUNT(*) FROM nodes WHERE name = 'new' OR xray_config_mode = 'custom'`, 0)
		sqliteAssertCount(t, server.db, `SELECT COUNT(*) FROM node_operations`, 0)
		assertCompositeHostDependencies(t, server, "first")
	}
}
