package user

import (
	"context"
	"encoding/base64"
	"fmt"
	"testing"
	"time"
)

func TestLegacyTokenResolvesRenamedUserByStoredAlias(t *testing.T) {
	service, _ := newSubscriptionClientTestService(t)
	ctx := context.Background()
	secret := "legacy-secret"
	if _, err := service.repo.db.Exec(`DELETE FROM auth_secrets`); err != nil {
		t.Fatal(err)
	}
	if _, err := service.repo.db.Exec(`INSERT INTO auth_secrets (id, subscription_secret_key) VALUES (1, ?)`, secret); err != nil {
		t.Fatal(err)
	}
	if _, err := service.repo.db.Exec(`DELETE FROM users`); err != nil {
		t.Fatal(err)
	}
	if _, err := service.repo.db.Exec(`INSERT INTO users (id, username, status, created_at, subscription_token) VALUES
		(10, 'aaa149', 'active', '2026-07-08 10:12:11', ''),
		(11, 'AAA149-2', 'active', '2026-10-26 03:49:26', 'AAA149'),
		(12, 'plain', 'active', '2026-07-08 10:12:11', '')`); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)

	cases := map[string]string{"AAA149": "AAA149-2", "aaa149": "aaa149", "plain": "plain"}
	for tokenUsername, want := range cases {
		user, err := service.resolveSubscriptionUser(ctx, SubscriptionRenderRequest{Identifier: createSubscriptionToken(tokenUsername, secret, now)})
		if err != nil {
			t.Fatalf("%s: %v", tokenUsername, err)
		}
		if user.Username != want {
			t.Fatalf("token for %s resolved to %s, want %s", tokenUsername, user.Username, want)
		}
	}
}

func TestLegacyPasarGuardIDTokensRespectCreatedAtAndRevocation(t *testing.T) {
	service, _ := newSubscriptionClientTestService(t)
	ctx := context.Background()
	const secret = "pasarguard-secret"
	if _, err := service.repo.db.Exec(`DELETE FROM auth_secrets`); err != nil {
		t.Fatal(err)
	}
	if _, err := service.repo.db.Exec(`INSERT INTO auth_secrets (id, subscription_secret_key) VALUES (1, ?)`, secret); err != nil {
		t.Fatal(err)
	}
	if _, err := service.repo.db.Exec(`DELETE FROM users`); err != nil {
		t.Fatal(err)
	}
	createdAt := time.Date(2026, 5, 1, 12, 0, 0, 0, time.UTC)
	revokedAt := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	if _, err := service.repo.db.Exec(`INSERT INTO users (id, username, status, created_at, sub_revoked_at) VALUES
		(42, 'migrated-user', 'active', ?, ?)`, dbTime(createdAt), dbTime(revokedAt)); err != nil {
		t.Fatal(err)
	}

	makeLegacyIDToken := func(version string, userID int64, issuedAt time.Time, padded, hexSig bool) string {
		payload := fmt.Sprintf("%s,%d,%d", version, userID, issuedAt.Unix())
		var body string
		if padded {
			body = base64.URLEncoding.EncodeToString([]byte(payload))
		} else {
			body = base64.RawURLEncoding.EncodeToString([]byte(payload))
		}
		if hexSig {
			return body + createSubscriptionTokenHexSignature(body, secret)
		}
		return body + createSubscriptionTokenSignature(body, secret)
	}

	validTime := revokedAt.Add(10 * time.Second)
	for _, tc := range []struct {
		name  string
		token string
	}{
		{name: "v2 padded hex", token: makeLegacyIDToken("v2", 42, validTime, true, true)},
		{name: "v2 raw b64", token: makeLegacyIDToken("v2", 42, validTime, false, false)},
		{name: "v3 raw hex", token: makeLegacyIDToken("v3", 42, validTime, false, true)},
		{name: "v3 padded b64", token: makeLegacyIDToken("v3", 42, validTime, true, false)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := service.resolveSubscriptionUser(ctx, SubscriptionRenderRequest{Identifier: tc.token})
			if err != nil {
				t.Fatalf("resolve failed: %v", err)
			}
			if got.ID != 42 || got.Username != "migrated-user" {
				t.Fatalf("resolved user = (%d, %q), want (42, migrated-user)", got.ID, got.Username)
			}
		})
	}

	for _, tc := range []struct {
		name  string
		token string
	}{
		{name: "issued before created_at", token: makeLegacyIDToken("v2", 42, createdAt.Add(-time.Second), false, true)},
		{name: "issued before revocation", token: makeLegacyIDToken("v2", 42, revokedAt.Add(-time.Second), false, true)},
		{name: "issued within revocation rounding window", token: makeLegacyIDToken("v3", 42, revokedAt.Add(time.Second), false, false)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := service.resolveSubscriptionUser(ctx, SubscriptionRenderRequest{Identifier: tc.token}); err != (MutationError{Status: 404, Detail: "Not Found"}) {
				t.Fatalf("got err=%v, want 404 Not Found", err)
			}
		})
	}

	if got := service.repo.subscriptionUsernameFromToken(makeLegacyIDToken("v2", 42, validTime, true, true)); got != "" {
		t.Fatalf("v2 ID token unexpectedly extracted username %q", got)
	}
	unsignedV4Body := base64.RawURLEncoding.EncodeToString([]byte(fmt.Sprintf("v4,42,%d,1", validTime.Unix())))
	if got := service.repo.subscriptionUsernameFromToken(unsignedV4Body + createSubscriptionTokenHexSignature(unsignedV4Body, secret)); got != "" {
		t.Fatalf("unsigned v4 token unexpectedly extracted username %q", got)
	}
	paddedV1 := base64.URLEncoding.EncodeToString([]byte(fmt.Sprintf("alice,%d", validTime.Unix())))
	if got := service.repo.subscriptionUsernameFromToken(paddedV1 + createSubscriptionTokenHexSignature(paddedV1, secret)); got != "alice" {
		t.Fatalf("padded hex v1 token extracted username %q, want alice", got)
	}
	if got := service.repo.subscriptionUsernameFromToken("alice"); got != "" {
		t.Fatalf("short search string unexpectedly extracted username %q", got)
	}
}
