package user

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	adminapp "github.com/rebeccapanel/rebecca/internal/app/admin"
	"github.com/rebeccapanel/rebecca/internal/app/migrations"
	platformdb "github.com/rebeccapanel/rebecca/internal/platform/db"
)

func TestOnHoldTimeoutIsStoredInTheColumnForm(t *testing.T) {
	ctx := context.Background()
	databaseURL := os.Getenv("REBECCA_TEST_DATABASE_URL")
	external := databaseURL != ""
	if !external {
		databaseURL = "sqlite:///" + filepath.Join(t.TempDir(), "hold.db")
	}
	pool, err := platformdb.Open(databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	if !external {
		// Open caches the pool of an external URL for the other tests.
		t.Cleanup(func() { _ = pool.DB.Close() })
	}
	db := pool.DB
	if err := migrations.RunMigrations(ctx, db, pool.Dialect); err != nil {
		t.Fatal(err)
	}

	id := time.Now().UnixNano() % 1_000_000_000
	tag := fmt.Sprintf("hold_%d", id)
	t.Cleanup(func() {
		_, _ = db.Exec("DELETE FROM users WHERE service_id = ?", id)
		_, _ = db.Exec("DELETE FROM service_hosts WHERE service_id = ?", id)
		_, _ = db.Exec("DELETE FROM services WHERE id = ?", id)
		_, _ = db.Exec("DELETE FROM hosts WHERE id = ?", id)
		_, _ = db.Exec("DELETE FROM inbounds WHERE tag = ?", tag)
	})
	for _, insert := range []struct {
		query string
		args  []any
	}{
		{"INSERT INTO inbounds (tag) VALUES (?)", []any{tag}},
		{"INSERT INTO hosts (id, remark, address, inbound_tag) VALUES (?, 'hold', '127.0.0.1', ?)", []any{id, tag}},
		{"INSERT INTO services (id, name) VALUES (?, ?)", []any{id, tag}},
		{"INSERT INTO service_hosts (service_id, host_id) VALUES (?, ?)", []any{id, id}},
	} {
		if _, err := db.ExecContext(ctx, insert.query, insert.args...); err != nil {
			t.Fatal(err)
		}
	}

	service := NewService(NewRepository(db, pool.Dialect))
	admin := adminapp.Admin{Role: adminapp.RoleFullAccess}
	for i, tc := range []struct {
		value string
		want  string
	}{
		{"2027-01-21T21:18:25Z", "2027-01-21 21:18:25"},
		{"2027-01-21T21:18:25+03:30", "2027-01-21 17:48:25"},
		{"2027-01-21T21:18:25.123456Z", "2027-01-21 21:18:25"},
		{"2027-01-21 21:18:25.000000", "2027-01-21 21:18:25"},
		{" 2027-01-21 21:18:25 ", "2027-01-21 21:18:25"},
		{"2027-01-21 21:18:25+03:30", "2027-01-21 17:48:25"},
		{"2027-01-21T21:18Z", "2027-01-21 21:18:00"},
		{"2027-01-21T21:18", "2027-01-21 21:18:00"},
		{"2027-01-21 21:18", "2027-01-21 21:18:00"},
		{"2027-01-21", "2027-01-21 00:00:00"},
		{"", ""},
		{"tomorrow", "invalid"},
		{"2027-02-30 00:00:00", "invalid"},
	} {
		t.Run(tc.value, func(t *testing.T) {
			hold := fmt.Sprintf(`"status":"on_hold","on_hold_expire_duration":3600,"on_hold_timeout":%q`, tc.value)
			created := fmt.Sprintf("%s_%d", tag, i)
			_, createErr := service.CreateUser(ctx, admin, []byte(fmt.Sprintf(`{"username":%q,"service_id":%d,%s}`, created, id, hold)))

			updated := created + "_put"
			if _, err := service.CreateUser(ctx, admin, []byte(fmt.Sprintf(`{"username":%q,"service_id":%d}`, updated, id))); err != nil {
				t.Fatal(err)
			}
			_, updateErr := service.UpdateUser(ctx, admin, updated, []byte("{"+hold+"}"))

			if tc.want == "invalid" {
				want := MutationError{Status: 400, Detail: "Invalid on_hold_timeout format"}
				if createErr != want || updateErr != want {
					t.Fatalf("create error = %v, update error = %v, want %v", createErr, updateErr, want)
				}
				return
			}
			if createErr != nil || updateErr != nil {
				t.Fatalf("create error = %v, update error = %v", createErr, updateErr)
			}
			for _, username := range []string{created, updated} {
				var stored string
				if err := db.QueryRowContext(ctx, "SELECT COALESCE(CAST(on_hold_timeout AS CHAR), '') FROM users WHERE username = ?", username).Scan(&stored); err != nil {
					t.Fatal(err)
				}
				if stored != tc.want {
					t.Fatalf("%s: stored %q, want %q", username, stored, tc.want)
				}
			}
		})
	}
}
