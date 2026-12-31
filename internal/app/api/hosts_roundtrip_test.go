package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	adminapp "github.com/rebeccapanel/rebecca/internal/app/admin"
)

func TestHostsRoundTripWithManyInboundsAndStoredRealityOverrides(t *testing.T) {
	server, db := testAdminServer(t)
	server.recentActionsEnabled = true
	insertMasterAPIAdmin(t, db, 1, "owner", "pass123", adminapp.RoleFullAccess, adminapp.StatusActive)
	token := adminBearerToken(t, server, "owner", "pass123")

	inbounds := []string{`{"tag":"reality","protocol":"vless","port":443,"settings":{"decryption":"none"},"streamSettings":{"network":"tcp","security":"reality","realitySettings":{"serverNames":["example.org"],"shortIds":["1234"],"password":"AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"}}}`}
	for i := range 20 {
		inbounds = append(inbounds, fmt.Sprintf(`{"tag":"inbound-with-a-fairly-long-tag-%02d","protocol":"vmess","port":%d,"settings":{},"streamSettings":{"network":"ws"}}`, i, 1000+i))
	}
	insertRawMasterXrayConfig(t, db, inboundConfig(inbounds...))

	request := func(method, body string, code int) string {
		t.Helper()
		rec := adminJSONRequest(t, server, method, "/hosts", token, body)
		if rec.Code != code {
			t.Fatalf("%s returned %d %s", method, rec.Code, rec.Body.String())
		}
		return rec.Body.String()
	}
	request(http.MethodGet, "", http.StatusOK)
	request(http.MethodPut, `{"reality":[{"remark":"edge","address":"one.example.org","sni":"example.org"}]}`, http.StatusOK)
	if _, err := db.Exec(`UPDATE hosts SET alpn = 'h2', allowinsecure = 1, verify_peer_cert_by_name = 'old.example.org' WHERE remark = 'edge'`); err != nil {
		t.Fatal(err)
	}

	stored := request(http.MethodGet, "", http.StatusOK)
	request(http.MethodPut, stored, http.StatusOK)

	var key string
	if err := db.QueryRow(`SELECT resource_key FROM recent_actions WHERE action_type = 'host.bulk_update' ORDER BY id DESC LIMIT 1`).Scan(&key); err != nil {
		t.Fatal(err)
	}
	if len(key) > 512 {
		t.Fatalf("resource_key has %d characters", len(key))
	}

	var grouped map[string][]map[string]any
	if err := json.Unmarshal([]byte(request(http.MethodGet, "", http.StatusOK)), &grouped); err != nil {
		t.Fatal(err)
	}
	send := func(edit map[string]any, code int) {
		t.Helper()
		host := map[string]any{}
		for name, value := range grouped["reality"][0] {
			host[name] = value
		}
		for name, value := range edit {
			host[name] = value
		}
		body, err := json.Marshal(map[string]any{"reality": []any{host}})
		if err != nil {
			t.Fatal(err)
		}
		request(http.MethodPut, string(body), code)
	}
	send(map[string]any{"alpn": "http/1.1"}, http.StatusBadRequest)
	send(map[string]any{"address": "two.example.org"}, http.StatusOK)
	if after := request(http.MethodGet, "", http.StatusOK); !strings.Contains(after, "two.example.org") || strings.Contains(after, "old.example.org") {
		t.Fatalf("stored REALITY overrides were not cleared: %s", after)
	}
}
