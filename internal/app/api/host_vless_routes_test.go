package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHostVLESSRoutePreviewAndPersistence(t *testing.T) {
	server, token := newCompositeHostDependencyServer(t)
	execIntegritySQL(t, server.db, `UPDATE xray_config SET data=json_set(data,'$.routing',json('{"rules":[{"vlessRoute":"0,10-20","outboundTag":"DIRECT","user":["private-email"]},{"inboundTag":["other-in"],"vlessRoute":1,"outboundTag":"OTHER"}]}'))`)
	const endpoint = "/api/hosts/vless-routes?inboundTag=label-in"
	rec := sqliteJSONRequest(server, http.MethodGet, endpoint, token, "")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "DIRECT") || strings.Contains(rec.Body.String(), "private-email") || strings.Contains(rec.Body.String(), "OTHER") {
		t.Fatalf("catalog: %d %s", rec.Code, rec.Body)
	}
	var editor adminPrincipal
	editor.Context.Admin.Permissions.Sections.Hosts = true
	req := httptest.NewRequest(http.MethodGet, endpoint, nil)
	req = req.WithContext(context.WithValue(req.Context(), adminContextKey, editor))
	limited := httptest.NewRecorder()
	server.handleHostVLESSRoutes(limited, req)
	if limited.Code != 200 || strings.Contains(limited.Body.String(), "DIRECT") || strings.Contains(limited.Body.String(), "target") || !strings.Contains(limited.Body.String(), "first") {
		t.Fatalf("host-only role got %s", limited.Body)
	}
	payload := func(n int) string {
		var routes []string
		for i := range n {
			routes = append(routes, fmt.Sprintf(`{"id":%d,"name":"route %d"}`, i, i))
		}
		return `{"label-in":[{"id":11,"remark":"first","address":"a.example","address_options":["alt.example"],"security":"inbound_default","client_settings":{"vlessRoutes":[` + strings.Join(routes, ",") + `]}}]}`
	}
	for _, tc := range []struct{ n, status int }{{31, 200}, {32, 409}} {
		rec = sqliteJSONRequest(server, "PUT", "/api/hosts", token, payload(tc.n))
		if rec.Code != tc.status {
			t.Fatalf("routes %d: %d %s", tc.n, rec.Code, rec.Body)
		}
	}
	rec = sqliteJSONRequest(server, "POST", "/api/core/config/vless-impact", token, `{"target":"master","config":{"inbounds":[{"protocol":"vless","tag":"label-in"}],"routing":{"rules":[{"vlessRoute":"10-20","outboundTag":"DIRECT","user":["private-email"]}]}}}`)
	var changes []routeImpact
	if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &changes) != nil || len(changes) != 1 || !changes[0].Missing || changes[0].ID != 0 {
		t.Fatalf("preview %d: %s", rec.Code, rec.Body)
	}
	rec = sqliteJSONRequest(server, "GET", "/api/hosts", token, "")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "route 30") || strings.Contains(rec.Body.String(), "route 31") {
		t.Fatal("preview or failed edit changed saved selection")
	}
	rec = sqliteJSONRequest(server, "PUT", "/api/hosts", token, payload(0))
	if rec.Code != 200 || strings.Contains(rec.Body.String(), "route 30") {
		t.Fatal("could not clear routes")
	}
}
