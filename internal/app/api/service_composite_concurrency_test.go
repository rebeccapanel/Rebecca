package api

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/rebeccapanel/rebecca/internal/app/compositehost"
	"github.com/rebeccapanel/rebecca/internal/app/migrations"
	userapp "github.com/rebeccapanel/rebecca/internal/app/user"
	"github.com/rebeccapanel/rebecca/internal/app/xrayconfig"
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
	// platformdb.Open caches this pool for the lifetime of the test process.
	if pool.Dialect != "mysql" && pool.Dialect != "mariadb" {
		t.Skip("requires InnoDB repeatable read")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	if err := migrations.RunMigrations(ctx, pool.DB, pool.Dialect); err != nil {
		t.Fatal(err)
	}
	s := &Server{db: pool.DB, dialect: pool.Dialect}
	t.Run("reader sees one service version", func(t *testing.T) {
		f := newConcurrentCompositeService(t, ctx, s)
		tx, err := xrayconfig.BeginConfigRead(ctx, s.db, s.dialect)
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback()
		if _, err := serviceBaseTx(ctx, tx, f.serviceID); err != nil {
			t.Fatal(err)
		}
		// The writer must be able to commit while the reader continues to
		// see an empty group list, even on a READ COMMITTED server.
		if err := f.pendingGroup(t, "new").Commit(); err != nil {
			t.Fatal(err)
		}
		detail, err := serviceDetailTx(ctx, tx, f.serviceID, true)
		if err != nil {
			t.Fatal(err)
		}
		if detail.CompositeHosts == nil || len(*detail.CompositeHosts) != 0 {
			t.Fatal("snapshot includes a group committed after the first read")
		}
		f.assertGroup(t, "new")
	})
	t.Run("service and host edits", func(t *testing.T) {
		f := newConcurrentCompositeService(t, ctx, s)
		first := f.pendingGroup(t, "first")
		// With a plain existence check the second transaction would take a
		// snapshot here, wait at UPDATE, then delete only the first group's members.
		done := waitingCompositeWriter(t, func() error {
			return s.withTx(ctx, func(tx *sql.Tx) error { return f.replace(tx, "second") })
		})
		if err := first.Commit(); err != nil {
			t.Fatal(err)
		}
		if err := <-done; err != nil {
			t.Fatal(err)
		}
		f.assertGroup(t, "second")

		// A host editor must see memberships committed while waiting for the lock.
		writer := f.pendingGroup(t, "third")
		done = waitingCompositeWriter(t, func() error {
			tx, err := xrayconfig.BeginConfigWrite(ctx, s.db, s.dialect)
			if err != nil {
				return err
			}
			defer tx.Rollback()
			groups, err := compositehost.List(ctx, tx, f.serviceID)
			if err != nil {
				return err
			}
			if len(groups) != 1 || groups[0].Name != "third" {
				return fmt.Errorf("host editor saw stale groups: %+v", groups)
			}
			return nil
		})
		if err := writer.Commit(); err != nil {
			t.Fatal(err)
		}
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	})

	t.Run("host edit after inbound deletion", func(t *testing.T) {
		f := newConcurrentCompositeService(t, ctx, s)
		var done <-chan error
		err := f.mutateConfig("", func(context.Context, *sql.Tx, xrayconfig.Mutation) error {
			req := httptest.NewRequestWithContext(ctx, http.MethodPut, "/api/hosts", nil)
			done = waitingCompositeWriter(t, func() error {
				_, err := s.modifyHosts(req, map[string][]hostPayload{f.tag: nil})
				return err
			})
			return nil
		})
		if err != nil || done == nil {
			t.Fatalf("delete inbound: %v", err)
		}
		var status statusError
		if err := <-done; !errors.As(err, &status) || status.status != http.StatusBadRequest || !strings.Contains(status.detail, f.tag) {
			t.Fatalf("expected deleted inbound to be rejected, got %v", err)
		}
		var count int
		if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM inbounds WHERE tag = ?", f.tag).Scan(&count); err != nil || count != 0 {
			t.Fatalf("deleted inbound recreated: count=%d, err=%v", count, err)
		}
	})

	// Both members inherit all ports. The expanded list exceeds the group cap.
	var ports []string
	for i := range compositehost.MaxOutbounds/2 + 1 {
		ports = append(ports, itoa(int64(8000+i)))
	}
	for _, tc := range []struct {
		name, port string
		wantHosts  int
	}{
		{"DeleteInbound", "", 0},
		{"SaveTargetRawConfig", strings.Join(ports, ","), 2},
	} {
		t.Run(tc.name+"/group first", func(t *testing.T) {
			f := newConcurrentCompositeService(t, ctx, s)
			first := f.pendingGroup(t, "pool")
			done := waitingCompositeWriter(t, func() error { return f.mutateConfig(tc.port, nil) })
			if err := first.Commit(); err != nil {
				t.Fatal(err)
			}
			if err := <-done; !errors.Is(err, compositehost.ErrInvalid) || !strings.Contains(err.Error(), "pool") {
				t.Fatalf("expected a dependency conflict, got %v", err)
			}
			f.assertGroup(t, "pool")
			f.assertConfig(t, "443", 2, 0)
		})

		t.Run(tc.name+"/config first", func(t *testing.T) {
			f := newConcurrentCompositeService(t, ctx, s)
			var done <-chan error
			// The recorder runs after validation, while config writes are uncommitted.
			err := f.mutateConfig(tc.port, func(context.Context, *sql.Tx, xrayconfig.Mutation) error {
				done = waitingCompositeWriter(t, func() error {
					return s.withTx(ctx, func(tx *sql.Tx) error { return f.replace(tx, "pool") })
				})
				return nil
			})
			if err != nil || done == nil {
				t.Fatalf("expected config mutation to be recorded and committed, got %v", err)
			}
			var status statusError
			if err := <-done; !errors.As(err, &status) || status.status != http.StatusBadRequest || !strings.Contains(status.detail, "pool") {
				t.Fatalf("expected group rejection after config commit, got %v", err)
			}
			f.assertGroup(t, "")
			f.assertConfig(t, tc.port, tc.wantHosts, 1)
		})
	}
}

