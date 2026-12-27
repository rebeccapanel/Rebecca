package api

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"testing"

	adminapp "github.com/rebeccapanel/rebecca/internal/app/admin"
)

func TestHostsCRUDOnMigratedSQLite(t *testing.T) {
	testDir := t.TempDir()
	dbPath := filepath.Join(testDir, "hosts.sqlite3")
	server, err := New(Config{
		Database:                    "sqlite:///" + filepath.ToSlash(dbPath),
		CertificateBase:             filepath.Join(testDir, "certificates"),
		ExternalAppsBase:            filepath.Join(testDir, "apps"),
		JWTAccessTokenExpireMinutes: 1440,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = server.db.Close() })
	hash, err := adminapp.HashPassword("pass123")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := server.db.Exec(`INSERT INTO admins (username, hashed_password, role, permissions, status) VALUES (?, ?, ?, ?, ?)`, "root", hash, "full_access", "{}", "active"); err != nil {
		t.Fatal(err)
	}

	token := sqliteAdminToken(t, server)
	if _, err := server.db.Exec(`INSERT INTO inbounds (tag) VALUES (?)`, "sqlite-in"); err != nil {
		t.Fatal(err)
	}
	if _, err := server.db.Exec(`INSERT INTO services (name) VALUES (?)`, "sqlite-service"); err != nil {
		t.Fatal(err)
	}
	serviceID := sqliteLastID(t, server.db)

	payload := `{"sqlite-in":[{"remark":"one","address":"one.example.com","port":443,"security":"inbound_default","is_disabled":false,"client_settings":{"tlsSettings":{"echConfigList":"cloudflare-ech.com+udp://1.1.1.1"}}}]}`
	rec := sqliteJSONRequest(server, http.MethodPut, "/api/hosts", token, payload)
	if rec.Code != http.StatusOK {
		t.Fatalf("add host status=%d body=%s", rec.Code, rec.Body.String())
	}
	hostID := sqliteHostID(t, server.db, "one")
	var clientSettings string
	if err := server.db.QueryRow(`SELECT client_settings FROM hosts WHERE id = ?`, hostID).Scan(&clientSettings); err != nil || !bytes.Contains([]byte(clientSettings), []byte("cloudflare-ech.com")) {
		t.Fatalf("client settings not inserted: %q err=%v", clientSettings, err)
	}
	if _, err := server.db.Exec(`INSERT INTO service_hosts (service_id, host_id, sort) VALUES (?, ?, 0)`, serviceID, hostID); err != nil {
		t.Fatal(err)
	}

	payload = `{"sqlite-in":[{"id":` + strconv.FormatInt(hostID, 10) + `,"remark":"two","address":"two.example.com","port":8443,"security":"none","is_disabled":false,"client_settings":{"sockopt":{"tcpFastOpen":false}}}]}`
	rec = sqliteJSONRequest(server, http.MethodPut, "/api/hosts", token, payload)
	if rec.Code != http.StatusOK {
		t.Fatalf("edit host status=%d body=%s", rec.Code, rec.Body.String())
	}
	sqliteAssertCount(t, server.db, `SELECT COUNT(*) FROM service_hosts WHERE service_id = ? AND host_id = ?`, 1, serviceID, hostID)
	sqliteAssertCount(t, server.db, `SELECT COUNT(*) FROM node_operations WHERE operation_type = 'sync_config'`, 0)
	var updated map[string][]hostResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &updated); err != nil {
		t.Fatal(err)
	}
	if value, ok := updated["sqlite-in"][0].ClientSettings["sockopt"].(map[string]any); !ok || value["tcpFastOpen"] != false {
		t.Fatalf("client settings not returned: %#v", updated)
	}
	invalid := `{"sqlite-in":[{"id":` + strconv.FormatInt(hostID, 10) + `,"remark":"invalid","address":"two.example.com","client_settings":{"tlsSettings":{"echServerKeys":"secret"}}}]}`
	rec = sqliteJSONRequest(server, http.MethodPut, "/api/hosts", token, invalid)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid client setting accepted: status=%d body=%s", rec.Code, rec.Body.String())
	}
	sqliteAssertCount(t, server.db, `SELECT COUNT(*) FROM hosts WHERE id = ? AND remark = 'two'`, 1, hostID)

	payload = `{"sqlite-in":[{"id":` + strconv.FormatInt(hostID, 10) + `,"remark":"two","address":"two.example.com","port":8443,"security":"none","is_disabled":true,"client_settings":{"sockopt":{"tcpFastOpen":false}}}]}`
	rec = sqliteJSONRequest(server, http.MethodPut, "/api/hosts", token, payload)
	if rec.Code != http.StatusOK {
		t.Fatalf("disable host status=%d body=%s", rec.Code, rec.Body.String())
	}
	sqliteAssertCount(t, server.db, `SELECT COUNT(*) FROM service_hosts WHERE service_id = ? AND host_id = ?`, 1, serviceID, hostID)
	sqliteAssertCount(t, server.db, `SELECT COUNT(*) FROM node_operations WHERE operation_type = 'sync_config'`, 1)

	rec = sqliteJSONRequest(server, http.MethodPut, "/api/hosts/"+strconv.FormatInt(hostID, 10)+"/status", token, `{"is_disabled":false}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("enable host status=%d body=%s", rec.Code, rec.Body.String())
	}
	sqliteAssertCount(t, server.db, `SELECT COUNT(*) FROM service_hosts WHERE service_id = ? AND host_id = ?`, 1, serviceID, hostID)
	sqliteAssertCount(t, server.db, `SELECT COUNT(*) FROM node_operations WHERE operation_type = 'sync_config'`, 2)
	var enabled hostResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &enabled); err != nil || enabled.ClientSettings["sockopt"] == nil {
		t.Fatalf("status update lost client settings: %#v err=%v", enabled, err)
	}

	payload = `{"sqlite-in":[]}`
	rec = sqliteJSONRequest(server, http.MethodPut, "/api/hosts", token, payload)
	if rec.Code != http.StatusOK {
		t.Fatalf("delete host status=%d body=%s", rec.Code, rec.Body.String())
	}
	sqliteAssertCount(t, server.db, `SELECT COUNT(*) FROM hosts WHERE id = ?`, 0, hostID)
	sqliteAssertCount(t, server.db, `SELECT COUNT(*) FROM service_hosts WHERE service_id = ? AND host_id = ?`, 0, serviceID, hostID)
	sqliteAssertCount(t, server.db, `SELECT COUNT(*) FROM node_operations WHERE operation_type = 'sync_config'`, 3)
}

func TestHostsMoveUsesConfigInboundMissingFromRegistry(t *testing.T) {
	testDir := t.TempDir()
	dbPath := filepath.Join(testDir, "hosts-move.sqlite3")
	server, err := New(Config{
		Database:                    "sqlite:///" + filepath.ToSlash(dbPath),
		CertificateBase:             filepath.Join(testDir, "certificates"),
		ExternalAppsBase:            filepath.Join(testDir, "apps"),
		JWTAccessTokenExpireMinutes: 1440,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = server.db.Close() })
	hash, err := adminapp.HashPassword("pass123")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := server.db.Exec(`INSERT INTO admins (username, hashed_password, role, permissions, status) VALUES (?, ?, ?, ?, ?)`, "root", hash, "full_access", "{}", "active"); err != nil {
		t.Fatal(err)
	}
	if _, err := server.db.Exec(`INSERT INTO xray_config (id, data) VALUES (1, ?) ON CONFLICT(id) DO UPDATE SET data = excluded.data`,
		`{"inbounds":[
			{"tag":"old-in","protocol":"vless","port":443,"settings":{"clients":[],"decryption":"none"}},
			{"tag":"fresh-in","protocol":"vless","port":8443,"settings":{"clients":[],"decryption":"none"}}
		],"outbounds":[{"tag":"DIRECT","protocol":"freedom"}]}`); err != nil {
		t.Fatal(err)
	}
	if _, err := server.db.Exec(`INSERT INTO inbounds (tag) VALUES ('old-in')`); err != nil {
		t.Fatal(err)
	}
	if _, err := server.db.Exec(`INSERT INTO hosts (id, inbound_tag, remark, address) VALUES (100, 'old-in', 'edge', 'edge.example.com')`); err != nil {
		t.Fatal(err)
	}

	token := sqliteAdminToken(t, server)
	rec := sqliteJSONRequest(server, http.MethodPut, "/api/hosts", token,
		`{"old-in":[],"fresh-in":[{"id":100,"remark":"edge","address":"edge.example.com","security":"inbound_default","is_disabled":false}]}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("move host status=%d body=%s", rec.Code, rec.Body.String())
	}
	sqliteAssertCount(t, server.db, `SELECT COUNT(*) FROM hosts WHERE id = 100 AND inbound_tag = 'fresh-in'`, 1)
}

func itoa(value int64) string {
	return strconv.FormatInt(value, 10)
}

func sqliteAdminToken(t *testing.T, server *Server) string {
	t.Helper()
	rec := sqliteJSONRequest(server, http.MethodPost, "/api/admin/token", "", `{"username":"root","password":"pass123"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("login status=%d body=%s", rec.Code, rec.Body.String())
	}
	var body struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	return "Bearer " + body.AccessToken
}

func sqliteJSONRequest(server *Server, method string, path string, token string, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", token)
	}
	rec := httptest.NewRecorder()
	server.Handler().ServeHTTP(rec, req)
	return rec
}

func sqliteHostID(t *testing.T, db *sql.DB, remark string) int64 {
	t.Helper()
	var id int64
	if err := db.QueryRow(`SELECT id FROM hosts WHERE remark = ?`, remark).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func sqliteLastID(t *testing.T, db *sql.DB) int64 {
	t.Helper()
	var id int64
	if err := db.QueryRow(`SELECT last_insert_rowid()`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func sqliteAssertCount(t *testing.T, db *sql.DB, query string, want int64, args ...any) {
	t.Helper()
	var got int64
	if err := db.QueryRow(query, args...).Scan(&got); err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("%s = %d, want %d", query, got, want)
	}
}
