package user

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/rebeccapanel/rebecca/internal/app/migrations"
	platformdb "github.com/rebeccapanel/rebecca/internal/platform/db"
)

func TestSubscriptionLinksAfterUsernameReuse(t *testing.T) {
	service, key := newSubscriptionClientTestService(t)
	ctx := context.Background()
	db := service.repo.db
	old, err := service.repo.subscriptionUserByKey(ctx, "", key)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRowContext(ctx, "SELECT username FROM users WHERE id = ?", old.ID).Scan(&old.Username); err != nil {
		t.Fatal(err)
	}
	claimed := time.Now().UTC().Truncate(time.Second).Add(-time.Hour)
	reused := claimed.Add(time.Minute)
	for _, edit := range []struct {
		query string
		args  []any
	}{
		{"UPDATE users SET username = 'renamed', runtime_username = ?, created_at = ?, username_claimed_at = ? WHERE id = ?", []any{old.Username, dbTime(claimed.Add(-time.Hour)), claimed.UnixNano(), old.ID}},
		{"INSERT INTO user_username_history (username, user_id, claimed_at, released_at) VALUES (?, ?, 0, ?)", []any{strings.ToLower(old.Username), old.ID, claimed.UnixNano()}},
		{"INSERT INTO users (username, credential_key, status, created_at, username_claimed_at) VALUES (?, ?, 'active', ?, ?)", []any{old.Username, "11111111111141118111111111111111", dbTime(reused), reused.UnixNano()}},
	} {
		if _, err := db.ExecContext(ctx, edit.query, edit.args...); err != nil {
			t.Fatal(err)
		}
	}
	secret, err := service.repo.subscriptionSecretKey(ctx)
	if err != nil {
		t.Fatal(err)
	}
	oldSigned := createSubscriptionToken(old.Username, secret, claimed.Add(-time.Minute))
	build, err := BuildSubscriptionLinks(SubscriptionLinkRequest{UserID: old.ID, Username: "renamed"}, SubscriptionSettings{}, AdminLinkSettings{}, secret)
	if err != nil {
		t.Fatal(err)
	}
	link, _ := build.Links.Get("token")
	parsed, err := url.Parse(link)
	if err != nil {
		t.Fatal(err)
	}
	segments := strings.Split(parsed.Path, "/")
	newSigned := segments[len(segments)-1]

	check := func(req SubscriptionRenderRequest) {
		t.Helper()
		got, err := service.resolveSubscriptionUser(ctx, req)
		if err != nil || got.ID != old.ID || got.Username != "renamed" {
			t.Fatalf("old account lookup: id=%d name=%q err=%v", got.ID, got.Username, err)
		}
	}
	check(SubscriptionRenderRequest{Username: old.Username, Key: key})
	check(SubscriptionRenderRequest{Identifier: key})
	check(SubscriptionRenderRequest{Identifier: oldSigned})
	check(SubscriptionRenderRequest{Identifier: newSigned})

	if _, err := db.ExecContext(ctx, `UPDATE users SET username_claimed_at = ?, created_at = ?
WHERE LOWER(username) = LOWER(?)`, claimed.Add(100*time.Millisecond).UnixNano(), dbTime(claimed), old.Username); err != nil {
		t.Fatal(err)
	}
	ambiguous := createSubscriptionToken(old.Username, secret, claimed)
	if _, err := service.resolveSubscriptionUser(ctx, SubscriptionRenderRequest{Identifier: ambiguous}); err == nil {
		t.Fatal("a token issued inside an ambiguous ownership interval was accepted")
	}

	// Current owners may share custom UUIDs, including case and dash variants.
	// An unsigned link must never select the newest row by accident.
	if _, err := db.ExecContext(ctx, "UPDATE users SET credential_key = ? WHERE id != ?", strings.ToUpper(key), old.ID); err != nil {
		t.Fatal(err)
	}
	for _, req := range []SubscriptionRenderRequest{
		{Identifier: key}, {Username: old.Username, Key: key},
	} {
		if _, err := service.resolveSubscriptionUser(ctx, req); err == nil {
			t.Fatal("an ambiguous key was accepted")
		}
	}
	check(SubscriptionRenderRequest{Identifier: newSigned})

	const legacyToken = "imported-secret"
	at := time.Now().UTC().Truncate(time.Second)
	beforeRevocation := createIDSubscriptionToken(old.ID, 0, secret, at)
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if err := service.repo.retireSubscriptionKeysTx(ctx, tx, key, legacyToken); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.ExecContext(ctx, `UPDATE users SET sub_revoked_at = ?, credential_key = ?, subscription_revision = 1 WHERE id = ?`,
		dbTime(at), "22222222222242228222222222222222", old.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.ExecContext(ctx, "UPDATE users SET subscription_token = ? WHERE id != ?", legacyToken, old.ID); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	for i, req := range []SubscriptionRenderRequest{
		{Identifier: oldSigned}, {Identifier: newSigned}, {Identifier: beforeRevocation},
		{Username: old.Username, Key: key}, {Identifier: key}, {Identifier: legacyToken},
	} {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			if _, err := service.resolveSubscriptionUser(ctx, req); err == nil {
				t.Fatal("revoked link was accepted")
			}
		})
	}
	// A new link issued during the same second is bound to the new revision.
	check(SubscriptionRenderRequest{Identifier: createIDSubscriptionToken(old.ID, 1, secret, at)})
}

