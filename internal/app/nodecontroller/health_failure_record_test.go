package nodecontroller

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/rebeccapanel/rebecca/internal/app/migrations"
	_ "modernc.org/sqlite"
)

func TestHealthFailureIsRecordedAfterTheCheckTimedOut(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", "file:"+filepath.Join(t.TempDir(), "health-timeout.db")+"?_pragma=busy_timeout(30000)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := migrations.RunMigrations(ctx, db, "sqlite"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO nodes (id, name, address, port, api_port, status, message) VALUES (1, 'n1', '127.0.0.1', 62050, 62051, 'connected', 'ok')`); err != nil {
		t.Fatal(err)
	}
	controller := NewController(NewRepository(db, "sqlite"))
	controller.control = &ControlManager{repo: controller.repo}

	expired, cancel := context.WithTimeout(ctx, time.Nanosecond)
	defer cancel()
	<-expired.Done()

	if _, current := controller.lockCurrentTransportResult(expired, NodeRow{ID: 1}, nil); current {
		t.Fatal("an expired check context cannot take the node lock")
	}
	for attempt := 0; attempt < nodeHealthFailureThreshold; attempt++ {
		controller.recordHealthFailureIfCurrent(expired, NodeRow{ID: 1}, nil, 1, errors.New("context deadline exceeded"))
	}
	assertRepositoryString(t, db, `SELECT status FROM nodes WHERE id = 1`, "error")
}
