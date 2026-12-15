//go:build cgo

package node

import (
	"os"
	"path/filepath"
	"testing"
)

func TestProxyPasswordsMigrateKeepReplaceAndClear(t *testing.T) {
	ctx := t.Context()
	db := newNodeTestDB(t)
	repo := NewRepository(db, "sqlite")
	payload := baseNodeCreate("proxy-node")
	kind, host, port := NodeProxyHTTP, "proxy.example.test", int64(8080)
	user, secret := " operator ", " password "
	payload.ProxyEnabled, payload.ProxyType, payload.ProxyHost, payload.ProxyPort = true, &kind, &host, &port
	payload.ProxyUsername, payload.ProxyPassword = &user, &secret
	created, err := repo.CreateNode(ctx, payload)
	if err != nil {
		t.Fatal(err)
	}

	keyFile := filepath.Join(t.TempDir(), "node-proxy.key")
	passwords, err := LoadProxyPasswords(ctx, db, keyFile)
	if err != nil {
		t.Fatal(err)
	}
	readSealed := func() string {
		t.Helper()
		var sealed string
		if err := db.QueryRow(`SELECT proxy_password_sealed FROM nodes WHERE id = ? AND proxy_password IS NULL`, created.ID).Scan(&sealed); err != nil {
			t.Fatal(err)
		}
		return sealed
	}
	sealed := readSealed()
	if plain, err := passwords.Open(created.ID, sealed); err != nil || plain != secret || sealed == secret {
		t.Fatal("migration did not preserve the password in encrypted storage")
	}
	if _, err := passwords.Open(created.ID+1, sealed); err == nil {
		t.Fatal("credential was accepted for another node")
	}
	passwords, err = LoadProxyPasswords(ctx, db, keyFile)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := LoadProxyPasswords(ctx, db, filepath.Join(t.TempDir(), "missing.key")); err == nil {
		t.Fatal("encrypted credentials were accepted without the original key")
	}
	info, err := os.Stat(keyFile)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatal("proxy key is not private")
	}

	repo = repo.WithProxyPasswords(passwords)
	note := "metadata edit"
	updated, err := repo.UpdateNode(ctx, created.ID, NodeModify{Note: &note, ProxyUsername: &user})
	if err != nil || !updated.ProxyHasPassword || readSealed() != sealed {
		t.Fatal("an edit without a password did not preserve the stored credential")
	}
	replacement := " new password "
	updated, err = repo.UpdateNode(ctx, created.ID, NodeModify{ProxyPassword: &replacement})
	if err != nil || !updated.ProxyHasPassword {
		t.Fatalf("replace password: %v", err)
	}
	if plain, err := passwords.Open(created.ID, readSealed()); err != nil || plain != replacement {
		t.Fatal("replacement credential did not decrypt")
	}
	empty := ""
	updated, err = repo.UpdateNode(ctx, created.ID, NodeModify{ProxyPassword: &empty})
	if err != nil || updated.ProxyHasPassword {
		t.Fatalf("clear password: %v", err)
	}
	assertNodeTestCount(t, db, `SELECT COUNT(*) FROM nodes WHERE proxy_password IS NULL AND proxy_password_sealed IS NULL`, 1)
}
