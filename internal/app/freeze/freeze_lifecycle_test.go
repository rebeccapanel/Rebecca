//go:build cgo

package freeze_test

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"github.com/rebeccapanel/rebecca/internal/app/freeze"
	"github.com/rebeccapanel/rebecca/internal/app/migrations"
	userapp "github.com/rebeccapanel/rebecca/internal/app/user"
)

func TestLifecycleWaitsForTheFreezeToEnd(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite3", filepath.Join(t.TempDir(), "lifecycle.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := migrations.RunMigrations(ctx, db, "sqlite"); err != nil {
		t.Fatal(err)
	}
	begin := time.Unix(1_800_000_000, 0).UTC()
	if _, err := db.Exec(`INSERT INTO users (id, username, status, expire, credential_key) VALUES (1, 'u1', 'active', ?, 'k')`, begin.Unix()+86400); err != nil {
		t.Fatal(err)
	}
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	item, err := freeze.Start(ctx, tx, freeze.Freeze{Scope: freeze.ScopePanel, Mode: freeze.ModeTime}, begin)
	if err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}

	service := userapp.NewService(userapp.NewRepository(db, "sqlite"))
	review := func(at time.Time) int64 {
		result, err := service.ReviewLifecycle(ctx, userapp.LifecycleOptions{BatchSize: 10, Now: at})
		if err != nil {
			t.Fatal(err)
		}
		return result.Expired
	}
	later := begin.Add(10 * 24 * time.Hour)
	if expired := review(later); expired != 0 {
		t.Fatalf("a frozen user expired: %d", expired)
	}

	tx, err = db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := freeze.End(ctx, tx, item.ID, later); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	if expired := review(later.Add(time.Hour)); expired != 0 {
		t.Fatal("the frozen time was not given back")
	}
	if expired := review(later.Add(25 * time.Hour)); expired != 1 {
		t.Fatalf("expired = %d after the remaining day", expired)
	}
}
