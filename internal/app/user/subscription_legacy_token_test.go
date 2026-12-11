package user

import (
	"context"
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
