package api

import (
	"net/http"
	"strings"
	"testing"
)

func TestMyAccountNodesReadsNodeNames(t *testing.T) {
	server, token := newLabelsMigratedServer(t)
	for _, statement := range []string{
		`INSERT INTO users (id, username, admin_id) VALUES (1, 'u', (SELECT id FROM admins WHERE username = 'root'))`,
		`INSERT INTO nodes (id, name, address, port, api_port) VALUES (7, 'berlin', '10.0.0.7', 62050, 62051)`,
		`INSERT INTO node_user_usages (created_at, user_id, node_id, used_traffic) VALUES ('2026-01-01 00:00:00', 1, 7, 5)`,
		`INSERT INTO node_user_usages (created_at, user_id, node_id, used_traffic) VALUES ('2026-01-01 00:00:00', 1, NULL, 3)`,
	} {
		if _, err := server.db.Exec(statement); err != nil {
			t.Fatal(err)
		}
	}
	rec := sqliteJSONRequest(server, http.MethodGet, "/api/myaccount/nodes", token, "")
	body := rec.Body.String()
	if rec.Code != http.StatusOK || !strings.Contains(body, `"node_id":7,"node_name":"berlin","used_traffic":5`) || !strings.Contains(body, `"node_id":null,"node_name":"Master","used_traffic":3`) {
		t.Fatalf("status=%d body=%s", rec.Code, body)
	}
}
