//go:build cgo

package freeze

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"github.com/rebeccapanel/rebecca/internal/app/migrations"
)

const day = int64(86400)

func testDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite3", filepath.Join(t.TempDir(), "freeze.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := migrations.RunMigrations(context.Background(), db, "sqlite"); err != nil {
		t.Fatal(err)
	}
	return db
}

func exec(t *testing.T, db *sql.DB, query string, args ...any) {
	t.Helper()
	if _, err := db.Exec(query, args...); err != nil {
		t.Fatal(err)
	}
}

func inTx[T any](t *testing.T, db *sql.DB, run func(*sql.Tx) (T, error)) (T, error) {
	t.Helper()
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	value, err := run(tx)
	if err == nil {
		err = tx.Commit()
	}
	return value, err
}

func expireOf(t *testing.T, db *sql.DB, table string, id int64) int64 {
	t.Helper()
	var value sql.NullInt64
	if err := db.QueryRow(`SELECT expire FROM `+table+` WHERE id = ?`, id).Scan(&value); err != nil {
		t.Fatal(err)
	}
	return value.Int64
}

func seed(t *testing.T, db *sql.DB, start int64) {
	t.Helper()
	exec(t, db, `INSERT INTO services (id, name) VALUES (1, 'one'), (2, 'two')`)
	exec(t, db, `INSERT INTO admins (id, username, hashed_password, role, status, expire) VALUES (1, 'seller', 'x', 'standard', 'active', ?)`, start+10*day)
	for id, row := range map[int64]struct {
		service int64
		expire  any
	}{1: {1, start + 10*day}, 2: {1, start - day}, 3: {1, nil}, 4: {2, start + 10*day}} {
		exec(t, db, `INSERT INTO users (id, username, status, service_id, expire, credential_key) VALUES (?, 'u' || ?, 'active', ?, ?, ?)`, id, id, row.service, row.expire, id)
	}
}

func TestPanelFreezeGivesTimeBack(t *testing.T) {
	ctx := context.Background()
	db := testDB(t)
	begin := time.Unix(1_800_000_000, 0)
	start := begin.Unix()
	seed(t, db, start)

	item, err := inTx(t, db, func(tx *sql.Tx) (Freeze, error) {
		return Start(ctx, tx, Freeze{Scope: ScopePanel, Mode: ModeTime}, begin)
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := inTx(t, db, func(tx *sql.Tx) (Freeze, error) {
		return Start(ctx, tx, Freeze{Scope: ScopeService, ServiceID: new(int64(1)), Mode: ModeFull}, begin)
	}); !errors.Is(err, ErrConflict) {
		t.Fatalf("a panel freeze must block service freezes, got %v", err)
	}

	later := begin.Add(2 * 24 * time.Hour)
	exec(t, db, `UPDATE users SET expire = ? WHERE id = 4`, later.Unix()+10*day)
	if err := MarkUser(ctx, db, 4, later); err != nil {
		t.Fatal(err)
	}

	state, err := Load(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	now := start + 20*day
	stored := start + 10*day
	shown := state.UserExpire(1, new(int64(1)), &stored, now)
	if *shown-now != 10*day {
		t.Fatalf("remaining time must stay 10 days, got %d", *shown-now)
	}
	clause, args := state.DueClause("expire", "service_id", now)
	var due int
	if err := db.QueryRow(`SELECT COUNT(*) FROM users WHERE `+clause, args...).Scan(&due); err != nil {
		t.Fatal(err)
	}
	if due != 1 {
		t.Fatalf("only the user expired before the freeze is due, got %d", due)
	}

	ended, err := inTx(t, db, func(tx *sql.Tx) (Freeze, error) {
		return End(ctx, tx, item.ID, begin.Add(5*24*time.Hour))
	})
	if err != nil {
		t.Fatal(err)
	}
	if ended.AffectedUsers != 2 || ended.AffectedAdmins != 1 {
		t.Fatalf("affected users=%d admins=%d", ended.AffectedUsers, ended.AffectedAdmins)
	}
	for id, want := range map[int64]int64{1: start + 15*day, 2: start - day, 3: 0, 4: later.Unix() + 13*day} {
		if got := expireOf(t, db, "users", id); got != want {
			t.Fatalf("user %d expire = %d, want %d", id, got, want)
		}
	}
	if got := expireOf(t, db, "admins", 1); got != start+15*day {
		t.Fatalf("admin expire = %d", got)
	}
	if _, err := inTx(t, db, func(tx *sql.Tx) (Freeze, error) { return End(ctx, tx, item.ID, begin) }); !errors.Is(err, ErrNotFound) {
		t.Fatalf("ending twice must fail, got %v", err)
	}
}

func TestServiceFreezeStaysInService(t *testing.T) {
	ctx := context.Background()
	db := testDB(t)
	begin := time.Unix(1_800_000_000, 0)
	start := begin.Unix()
	seed(t, db, start)

	item, err := inTx(t, db, func(tx *sql.Tx) (Freeze, error) {
		return Start(ctx, tx, Freeze{Scope: ScopeService, ServiceID: new(int64(1)), Mode: ModeFull}, begin)
	})
	if err != nil {
		t.Fatal(err)
	}
	state, err := Load(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	if !state.Full(new(int64(1))) || state.Full(new(int64(2))) || state.AdminCutoff(start+day) != start+day {
		t.Fatal("the freeze leaked outside its service")
	}
	clause, args := state.DueClause("expire", "service_id", start+20*day)
	var due int
	if err := db.QueryRow(`SELECT COUNT(*) FROM users WHERE `+clause, args...).Scan(&due); err != nil {
		t.Fatal(err)
	}
	if due != 2 {
		t.Fatalf("due = %d, want the old expired user and the other service", due)
	}
	if _, err := inTx(t, db, func(tx *sql.Tx) (Freeze, error) {
		return End(ctx, tx, item.ID, begin.Add(3*24*time.Hour))
	}); err != nil {
		t.Fatal(err)
	}
	for id, want := range map[int64]int64{1: start + 13*day, 4: start + 10*day} {
		if got := expireOf(t, db, "users", id); got != want {
			t.Fatalf("user %d expire = %d, want %d", id, got, want)
		}
	}
	if got := expireOf(t, db, "admins", 1); got != start+10*day {
		t.Fatalf("admin expire = %d", got)
	}
}
