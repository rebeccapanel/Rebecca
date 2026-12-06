//go:build cgo

package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/rebeccapanel/rebecca/internal/app/nodecontroller"
)

func TestNodeSessionEventTracksSessionsWithoutRuntimeUserOps(t *testing.T) {
	server := newMigratedAPIServer(t)
	db := server.db
	if _, err := db.Exec(`INSERT INTO auth_secrets(id, admin_secret_key, subscription_secret_key) VALUES (1, 'admin-secret', 'sub-secret')
ON CONFLICT(id) DO UPDATE SET admin_secret_key = excluded.admin_secret_key`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO nodes (id, name, address, port, api_port, status, certificate) VALUES
(7, 'node-7', '127.0.0.1', 62050, 62051, 'connected', 'node-cert'),
(8, 'node-8', '127.0.0.1', 62050, 62051, 'connected', 'other-cert')`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO services (id, name) VALUES (7, 'pool-service')`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO users (id, username, status, service_id, ip_limit) VALUES (42, 'pool-user', 'active', 7, 2)`); err != nil {
		t.Fatal(err)
	}

	token := nodecontroller.NodeSessionEventToken("admin-secret", 7, "node-cert")
	postNodeSessionEvent(t, server, token, `{"node_id":7,"user_id":42,"protocol":"wg","inbound_tag":"wg-main","session_id":"wg:one","assigned_ip":"10.70.0.2","client_ip":"198.51.100.10","event":"start"}`)
	assertDBInt64(t, db, `SELECT COUNT(*) FROM vpn_user_sessions WHERE user_id = 42 AND ended_at IS NULL`, 1)
	assertDBInt64(t, db, `SELECT COUNT(*) FROM node_operations WHERE user_id = 42 AND operation_type = 'disable_user'`, 0)
	assertDBString(t, db, `SELECT client_ip FROM vpn_user_sessions WHERE session_id = 'wg:one'`, "198.51.100.10")

	postNodeSessionEvent(t, server, token, `{"node_id":7,"user_id":42,"protocol":"ov","inbound_tag":"ov-main","session_id":"ov:two","assigned_ip":"10.66.0.2","client_ip":"198.51.100.10","event":"start"}`)
	assertDBInt64(t, db, `SELECT COUNT(*) FROM vpn_user_sessions WHERE user_id = 42 AND ended_at IS NULL`, 2)
	assertDBInt64(t, db, `SELECT COUNT(*) FROM node_operations WHERE user_id = 42 AND operation_type = 'disable_user'`, 0)

	postNodeSessionEvent(t, server, token, `{"node_id":7,"user_id":42,"protocol":"l2tp","inbound_tag":"l2tp-main","session_id":"l2tp:three","assigned_ip":"10.67.0.2","event":"start"}`)
	assertDBInt64(t, db, `SELECT COUNT(*) FROM vpn_user_sessions WHERE user_id = 42 AND ended_at IS NULL`, 3)
	assertDBInt64(t, db, `SELECT COUNT(*) FROM node_operations WHERE user_id = 42 AND operation_type IN ('disable_user', 'enable_user')`, 0)

	otherToken := nodecontroller.NodeSessionEventToken("admin-secret", 8, "other-cert")
	rec := requestNodeSessionEvent(t, server, otherToken, `{"node_id":8,"user_id":42,"protocol":"wg","inbound_tag":"wg-other","session_id":"wg:other","assigned_ip":"10.70.0.4","client_ip":"198.51.100.11","event":"start"}`)
	if rec.Code != http.StatusConflict {
		t.Fatalf("cross-node session status = %d body=%s", rec.Code, rec.Body.String())
	}
	assertDBInt64(t, db, `SELECT COUNT(*) FROM vpn_user_sessions WHERE user_id = 42 AND ended_at IS NULL`, 3)

	postNodeSessionEvent(t, server, token, `{"node_id":7,"user_id":42,"protocol":"wg","session_id":"wg:one","event":"stop"}`)
	assertDBInt64(t, db, `SELECT COUNT(*) FROM vpn_user_sessions WHERE user_id = 42 AND ended_at IS NULL`, 2)
	assertDBInt64(t, db, `SELECT COUNT(*) FROM node_operations WHERE user_id = 42 AND operation_type IN ('disable_user', 'enable_user')`, 0)

	postNodeSessionEvent(t, server, token, `{"node_id":7,"user_id":42,"protocol":"l2tp","session_id":"l2tp:three","event":"stop"}`)
	assertDBInt64(t, db, `SELECT COUNT(*) FROM vpn_user_sessions WHERE user_id = 42 AND ended_at IS NULL`, 1)
	assertDBInt64(t, db, `SELECT COUNT(*) FROM node_operations WHERE user_id = 42 AND operation_type IN ('disable_user', 'enable_user')`, 0)

	postNodeSessionEvent(t, server, token, `{"node_id":7,"user_id":42,"protocol":"ov","session_id":"ov:two","event":"stop"}`)
	assertDBInt64(t, db, `SELECT COUNT(*) FROM vpn_user_sessions WHERE user_id = 42 AND ended_at IS NULL`, 0)
	assertDBInt64(t, db, `SELECT COUNT(*) FROM node_operations WHERE user_id = 42 AND operation_type IN ('disable_user', 'enable_user')`, 0)
}

func TestNodeReadyQueuesFullSync(t *testing.T) {
	server, db := testAdminServer(t)
	if _, err := db.Exec(`INSERT INTO nodes (id, name, status, certificate) VALUES (7, 'node-7', 'connected', 'node-cert')`); err != nil {
		t.Fatal(err)
	}
	token := nodecontroller.NodeSessionEventToken("admin-secret", 7, "node-cert")
	postNodeSessionEvent(t, server, token, `{"node_id":7,"event":"ready"}`)
	assertDBInt64(t, db, `SELECT COUNT(*) FROM node_operations WHERE node_id = 7 AND operation_type = 'sync_config' AND status = 'pending'`, 1)
}

func postNodeSessionEvent(t *testing.T, server *Server, token string, body string) *httptest.ResponseRecorder {
	t.Helper()
	rec := requestNodeSessionEvent(t, server, token, body)
	if rec.Code != http.StatusOK {
		t.Fatalf("session event status = %d body=%s", rec.Code, rec.Body.String())
	}
	return rec
}

func requestNodeSessionEvent(t *testing.T, server *Server, token string, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/internal/node/session-event", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	server.Handler().ServeHTTP(rec, req)
	return rec
}
