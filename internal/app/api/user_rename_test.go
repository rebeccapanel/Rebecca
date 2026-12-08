//go:build cgo

package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/rebeccapanel/rebecca/internal/app/nodecontroller"
	userapp "github.com/rebeccapanel/rebecca/internal/app/user"
)

func TestRenameUserByIDAndReuseUsername(t *testing.T) {
	server, db, token := testUserMutationServer(t)
	request := func(method, path, body string, status int) []byte {
		t.Helper()
		rec := adminJSONRequest(t, server, method, path, token, body)
		if rec.Code != status {
			t.Fatalf("%s %s: got %d, want %d: %s", method, path, rec.Code, status, rec.Body.String())
		}
		return rec.Body.Bytes()
	}
	create := func(path, name string) userapp.UserDetail {
		t.Helper()
		data := request(http.MethodPost, path, fmt.Sprintf(`{"username":%q,"service_id":1,"data_limit":1000}`, name), http.StatusCreated)
		var user userapp.UserDetail
		if err := json.Unmarshal(data, &user); err != nil || user.ID <= 0 || user.CredentialKey == "" {
			detail := adminJSONRequest(t, server, http.MethodGet, fmt.Sprintf("/api/users/by-id/%d", user.ID), token, "")
			t.Fatalf("create did not return ID and credentials: %s (%v), GET %d %s", data, err, detail.Code, detail.Body.String())
		}
		return user
	}

	var key apiKeyResponse
	if err := json.Unmarshal(request(http.MethodPost, "/api/myaccount/api-keys", `{"lifetime":"1m"}`, http.StatusOK), &key); err != nil || key.APIKey == nil {
		t.Fatalf("create admin API key: %v", err)
	}
	token = "Bearer " + *key.APIKey
	original := create("/api/user", "old_name")
	path := fmt.Sprintf("/api/users/by-id/%d", original.ID)
	request(http.MethodPut, "/api/v2/users/old_name", `{"username":"ignored_name"}`, http.StatusOK)
	assertDBString(t, db, fmt.Sprintf("SELECT username FROM users WHERE id = %d", original.ID), "old_name")

	seller := adminBearerToken(t, server, "seller", "pass123")
	denied := adminJSONRequest(t, server, http.MethodPatch, path, seller, `{"username":"forbidden_name"}`)
	if denied.Code != http.StatusForbidden {
		t.Fatalf("got %d for rename by another admin: %s", denied.Code, denied.Body.String())
	}
	request(http.MethodPatch, path, `{"username":null}`, http.StatusBadRequest)
	request(http.MethodPatch, path, `{"username":"!"}`, http.StatusBadRequest)
	request(http.MethodPatch, path, `{"username":"OLD_NAME"}`, http.StatusOK)
	assertDBInt64(t, db, "SELECT COUNT(*) FROM user_username_history", 0)

	other := create("/api/v2/users", "other_name")
	request(http.MethodPatch, path, `{"username":"Other_Name","data_limit":3000}`, http.StatusConflict)
	assertDBInt64(t, db, fmt.Sprintf("SELECT data_limit FROM users WHERE id = %d", original.ID), 1000)
	data := request(http.MethodPatch, path, `{"username":"new_name"}`, http.StatusOK)
	var renamed userapp.UserDetail
	if err := json.Unmarshal(data, &renamed); err != nil || renamed.ID != original.ID || renamed.Username != "new_name" || renamed.CredentialKey != original.CredentialKey {
		t.Fatalf("rename lost the account identity or credentials: %s (%v)", data, err)
	}
	request(http.MethodGet, "/api/user/Old_Name", "", http.StatusOK)

	otherPath := fmt.Sprintf("/api/users/by-id/%d", other.ID)
	request(http.MethodPut, otherPath, `{"username":"old_name"}`, http.StatusOK)
	if _, err := db.Exec("INSERT INTO user_presence (user_id, online_at) VALUES (?, CURRENT_TIMESTAMP), (?, CURRENT_TIMESTAMP)", original.ID, other.ID); err != nil {
		t.Fatal(err)
	}
	server.setLiveUserSpeeds([]nodecontroller.UserTrafficSpeed{{UserID: original.ID, UploadSpeed: 123}})
	legacyOnline := request(http.MethodGet, "/api/users/onlines?details=true", "", http.StatusOK)
	var legacySpeeds struct {
		Speeds map[string]liveUserSpeed `json:"speeds"`
	}
	if err := json.Unmarshal(legacyOnline, &legacySpeeds); err != nil || len(legacySpeeds.Speeds) != 1 || legacySpeeds.Speeds["new_name"].UploadSpeed != 123 {
		t.Fatalf("legacy online speeds crossed account identities: %s (%v)", legacyOnline, err)
	}
	idOnline := request(http.MethodGet, "/api/users/onlines?details=true&identity=id", "", http.StatusOK)
	var idSpeeds struct {
		Speeds map[int64]liveUserSpeed `json:"speeds"`
	}
	if err := json.Unmarshal(idOnline, &idSpeeds); err != nil || len(idSpeeds.Speeds) != 1 || idSpeeds.Speeds[original.ID].UploadSpeed != 123 {
		t.Fatalf("ID-based online speeds crossed account identities: %s (%v)", idOnline, err)
	}
	for _, call := range []struct{ method, path, body string }{
		{http.MethodGet, "/api/user/OLD_NAME", ""},
		{http.MethodGet, "/api/users?username=old_name", ""},
		{http.MethodGet, "/api/users/onlines?usernames=old_name", ""},
		{http.MethodPut, "/api/v2/users/old_name", `{"data_limit":9999}`},
		{http.MethodPost, "/api/user/old_name/reset", ""},
		{http.MethodDelete, "/api/user/old_name", ""},
		{http.MethodPost, "/api/users/actions", `{"action":"disable_users","usernames":["old_name"]}`},
	} {
		request(call.method, call.path, call.body, http.StatusConflict)
	}
	assertDBInt64(t, db, fmt.Sprintf("SELECT data_limit FROM users WHERE id = %d", other.ID), 1000)
	request(http.MethodGet, "/api/user/new_name", "", http.StatusOK)
	request(http.MethodPut, otherPath, `{"data_limit":2000}`, http.StatusOK)
	request(http.MethodPost, otherPath+"/reset", "", http.StatusOK)
	request(http.MethodPost, "/api/users/actions", fmt.Sprintf(`{"action":"disable_users","user_ids":[%d]}`, other.ID), http.StatusOK)
	assertDBString(t, db, fmt.Sprintf("SELECT status FROM users WHERE id = %d", other.ID), "disabled")
	assertDBString(t, db, fmt.Sprintf("SELECT runtime_username FROM users WHERE id = %d", original.ID), "old_name")
	assertDBString(t, db, fmt.Sprintf("SELECT runtime_username FROM users WHERE id = %d", other.ID), "other_name")

	if _, err := db.Exec("UPDATE users SET subscription_token = 'old-imported-token' WHERE id = ?", original.ID); err != nil {
		t.Fatal(err)
	}
	request(http.MethodPost, path+"/revoke_sub", "", http.StatusOK)
	assertDBInt64(t, db, fmt.Sprintf("SELECT subscription_revision FROM users WHERE id = %d", original.ID), 1)
	assertDBString(t, db, fmt.Sprintf("SELECT subscription_token FROM users WHERE id = %d", original.ID), "")
	assertDBInt64(t, db, "SELECT COUNT(*) FROM user_retired_subscription_keys", 2)

	request(http.MethodDelete, otherPath, "", http.StatusOK)
	third := create("/api/user", "old_name")
	if third.ID == original.ID || third.ID == other.ID {
		t.Fatalf("recreated username received an existing ID: %d", third.ID)
	}
	request(http.MethodGet, "/api/user/old_name", "", http.StatusConflict)
	if _, err := db.Exec("UPDATE users SET service_id = NULL WHERE id = ?", third.ID); err != nil {
		t.Fatal(err)
	}
	request(http.MethodPatch, fmt.Sprintf("/api/users/by-id/%d", third.ID), `{"username":"no_service_rename"}`, http.StatusOK)
}
