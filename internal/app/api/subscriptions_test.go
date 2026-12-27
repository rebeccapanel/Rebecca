package api

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestRequestAbsoluteURLPreservesForwardedPort(t *testing.T) {
	for _, test := range []struct {
		name          string
		host          string
		forwardedPort string
	}{
		{name: "forwarded port", host: "127.0.0.1:8000", forwardedPort: "8443"},
		{name: "original host port", host: "domain.com:8443"},
	} {
		t.Run(test.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "http://domain.com/sub/gjjghghjjghj", nil)
			req.Host = test.host
			req.Header.Set("X-Forwarded-Proto", "https")
			req.Header.Set("X-Forwarded-Host", "domain.com")
			req.Header.Set("X-Forwarded-Port", test.forwardedPort)

			if got, want := requestAbsoluteURL(req), "https://domain.com:8443/sub/gjjghghjjghj"; got != want {
				t.Fatalf("requestAbsoluteURL() = %q, want %q", got, want)
			}
		})
	}
}

func TestSubscriptionHTTPHandlerReturns404ForMissingOrDeletedUserAnd502OnDBError(t *testing.T) {
	server := newMigratedAPIServer(t)
	handler := server.Handler()

	var secret string
	if err := server.db.QueryRow(`SELECT subscription_secret_key FROM auth_secrets ORDER BY id LIMIT 1`).Scan(&secret); err != nil {
		t.Fatal(err)
	}

	const aliveKey = "bbbbbbbbbbbbbbbb4bbb8bbbbbbbbbbb"
	const deletedKey = "aaaaaaaaaaaaaaaa4aaa8aaaaaaaaaaa"
	if _, err := server.db.Exec(`INSERT INTO users (id, username, status, credential_key, created_at, last_status_change) VALUES
		(10, 'alive', 'active', ?, '2026-05-01 00:00:00', '2026-05-01 00:00:00'),
		(11, 'ghost', 'deleted', ?, '2026-05-01 00:00:00', '2026-06-01 00:00:00')`, aliveKey, deletedKey); err != nil {
		t.Fatal(err)
	}

	issuedAt := time.Date(2026, 5, 15, 0, 0, 0, 0, time.UTC).Unix()
	makeDottedToken := func(raw string) string {
		body := base64.RawURLEncoding.EncodeToString([]byte(raw))
		mac := hmac.New(sha256.New, []byte(secret))
		_, _ = mac.Write([]byte(body))
		return body + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	}
	makeV4Token := func(userID int64) string {
		return makeDottedToken(fmt.Sprintf("v4,%d,%d,0", userID, issuedAt))
	}
	makeV3Token := func(userID int64) string {
		return makeDottedToken(fmt.Sprintf("v3,%d,%d", userID, issuedAt))
	}
	makeLegacyV1Token := func(username string) string {
		body := base64.RawURLEncoding.EncodeToString([]byte(fmt.Sprintf("%s,%d", username, issuedAt)))
		sum := sha256.Sum256([]byte(body + secret))
		return body + base64.URLEncoding.EncodeToString(sum[:])[:10]
	}

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/sub/"+makeV4Token(10), nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("active user status=%d body=%s", rec.Code, rec.Body.String())
	}

	notFoundPaths := []struct {
		name string
		path string
	}{
		{name: "v4 token missing user", path: "/sub/" + makeV4Token(9999)},
		{name: "v4 token soft-deleted user", path: "/sub/" + makeV4Token(11)},
		{name: "v4 token missing user info", path: "/sub/" + makeV4Token(9999) + "/info"},
		{name: "v4 token soft-deleted user usage", path: "/sub/" + makeV4Token(11) + "/usage"},
		{name: "v3 token missing user", path: "/sub/" + makeV3Token(9999)},
		{name: "v3 token soft-deleted user", path: "/sub/" + makeV3Token(11)},
		{name: "legacy v1 token missing user", path: "/sub/" + makeLegacyV1Token("missing")},
		{name: "legacy v1 token soft-deleted user", path: "/sub/" + makeLegacyV1Token("ghost")},
		{name: "username and key missing user", path: "/sub/missing/cccccccccccccccc4ccc8ccccccccccc"},
		{name: "username and key soft-deleted user", path: "/sub/ghost/" + deletedKey},
		{name: "standalone key soft-deleted user", path: "/sub/" + deletedKey},
	}

	for _, tc := range notFoundPaths {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.path, nil))
			if rec.Code != http.StatusNotFound {
				t.Fatalf("GET %s status=%d, want 404; body=%s", tc.path, rec.Code, rec.Body.String())
			}
			var payload map[string]any
			if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
				t.Fatalf("GET %s invalid JSON error body %q: %v", tc.path, rec.Body.String(), err)
			}
			if payload["detail"] != "Not Found" {
				t.Fatalf("GET %s detail=%v, want Not Found", tc.path, payload["detail"])
			}
		})
	}

	if _, err := server.db.Exec(`PRAGMA foreign_keys = OFF; DROP TABLE users;`); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		path string
	}{
		{name: "v4 token db error", path: "/sub/" + makeV4Token(10)},
		{name: "legacy v1 token db error", path: "/sub/" + makeLegacyV1Token("alive")},
		{name: "standalone key db error", path: "/sub/" + aliveKey},
		{name: "username and key db error", path: "/sub/alive/" + aliveKey},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.path, nil))
			if rec.Code != http.StatusBadGateway {
				t.Fatalf("GET %s status=%d, want 502; body=%s", tc.path, rec.Code, rec.Body.String())
			}
		})
	}
}
