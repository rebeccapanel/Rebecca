//go:build cgo

package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	webhookapp "github.com/rebeccapanel/rebecca/internal/app/webhook"
)

func TestUserWebhooksKeepAccountIdentityAcrossRenames(t *testing.T) {
	server, db, token := testUserMutationServer(t)
	if _, err := db.Exec(`CREATE TABLE webhook_events (
		id INTEGER PRIMARY KEY,
		action TEXT NOT NULL,
		username TEXT,
		payload TEXT NOT NULL,
		status TEXT NOT NULL,
		attempts INTEGER NOT NULL,
		enqueued_at DATETIME NOT NULL,
		send_at DATETIME NOT NULL,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL
	)`); err != nil {
		t.Fatal(err)
	}
	server.webhookRepo = webhookapp.NewRepository(db, "sqlite")
	server.webhookDispatch = webhookapp.NewDispatcher(server.webhookRepo, webhookapp.Config{
		Addresses: []string{"https://example.test/webhook"},
	})
	request := func(method, path, body string, status int) []byte {
		t.Helper()
		rec := adminJSONRequest(t, server, method, path, token, body)
		if rec.Code != status {
			t.Fatalf("%s %s: got %d, want %d: %s", method, path, rec.Code, status, rec.Body.String())
		}
		return rec.Body.Bytes()
	}
	create := func(name string) int64 {
		t.Helper()
		raw := request(http.MethodPost, "/api/user", fmt.Sprintf(`{"username":%q,"service_id":1}`, name), http.StatusCreated)
		var user struct {
			ID int64 `json:"id"`
		}
		if err := json.Unmarshal(raw, &user); err != nil || user.ID <= 0 {
			t.Fatalf("create did not return a user ID: %s (%v)", raw, err)
		}
		return user.ID
	}

	id := create("alice")
	otherID := create("occupied")
	path := fmt.Sprintf("/api/users/by-id/%d", id)
	request(http.MethodPatch, path, `{"username":"ALICE"}`, http.StatusOK)
	request(http.MethodPatch, path, `{"username":"occupied"}`, http.StatusConflict)
	request(http.MethodPut, "/api/v2/users/alice", `{"username":"ignored"}`, http.StatusOK)
	request(http.MethodPut, path, `{"username":"new_name","status":"disabled"}`, http.StatusOK)
	reusedID := create("alice")
	if reusedID == id {
		t.Fatalf("reused username kept the original account ID %d", id)
	}
	request(http.MethodPut, "/api/v2/users/alice", `{"note":"ambiguous"}`, http.StatusConflict)
	request(http.MethodPost, path+"/reset", "", http.StatusOK)
	request(http.MethodPost, path+"/revoke_sub", "", http.StatusOK)
	request(http.MethodDelete, path, "", http.StatusOK)

	want := []struct {
		action   webhookapp.Action
		id       int64
		name     string
		previous string
	}{
		{webhookapp.ActionUserCreated, id, "alice", ""},
		{webhookapp.ActionUserCreated, otherID, "occupied", ""},
		{webhookapp.ActionUserUpdated, id, "ALICE", "alice"},
		{webhookapp.ActionUserUpdated, id, "ALICE", ""},
		{webhookapp.ActionUserUpdated, id, "new_name", "ALICE"},
		{webhookapp.ActionUserDisabled, id, "new_name", ""},
		{webhookapp.ActionUserCreated, reusedID, "alice", ""},
		{webhookapp.ActionDataUsageReset, id, "new_name", ""},
		{webhookapp.ActionSubscriptionRevoked, id, "new_name", ""},
		{webhookapp.ActionUserDeleted, id, "new_name", ""},
	}
	events, err := server.webhookRepo.ClaimDue(context.Background(), 100, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != len(want) {
		t.Fatalf("queued %d events, want %d", len(events), len(want))
	}
	seen := make(map[string]bool)
	for i, event := range events {
		var got struct {
			Action           webhookapp.Action          `json:"action"`
			EventID          string                     `json:"event_id"`
			UserID           int64                      `json:"user_id"`
			Username         string                     `json:"username"`
			PreviousUsername *string                    `json:"previous_username"`
			User             map[string]json.RawMessage `json:"user"`
		}
		if err := json.Unmarshal(event.Body, &got); err != nil {
			t.Fatal(err)
		}
		expected := want[i]
		if got.Action != expected.action || got.UserID != expected.id || got.Username != expected.name {
			t.Fatalf("event %d has unexpected identity: %s", i, event.Body)
		}
		if expected.previous == "" {
			if got.PreviousUsername != nil {
				t.Fatalf("event %d has an unexpected previous username: %s", i, event.Body)
			}
		} else if got.PreviousUsername == nil || *got.PreviousUsername != expected.previous {
			t.Fatalf("event %d lost the previous username: %s", i, event.Body)
		}
		if string(got.User["username"]) != fmt.Sprintf("%q", expected.name) || got.User["credential_key"] != nil {
			t.Fatalf("event %d changed the legacy user snapshot: %s", i, event.Body)
		}
		if _, err := uuid.Parse(got.EventID); err != nil || seen[got.EventID] {
			t.Fatalf("event %d has an invalid or repeated event_id %q: %v", i, got.EventID, err)
		}
		seen[got.EventID] = true
	}
}
