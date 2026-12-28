//go:build cgo

package api

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/rebeccapanel/rebecca/internal/app/logging"
)

func recentUserMutationError(since time.Time, operation string) string {
	for _, diagnostic := range logging.RecentDiagnostics() {
		if diagnostic.Time.Before(since.Add(-time.Second)) {
			continue
		}
		if diagnostic.Component != logging.ComponentDatabase || diagnostic.Level != logging.LevelError {
			continue
		}
		if strings.Contains(diagnostic.Message, "user "+operation+" failed") {
			return diagnostic.Message
		}
	}
	return ""
}

func TestUserCreateDatabaseErrorIsLogged(t *testing.T) {
	server, db, token := testUserMutationServer(t)
	t.Setenv("REBECCA_LOG_LEVEL", "debug")
	if _, err := db.Exec(`CREATE TRIGGER fail_user_insert BEFORE INSERT ON users BEGIN SELECT RAISE(ABORT, 'insert exploded'); END`); err != nil {
		t.Fatal(err)
	}
	started := time.Now().UTC()
	rec := adminJSONRequest(t, server, http.MethodPost, "/api/v2/users", token, `{"username":"db_fail_user","service_id":1,"data_limit":1000}`)
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("create status = %d body=%s", rec.Code, rec.Body.String())
	}
	message := recentUserMutationError(started, "create")
	if !strings.Contains(message, "insert exploded") {
		t.Fatalf("expected create database error to be logged, got %q", message)
	}
}

func TestUserUpdateDatabaseErrorIsLogged(t *testing.T) {
	server, db, token := testUserMutationServer(t)
	t.Setenv("REBECCA_LOG_LEVEL", "debug")
	rec := adminJSONRequest(t, server, http.MethodPost, "/api/v2/users", token, `{"username":"log_update_user","service_id":1,"data_limit":1000}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create status = %d body=%s", rec.Code, rec.Body.String())
	}
	if _, err := db.Exec(`CREATE TRIGGER fail_user_update BEFORE UPDATE ON users BEGIN SELECT RAISE(ABORT, 'update exploded'); END`); err != nil {
		t.Fatal(err)
	}
	started := time.Now().UTC()
	rec = adminJSONRequest(t, server, http.MethodPut, "/api/v2/users/log_update_user", token, `{"data_limit":2000}`)
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("update status = %d body=%s", rec.Code, rec.Body.String())
	}
	message := recentUserMutationError(started, "update")
	if !strings.Contains(message, "update exploded") {
		t.Fatalf("expected update database error to be logged, got %q", message)
	}
}

func TestUserMutationClientErrorIsNotLogged(t *testing.T) {
	server, _, token := testUserMutationServer(t)
	t.Setenv("REBECCA_LOG_LEVEL", "debug")
	rec := adminJSONRequest(t, server, http.MethodPost, "/api/v2/users", token, `{"username":"log_dup_user","service_id":1,"data_limit":1000}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create status = %d body=%s", rec.Code, rec.Body.String())
	}
	started := time.Now().UTC()
	rec = adminJSONRequest(t, server, http.MethodPost, "/api/v2/users", token, `{"username":"log_dup_user","service_id":1,"data_limit":1000}`)
	if rec.Code != http.StatusConflict {
		t.Fatalf("duplicate status = %d body=%s", rec.Code, rec.Body.String())
	}
	rec = adminJSONRequest(t, server, http.MethodPost, "/api/v2/users", token, `{"username":`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("bad json status = %d body=%s", rec.Code, rec.Body.String())
	}
	if message := recentUserMutationError(started, "create"); message != "" {
		t.Fatalf("client error must not be logged as database error: %q", message)
	}
}