type concurrentCompositeService struct {
	ctx                     context.Context
	s                       *Server
	tag                     string
	serviceID, nodeID, a, b int64
}

func newConcurrentCompositeService(t *testing.T, ctx context.Context, s *Server) concurrentCompositeService {
	t.Helper()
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
	cleanup := func(query string, arg any) {
		t.Cleanup(func() {
			if _, err := s.db.Exec(query, arg); err != nil {
				t.Errorf("cleanup: %v", err)
			}
		})
	}
	tag := fmt.Sprintf("composite_%d", time.Now().UnixNano())
	insert("INSERT INTO inbounds (tag) VALUES (?)", tag)
	cleanup("DELETE FROM inbounds WHERE tag = ?", tag)
	config := fmt.Sprintf(`{"inbounds":[{"tag":%q,"protocol":"vless","port":443}],"outbounds":[{"tag":"DIRECT","protocol":"freedom"}]}`, tag)
	nodeID := insert(`INSERT INTO nodes (name, address, port, api_port, xray_config_mode, xray_config)
		VALUES (?, '192.0.2.1', 62050, 62051, 'custom', ?)`, tag, config)
	cleanup("DELETE FROM nodes WHERE id = ?", nodeID)
	cleanup("DELETE FROM node_operations WHERE node_id = ?", nodeID)
	cleanup("DELETE FROM hosts WHERE inbound_tag = ?", tag)
	const addHost = "INSERT INTO hosts (inbound_tag, remark, address) VALUES (?, 'edge', ?)"
	a, b := insert(addHost, tag, "a.example"), insert(addHost, tag, "b.example")
	id := insert("INSERT INTO services (name) VALUES (?)", tag)
	cleanup("DELETE FROM services WHERE id = ?", id)
	insert("INSERT INTO service_hosts (service_id, host_id) VALUES (?, ?), (?, ?)", id, a, id, b)
	return concurrentCompositeService{ctx: ctx, s: s, tag: tag, serviceID: id, nodeID: nodeID, a: a, b: b}
}

