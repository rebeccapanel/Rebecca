package webhook

import (
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	_ "modernc.org/sqlite"
)

func newTestRepo(t *testing.T) Repository {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	_, err = db.Exec(`CREATE TABLE webhook_events (
		id INTEGER PRIMARY KEY,
		action VARCHAR(64) NOT NULL,
		username VARCHAR(128) NULL,
		payload TEXT NOT NULL,
		status VARCHAR(16) NOT NULL DEFAULT 'pending',
		attempts INTEGER NOT NULL DEFAULT 0,
		last_error TEXT NULL,
		enqueued_at DATETIME NOT NULL,
		send_at DATETIME NOT NULL,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL
	)`)
	if err != nil {
		t.Fatal(err)
	}
	return NewRepository(db, "sqlite")
}

func countByStatus(t *testing.T, repo Repository, status string) int {
	t.Helper()
	var count int
	if err := repo.db.QueryRow(`SELECT COUNT(*) FROM webhook_events WHERE status = ?`, status).Scan(&count); err != nil {
		t.Fatal(err)
	}
	return count
}

func TestDispatcherDeliversBatchAndMarksSent(t *testing.T) {
	repo := newTestRepo(t)
	ctx := context.Background()

	if err := repo.Enqueue(ctx, Event{Action: ActionUserCreated, Username: "alice", By: "admin", User: map[string]any{"username": "alice"}}); err != nil {
		t.Fatal(err)
	}
	if err := repo.Enqueue(ctx, Event{Action: ActionUserDeleted, Username: "bob", By: "admin"}); err != nil {
		t.Fatal(err)
	}

	var (
		mu       sync.Mutex
		received []map[string]any
		gotSec   string
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotSec = r.Header.Get("x-webhook-secret")
		body, _ := io.ReadAll(r.Body)
		var batch []map[string]any
		_ = json.Unmarshal(body, &batch)
		mu.Lock()
		received = batch
		mu.Unlock()
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	d := NewDispatcher(repo, Config{Addresses: []string{srv.URL}, Secret: "s3cr3t"})
	if err := d.Dispatch(ctx); err != nil {
		t.Fatalf("dispatch: %v", err)
	}

	if len(received) != 2 {
		t.Fatalf("expected 2 events delivered, got %d", len(received))
	}
	if received[0]["action"] != "user_created" || received[0]["username"] != "alice" {
		t.Fatalf("unexpected first event: %#v", received[0])
	}
	if tries, ok := received[0]["tries"].(float64); !ok || tries != 1 {
		t.Fatalf("expected tries=1, got %#v", received[0]["tries"])
	}
	if gotSec != "s3cr3t" {
		t.Fatalf("expected webhook secret header, got %q", gotSec)
	}
	if sent := countByStatus(t, repo, "sent"); sent != 2 {
		t.Fatalf("expected 2 sent, got %d", sent)
	}
}

func TestDispatcherReschedulesOnFailure(t *testing.T) {
	repo := newTestRepo(t)
	ctx := context.Background()
	if err := repo.Enqueue(ctx, Event{Action: ActionUserCreated, Username: "alice"}); err != nil {
		t.Fatal(err)
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	d := NewDispatcher(repo, Config{Addresses: []string{srv.URL}, MaxRetries: 3, RetryInterval: time.Minute})
	if err := d.Dispatch(ctx); err == nil {
		t.Fatal("expected dispatch error on failure")
	}

	if pending := countByStatus(t, repo, "pending"); pending != 1 {
		t.Fatalf("expected event to stay pending, got %d", pending)
	}
	var attempts int
	if err := repo.db.QueryRow(`SELECT attempts FROM webhook_events WHERE id = 1`).Scan(&attempts); err != nil {
		t.Fatal(err)
	}
	if attempts != 1 {
		t.Fatalf("expected attempts=1, got %d", attempts)
	}
}

func TestDispatcherMarksFailedAfterMaxRetries(t *testing.T) {
	repo := newTestRepo(t)
	ctx := context.Background()
	if err := repo.Enqueue(ctx, Event{Action: ActionUserCreated, Username: "alice"}); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer srv.Close()

	// MaxRetries=1: a single failed attempt should mark the event failed.
	d := NewDispatcher(repo, Config{Addresses: []string{srv.URL}, MaxRetries: 1, RetryInterval: time.Millisecond})
	_ = d.Dispatch(ctx)

	if failed := countByStatus(t, repo, "failed"); failed != 1 {
		t.Fatalf("expected 1 failed event, got %d", failed)
	}
}

func TestDispatcherDisabledWhenNoAddresses(t *testing.T) {
	repo := newTestRepo(t)
	d := NewDispatcher(repo, Config{})
	if d.Enabled() {
		t.Fatal("dispatcher should be disabled with no addresses")
	}
	if err := d.Dispatch(context.Background()); err != nil {
		t.Fatalf("disabled dispatch should be a no-op, got %v", err)
	}
}

func TestDispatcherSucceedsIfAnyEndpointAccepts(t *testing.T) {
	repo := newTestRepo(t)
	ctx := context.Background()
	if err := repo.Enqueue(ctx, Event{Action: ActionUserCreated, Username: "alice"}); err != nil {
		t.Fatal(err)
	}
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer bad.Close()
	good := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer good.Close()

	d := NewDispatcher(repo, Config{Addresses: []string{bad.URL, good.URL}})
	if err := d.Dispatch(ctx); err != nil {
		t.Fatalf("dispatch should succeed when one endpoint accepts: %v", err)
	}
	if sent := countByStatus(t, repo, "sent"); sent != 1 {
		t.Fatalf("expected 1 sent, got %d", sent)
	}
}

func TestDispatcherKeepsEventIDsAcrossRetriesAndUpgrade(t *testing.T) {
	repo := newTestRepo(t)
	ctx := context.Background()
	const userID int64 = 9007199254740993
	err := repo.Enqueue(ctx, Event{
		Action: ActionUserUpdated, UserID: userID, Username: "new_name", PreviousUsername: "old_name",
		Extra: map[string]any{"event_id": "ignored", "details": "kept"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.Enqueue(ctx, Event{Action: ActionAdminCreated, Username: "admin"}); err != nil {
		t.Fatal(err)
	}

	// Simulate rows that were already queued before event_id was added.
	const legacy = `{"action":"user_created","username":"legacy","tries":0}`
	for range 2 {
		ts := dbTime(time.Now())
		_, err := repo.db.Exec(`
INSERT INTO webhook_events (action, username, payload, enqueued_at, send_at, created_at, updated_at)
VALUES ('user_created', 'legacy', ?, ?, ?, ?, ?)`, legacy, ts, ts, ts, ts)
		if err != nil {
			t.Fatal(err)
		}
	}

	type notification struct {
		EventID          string `json:"event_id"`
		Action           Action `json:"action"`
		UserID           *int64 `json:"user_id"`
		Username         string `json:"username"`
		PreviousUsername string `json:"previous_username"`
		Tries            int    `json:"tries"`
		Details          string `json:"details"`
	}
	batches := make(chan []notification, 2)
	var attempts atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var batch []notification
		if err := json.NewDecoder(r.Body).Decode(&batch); err != nil {
			t.Errorf("decode webhook: %v", err)
		}
		batches <- batch
		if attempts.Add(1) == 1 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	cfg := Config{Addresses: []string{srv.URL}}
	if err := NewDispatcher(repo, cfg).Dispatch(ctx); err == nil {
		t.Fatal("expected the first delivery to fail")
	}
	if _, err := repo.db.Exec("UPDATE webhook_events SET send_at = ?", dbTime(time.Now())); err != nil {
		t.Fatal(err)
	}
	// A new dispatcher has no in-memory state from the first attempt.
	if err := NewDispatcher(NewRepository(repo.db, "sqlite"), cfg).Dispatch(ctx); err != nil {
		t.Fatalf("retry delivery: %v", err)
	}
	first, second := <-batches, <-batches
	if len(first) != 4 || len(second) != len(first) {
		t.Fatalf("unexpected batch sizes: first=%d second=%d", len(first), len(second))
	}
	seen := make(map[string]bool)
	for i, sent := range first {
		if _, err := uuid.Parse(sent.EventID); err != nil || seen[sent.EventID] {
			t.Fatalf("invalid or duplicate event ID %q: %v", sent.EventID, err)
		}
		seen[sent.EventID] = true
		if first[i].EventID != second[i].EventID || sent.Tries != 1 || second[i].Tries != 2 {
			t.Fatalf("retry changed event identity or counters: %#v -> %#v", sent, second[i])
		}
	}
	for _, batch := range [][]notification{first, second} {
		got := batch[0]
		if got.UserID == nil || *got.UserID != userID || got.Action != ActionUserUpdated ||
			got.Username != "new_name" || got.PreviousUsername != "old_name" || got.Details != "kept" {
			t.Fatalf("rename payload changed: %#v", got)
		}
		for _, other := range batch[1:] {
			if other.UserID != nil || other.PreviousUsername != "" {
				t.Fatalf("event gained an unexpected user identity: %#v", other)
			}
		}
	}
	if sent := countByStatus(t, repo, "sent"); sent != 4 {
		t.Fatalf("expected all four events marked sent, got %d", sent)
	}
}
