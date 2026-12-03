package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	mcpapp "github.com/rebeccapanel/rebecca/internal/app/mcp"
)

func TestMCPEnforcesItsOwnPermissions(t *testing.T) {
	server, bearer := newLabelsMigratedServer(t)
	adminToken := strings.TrimPrefix(bearer, "Bearer ")
	handler := server.Handler()

	do := func(method, path, token, body string, cookie *http.Cookie) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		if cookie != nil {
			req.AddCookie(cookie)
			req.Header.Set("Origin", "http://"+req.Host)
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec
	}

	if rec := do(http.MethodGet, "/api/mcp/settings", adminToken, "", nil); rec.Code != http.StatusForbidden {
		t.Fatalf("an API token must not manage MCP: %d %s", rec.Code, rec.Body)
	}
	login := do(http.MethodPost, "/api/auth/login", "", `{"username":"root","password":"pass123"}`, &http.Cookie{Name: "x"})
	var session *http.Cookie
	for _, cookie := range login.Result().Cookies() {
		if cookie.Value != "" {
			session = cookie
		}
	}
	if session == nil {
		t.Fatalf("login failed: %d %s", login.Code, login.Body)
	}

	created := do(http.MethodPost, "/api/mcp/tokens", "", `{"name":"test","days":1}`, session)
	var issued struct {
		Secret string `json:"secret"`
	}
	if err := json.Unmarshal(created.Body.Bytes(), &issued); err != nil || issued.Secret == "" {
		t.Fatalf("token create: %d %s", created.Code, created.Body)
	}
	if rec := do(http.MethodGet, "/api/admins", issued.Secret, "", nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("an MCP token must not work on the REST API: %d", rec.Code)
	}

	rpc := func(method, params string) string {
		rec := do(http.MethodPost, "/api/mcp", issued.Secret, `{"jsonrpc":"2.0","id":1,"method":"`+method+`","params":`+params+`}`, nil)
		return rec.Body.String()
	}
	call := func(name, args string) (string, bool) {
		var out struct {
			Result struct {
				Content []struct{ Text string }
				IsError bool
			}
		}
		raw := rpc("tools/call", `{"name":"`+name+`","arguments":`+args+`}`)
		if err := json.Unmarshal([]byte(raw), &out); err != nil || len(out.Result.Content) == 0 {
			t.Fatalf("%s: %s", name, raw)
		}
		return out.Result.Content[0].Text, out.Result.IsError
	}

	if body := rpc("initialize", `{}`); !strings.Contains(body, "disabled") {
		t.Fatalf("MCP must start disabled: %s", body)
	}
	settings := mcpapp.DefaultSettings()
	settings.Enabled = true
	save := func() {
		raw, _ := json.Marshal(settings)
		if rec := do(http.MethodPut, "/api/mcp/settings", "", string(raw), session); rec.Code != http.StatusOK {
			t.Fatalf("save settings: %d %s", rec.Code, rec.Body)
		}
	}
	save()
	if body := rpc("initialize", `{"protocolVersion":"2025-03-26"}`); !strings.Contains(body, "2025-03-26") || !strings.Contains(body, "instructions") {
		t.Fatalf("initialize: %s", body)
	}
	if rec := do(http.MethodPost, "/api/mcp", issued.Secret, `{"jsonrpc":"2.0","method":"notifications/initialized"}`, nil); rec.Code != http.StatusAccepted {
		t.Fatalf("notification: %d", rec.Code)
	}

	if text, failed := call("call_api", `{"method":"GET","path":"/api/admins"}`); failed || !strings.HasPrefix(text, "HTTP 200") || !strings.Contains(text, "root") {
		t.Fatalf("allowed read: %v %s", failed, text)
	}
	for _, args := range []string{
		`{"method":"POST","path":"/api/groups","body":{}}`,
		`{"method":"GET","path":"/api/settings/panel"}`,
		`{"method":"GET","path":"/api/mcp/settings"}`,
		`{"method":"POST","path":"/api/myaccount/api-keys"}`,
		`{"method":"GET","path":"/api/admins/../settings/panel"}`,
		`{"method":"GET","path":"/api/admins?x=1"}`,
	} {
		if text, failed := call("call_api", args); !failed || strings.HasPrefix(text, "HTTP 2") {
			t.Fatalf("must be refused %s: %s", args, text)
		}
	}

	for i := range settings.Categories {
		if settings.Categories[i].Key == "system" {
			settings.Categories[i].Write, settings.Categories[i].Destructive = true, true
		}
	}
	save()
	if text, failed := call("call_api", `{"method":"POST","path":"/api/groups","body":{"name":"from-mcp","entity_type":"user"}}`); strings.Contains(text, "permission denied") {
		t.Fatalf("write permission ignored: %v %s", failed, text)
	}
	if text, failed := call("call_api", `{"method":"DELETE","path":"/api/groups/999"}`); !failed || !strings.Contains(text, "confirm=true") {
		t.Fatalf("destructive call needs confirmation: %s", text)
	}

	if text, failed := call("memory_save", `{"title":"pref","content":"keep it short"}`); failed {
		t.Fatalf("memory save: %s", text)
	}
	if text, _ := call("get_guide", `{}`); !strings.Contains(text, "keep it short") {
		t.Fatalf("guide misses memory: %s", text)
	}
	if text, failed := call("list_endpoints", `{"search":"user"}`); failed || !strings.Contains(text, "/api/users") {
		t.Fatalf("list endpoints: %s", text)
	}
	if text, failed := call("describe_endpoint", `{"method":"GET","path":"/api/users"}`); failed || strings.Contains(text, `"$ref"`) {
		t.Fatalf("describe: %s", text)
	}
	if text, isError := call("call_api", `{"method":"GET","path":"/api/core/logs"}`); !isError || !strings.Contains(text, "live streams") {
		t.Fatalf("a websocket route must fail cleanly: %s", text)
	}
}
