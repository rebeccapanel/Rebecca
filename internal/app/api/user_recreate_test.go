//go:build cgo

package api

import (
	"net/http"
	"testing"
)

func TestRecreatedUsernameResolvesToLiveUser(t *testing.T) {
	server, _, token := testUserMutationServer(t)
	expect := func(method, path, body string, status int) {
		t.Helper()
		rec := adminJSONRequest(t, server, method, path, token, body)
		if rec.Code != status {
			t.Fatalf("%s %s = %d, want %d: %s", method, path, rec.Code, status, rec.Body.String())
		}
	}
	create := `{"username":"reused_name","service_id":1,"data_limit":1000}`
	expect(http.MethodPost, "/api/v2/users", create, http.StatusCreated)
	expect(http.MethodDelete, "/api/user/reused_name", "", http.StatusOK)
	expect(http.MethodPost, "/api/v2/users", create, http.StatusCreated)
	expect(http.MethodGet, "/api/user/reused_name", "", http.StatusOK)
	expect(http.MethodDelete, "/api/user/reused_name", "", http.StatusOK)
	expect(http.MethodGet, "/api/user/reused_name", "", http.StatusNotFound)
}