func (f concurrentCompositeService) replace(tx *sql.Tx, name string) error {
	payload := serviceWritePayload{CompositeHosts: []compositehost.Group{{
		Name: name, Strategy: compositehost.StrategyRandom,
		Members: []compositehost.Member{
			{HostID: f.a, Mode: "pairs", Pairs: []compositehost.Pair{{Address: "a.example"}}},
			{HostID: f.b, Mode: "inherit"},
		},
	}}}
	if err := f.s.lockServiceTx(f.ctx, tx, f.serviceID); err != nil {
		return err
	}
	if err := f.s.validateServiceWriteTx(f.ctx, tx, payload, false); err != nil {
		return err
	}
	if _, err := tx.ExecContext(f.ctx, "UPDATE services SET updated_at = CURRENT_TIMESTAMP WHERE id = ?", f.serviceID); err != nil {
		return err
	}
	return replaceServiceCompositesTx(f.ctx, tx, f.serviceID, payload.CompositeHosts)
}

func (f concurrentCompositeService) pendingGroup(t *testing.T, name string) *sql.Tx {
	t.Helper()
	tx, err := f.s.db.BeginTx(f.ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tx.Rollback() })
	if err := f.replace(tx, name); err != nil {
		t.Fatal(err)
	}
	return tx
}

func (f concurrentCompositeService) mutateConfig(port string, recorder xrayconfig.MutationRecorder) error {
	repo := xrayconfig.NewRepository(f.s.db, f.s.dialect, xrayconfig.Options{
		MutationRecorder: recorder,
		ValidateCompositeHosts: func(ctx context.Context, tx *sql.Tx) error {
			return userapp.ValidateCompositeHostsTx(ctx, tx, nil)
		},
	})
	if port == "" {
		_, err := repo.DeleteInbound(f.ctx, f.tag)
		return err
	}
	_, err := repo.SaveTargetRawConfig(f.ctx, xrayconfig.NodeTargetID(f.nodeID), map[string]any{
		"inbounds":  []any{map[string]any{"tag": f.tag, "protocol": "vless", "port": port}},
		"outbounds": []any{map[string]any{"tag": "DIRECT", "protocol": "freedom"}},
	})
	return err
}

func (f concurrentCompositeService) assertGroup(t *testing.T, name string) {
	t.Helper()
	got, err := compositehost.List(f.ctx, f.s.db, f.serviceID)
	if err != nil {
		t.Fatal(err)
	}
	if name == "" && len(got) == 0 {
		return
	}
	if len(got) != 1 || got[0].Name != name || len(got[0].Members) != 2 || got[0].Members[0].HostID != f.a || got[0].Members[1].HostID != f.b {
		t.Fatalf("expected group %q, got %+v", name, got)
	}
}

func (f concurrentCompositeService) assertConfig(t *testing.T, port string, hosts, queued int) {
	t.Helper()
	var gotPort string
	var gotHosts, gotQueued int
	err := f.s.db.QueryRowContext(f.ctx, `SELECT COALESCE(JSON_UNQUOTE(JSON_EXTRACT(xray_config,'$.inbounds[0].port')), ''),
		(SELECT COUNT(*) FROM service_hosts WHERE service_id = ?),
		(SELECT COUNT(*) FROM node_operations WHERE node_id = ?)
		FROM nodes WHERE id = ?`, f.serviceID, f.nodeID, f.nodeID).Scan(&gotPort, &gotHosts, &gotQueued)
	if err != nil {
		t.Fatal(err)
	}
	if gotPort != port || gotHosts != hosts || gotQueued != queued {
		t.Fatalf("got port=%q, hosts=%d, queued=%d; want %q, %d, %d", gotPort, gotHosts, gotQueued, port, hosts, queued)
	}
}

func waitingCompositeWriter(t *testing.T, write func() error) <-chan error {
	t.Helper()
	started, done := make(chan struct{}), make(chan error, 1)
	go func() {
		close(started)
		done <- write()
	}()
	<-started
	select {
	case err := <-done:
		t.Fatalf("second writer finished before commit: %v", err)
	case <-time.After(100 * time.Millisecond):
	}
	return done
}
