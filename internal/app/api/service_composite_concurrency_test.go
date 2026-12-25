package api

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/rebeccapanel/rebecca/internal/app/compositehost"
	"github.com/rebeccapanel/rebecca/internal/app/migrations"
	platformdb "github.com/rebeccapanel/rebecca/internal/platform/db"
)

func TestConcurrentServiceCompositeReplacements(t *testing.T) {
	rawURL := os.Getenv("REBECCA_TEST_DATABASE_URL")
	if rawURL == "" {
		t.Skip("REBECCA_TEST_DATABASE_URL is not set")
	}
	pool, err := platformdb.Open(rawURL)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.DB.Close()
	if pool.Dialect != "mysql" && pool.Dialect != "mariadb" {
		t.Skip("requires InnoDB repeatable read")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	if err := migrations.RunMigrations(ctx, pool.DB, pool.Dialect); err != nil {
		t.Fatal(err)
	}
	s := &Server{db: pool.DB, dialect: pool.Dialect}
	insert := func(query string, args ...any) int64 {
		t.Helper()
		result, err := s.db.ExecContext(ctx, query, args...)
		if err != nil {
			t.Fatal(err)
		}
		id, err := result.LastInsertId()
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	tag := fmt.Sprintf("composite_%d", time.Now().UnixNano())
	insert("INSERT INTO inbounds (tag) VALUES (?)", tag)
	defer s.db.Exec("DELETE FROM inbounds WHERE tag = ?", tag)
	config := fmt.Sprintf(`{"inbounds":[{"tag":%q,"protocol":"vless","port":443}]}`, tag)
	nodeID := insert(`INSERT INTO nodes (name, address, port, api_port, xray_config_mode, xray_config)
		VALUES (?, '192.0.2.1', 62050, 62051, 'custom', ?)`, tag, config)
	defer s.db.Exec("DELETE FROM nodes WHERE id = ?", nodeID)
	defer s.db.Exec("DELETE FROM hosts WHERE inbound_tag = ?", tag)
	const addHost = "INSERT INTO hosts (inbound_tag, remark, address) VALUES (?, 'edge', ?)"
	a, b := insert(addHost, tag, "a.example"), insert(addHost, tag, "b.example")
	id := insert("INSERT INTO services (name) VALUES (?)", tag)
	defer s.db.Exec("DELETE FROM services WHERE id = ?", id)
	insert("INSERT INTO service_hosts (service_id, host_id) VALUES (?, ?), (?, ?)", id, a, id, b)

	replace := func(tx *sql.Tx, name string) error {
		payload := serviceWritePayload{CompositeHosts: []compositehost.Group{{
			Name: name, Strategy: compositehost.StrategyRandom,
			Members: []compositehost.Member{
				{HostID: a, Mode: "pairs", Pairs: []compositehost.Pair{{Address: "a.example"}}},
				{HostID: b, Mode: "inherit"},
			},
		}}}
		if err := s.lockServiceTx(ctx, tx, id); err != nil {
			return err
		}
		if err := s.validateServiceWriteTx(ctx, tx, payload, false); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "UPDATE services SET updated_at = CURRENT_TIMESTAMP WHERE id = ?", id); err != nil {
			return err
		}
		return replaceServiceCompositesTx(ctx, tx, id, payload.CompositeHosts)
	}
	first, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Rollback()
	if err := replace(first, "first"); err != nil {
		t.Fatal(err)
	}
	// With a plain existence check the second transaction would take a
	// snapshot here, wait at UPDATE, then delete only the first group's members.
	commitWithWaitingWriter(t, ctx, s, first, func(tx *sql.Tx) error { return replace(tx, "second") })
	got, err := compositehost.List(ctx, s.db, id)
	if err != nil || len(got) != 1 || got[0].Name != "second" || len(got[0].Members) != 2 {
		t.Fatalf("expected one complete replacement, got %+v: %v", got, err)
	}

	// An editor replacing all hosts of an inbound must see a concurrently
	// committed selection, even when the edited host is omitted (deletion).
	writer, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Rollback()
	if err := replace(writer, "third"); err != nil {
		t.Fatal(err)
	}
	commitWithWaitingWriter(t, ctx, s, writer, func(tx *sql.Tx) error {
		if err := lockEditedHostsTx(ctx, tx, []string{tag}, map[int64]bool{b: true}); err != nil {
			return err
		}
		groups, err := compositehost.List(ctx, tx, id)
		if err != nil {
			return err
		}
		if len(groups) != 1 || groups[0].Name != "third" {
			return fmt.Errorf("host editor saw stale groups: %+v", groups)
		}
		return nil
	})
}

func commitWithWaitingWriter(t *testing.T, ctx context.Context, s *Server, first *sql.Tx, write func(*sql.Tx) error) {
	t.Helper()
	started, done := make(chan struct{}), make(chan error, 1)
	go func() {
		done <- s.withTx(ctx, func(tx *sql.Tx) error {
			close(started)
			return write(tx)
		})
	}()
	select {
	case <-started:
	case err := <-done:
		t.Fatalf("second writer failed to start: %v", err)
	}
	select {
	case err := <-done:
		t.Fatalf("second writer finished before commit: %v", err)
	case <-time.After(100 * time.Millisecond):
	}
	if err := first.Commit(); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}
