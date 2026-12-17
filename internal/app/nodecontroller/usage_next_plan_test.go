package nodecontroller

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	"github.com/rebeccapanel/rebecca/internal/app/migrations"
	_ "modernc.org/sqlite"
)

func TestUsageNextPlanAddsRemainingTrafficOnlyWhenAsked(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", "file:"+filepath.Join(t.TempDir(), "next-plan.db")+"?_pragma=busy_timeout(30000)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := migrations.RunMigrations(ctx, db, "sqlite"); err != nil {
		t.Fatal(err)
	}
	expired := time.Now().Add(-time.Hour).Unix()
	if _, err := db.ExecContext(ctx, `
INSERT INTO users (id, username, status, used_traffic, data_limit, expire, created_at) VALUES
  (1, 'plain', 'active', 30, 100, ?, '2026-01-01 00:00:00'),
  (2, 'carry', 'active', 30, 100, ?, '2026-01-01 00:00:00');
INSERT INTO next_plans (user_id, position, data_limit, add_remaining_traffic, fire_on_either, increase_data_limit, start_on_first_connect, trigger_on) VALUES
  (1, 0, 500, 0, 0, 0, 0, 'expire'),
  (2, 0, 500, 1, 0, 0, 0, 'expire');`, expired, expired); err != nil {
		t.Fatal(err)
	}

	repo := NewRepository(db, "sqlite")
	if err := repo.PersistCollectedUsage(ctx, NodeRow{ID: 7, UsageCoefficient: 1}, []UserUsageDelta{{UserID: 1, Value: 10}, {UserID: 2, Value: 10}}, nil); err != nil {
		t.Fatal(err)
	}

	assertInt64(t, db, `SELECT data_limit FROM users WHERE id = 1`, 500)
	assertInt64(t, db, `SELECT data_limit FROM users WHERE id = 2`, 560)
	assertInt64(t, db, `SELECT COUNT(*) FROM next_plans`, 0)
}