func TestUsernameClaimIsUniqueUnderConcurrentRenames(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	databaseURL := os.Getenv("REBECCA_TEST_DATABASE_URL")
	if databaseURL == "" {
		databaseURL = "sqlite:///" + filepath.Join(t.TempDir(), "rename.db")
	}
	pool, err := platformdb.Open(databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = pool.DB.Close() })
	if err := migrations.RunMigrations(ctx, pool.DB, pool.Dialect); err != nil {
		t.Fatal(err)
	}
	repo := NewRepository(pool.DB, pool.Dialect)
	suffix := fmt.Sprint(time.Now().UnixNano())
	target := "rename_" + suffix
	names := []string{"before_a_" + suffix, "before_b_" + suffix}
	ids := make([]int64, 0, len(names))
	for _, name := range names {
		row, err := pool.DB.ExecContext(ctx, "INSERT INTO users (username, status) VALUES (?, 'active')", name)
		if err != nil {
			t.Fatal(err)
		}
		id, err := row.LastInsertId()
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}
	t.Cleanup(func() {
		for _, id := range ids {
			_, _ = pool.DB.Exec("DELETE FROM user_username_history WHERE user_id = ?", id)
			_, _ = pool.DB.Exec("DELETE FROM users WHERE id = ?", id)
		}
		_, _ = pool.DB.Exec("DELETE FROM user_username_locks WHERE username = ?", target)
	})

	start := make(chan struct{})
	results := make(chan error, len(ids))
	for i, id := range ids {
		name := target
		if i == 1 {
			name = strings.ToUpper(target)
		}
		go func(id int64, name string) {
			<-start
			_, err := retryMutationResult(ctx, func() (MutationResult, error) {
				tx, err := repo.beginUsernameMutation(ctx)
				if err != nil {
					return MutationResult{}, err
				}
				defer rollbackQuiet(tx)
				user, err := repo.existingUserTx(ctx, tx, UserTarget{ID: id})
				if err != nil {
					return MutationResult{}, err
				}
				if err := repo.rememberUsernameTx(ctx, tx, user, name); err != nil {
					return MutationResult{}, err
				}
				return MutationResult{}, tx.Commit()
			})
			results <- err
		}(id, name)
	}
	close(start)
	succeeded := 0
	for range ids {
		err := <-results
		if err == nil {
			succeeded++
		} else if err != (MutationError{Status: 409, Detail: "User username already exists"}) {
			t.Fatalf("unexpected result for competing rename: %v", err)
		}
	}
	owner, err := legacyUserID(ctx, pool.DB, target)
	if succeeded != 1 || err != nil || (owner != ids[0] && owner != ids[1]) {
		t.Fatalf("expected one winner and one legacy owner, got %d success(es), owner=%d: %v", succeeded, owner, err)
	}

	// Run the retirement upsert and lookup on every supported database.
	key, err := generateCredentialKey()
	if err != nil {
		t.Fatal(err)
	}
	fingerprint := subscriptionKeyFingerprint(key)
	t.Cleanup(func() {
		_, _ = pool.DB.Exec("DELETE FROM user_retired_subscription_keys WHERE fingerprint = ?", fingerprint[:])
	})
	tx, err := pool.DB.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if err := repo.retireSubscriptionKeysTx(ctx, tx, key, strings.ToUpper(key)); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.ExecContext(ctx, "UPDATE users SET credential_key = ? WHERE id = ?", key, owner); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.subscriptionUserByKey(ctx, target, key); err != (MutationError{Status: 404, Detail: "Not Found"}) {
		t.Fatalf("retired key did not resolve to 404: %v", err)
	}
}
