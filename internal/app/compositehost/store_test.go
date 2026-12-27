package compositehost

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"reflect"
	"testing"

	"github.com/rebeccapanel/rebecca/internal/app/migrations"
	platformdb "github.com/rebeccapanel/rebecca/internal/platform/db"
	_ "modernc.org/sqlite"
)

func TestStoreExternalDatabase(t *testing.T) {
	rawURL := os.Getenv("REBECCA_TEST_DATABASE_URL")
	if rawURL == "" {
		t.Skip("REBECCA_TEST_DATABASE_URL is not set")
	}
	pool, err := platformdb.Open(rawURL)
	if err != nil {
		t.Fatal(err)
	}
	// platformdb.Open caches this pool for the lifetime of the test process.
	ctx := t.Context()
	if err := migrations.RunMigrations(ctx, pool.DB, pool.Dialect); err != nil {
		t.Fatal(err)
	}
	tx, err := pool.DB.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, "INSERT INTO services (name) VALUES (?)", t.Name())
	if err != nil {
		t.Fatal(err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}
	group := Group{Name: "اروپا", Strategy: StrategyLeastLoad, ShowMembersInXray: true,
		FallbackHostID: new(int64(8)), Members: []Member{
			{HostID: 8, Mode: ModePairs, Pairs: []Pair{{Address: "a", SNI: "x"}}},
			{HostID: 3, Mode: ModeInherit},
		}}
	if err := ReplaceTx(ctx, tx, id, []Group{group}, storeHostOptions()); err != nil {
		t.Fatal(err)
	}
	got, err := List(ctx, tx, id)
	if err != nil || len(got) != 1 || got[0].ID == nil || !got[0].ShowMembersInXray ||
		got[0].Name != group.Name || !reflect.DeepEqual(got[0].Members, group.Members) {
		t.Fatalf("round trip: %+v, %v", got, err)
	}
	// MySQL may report zero affected rows for identical updates.
	if err := ReplaceTx(ctx, tx, id, got, storeHostOptions()); err != nil {
		t.Fatal(err)
	}
	if err := ReplaceTx(ctx, tx, id, []Group{}, nil); err != nil {
		t.Fatal(err)
	}
	if got, err := List(ctx, tx, id); err != nil || len(got) != 0 {
		t.Fatalf("clear: %+v, %v", got, err)
	}
}

func newStoreDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	db.SetMaxOpenConns(1)
	if err := migrations.RunMigrations(t.Context(), db, "sqlite"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`PRAGMA foreign_keys = ON;
INSERT INTO services (id, name) VALUES (10, 'first'), (20, 'second')`); err != nil {
		t.Fatal(err)
	}
	return db
}

func storeHostOptions() map[int64]HostOptions {
	return map[int64]HostOptions{
		3: {Addresses: []string{"d"}, PortCount: 1},
		4: {Addresses: []string{"a", "c"}, SNIs: []string{"x", "z"}, PortCount: 1},
		7: {Addresses: []string{"e"}, PortCount: 1},
		8: {Addresses: []string{"a", "b"}, SNIs: []string{"x", "y"}, PortCount: 1},
	}
}

func storeGroups(t *testing.T, db *sql.DB, serviceID int64, groups []Group) []Group {
	t.Helper()
	ctx := t.Context()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	var hosts map[int64]HostOptions
	if len(groups) > 0 {
		hosts = storeHostOptions()
	}
	if err := ReplaceTx(ctx, tx, serviceID, groups, hosts); err != nil {
		t.Fatal(err)
	}
	got, err := List(ctx, tx, serviceID)
	if err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	return got
}

type countingQuerier struct {
	Querier
	queries int
}

func (q *countingQuerier) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	q.queries++
	return q.Querier.QueryContext(ctx, query, args...)
}

func TestStoreReplaceAndList(t *testing.T) {
	db := newStoreDB(t)
	ctx := t.Context()
	want := []Group{
		{Name: "اول", Strategy: StrategyRandom, Monitoring: Monitoring{Enabled: new(false)}, OtherClients: OtherExpand,
			Members: []Member{{HostID: 8, Mode: ModeInherit}, {HostID: 3, Mode: ModeInherit}}},
		{Name: "Auto", Strategy: StrategyLeastLoad, FallbackHostID: new(int64(8)), ShowMembersInXray: true, OtherClients: OtherOmit,
			Monitoring: Monitoring{Enabled: new(true), URL: "https://probe.example/", IntervalSeconds: new(30), Sampling: new(4), TimeoutSeconds: new(5)},
			Members: []Member{
				{HostID: 8, Mode: ModePairs, Pairs: []Pair{{Address: "b", SNI: "y"}, {Address: "a", SNI: "x"}}},
				{HostID: 4, Mode: ModeProduct, Addresses: []string{"c", "a"}, SNIs: []string{"z", "x"}},
			}},
	}
	other := storeGroups(t, db, 20, want[:1])
	got := storeGroups(t, db, 10, want)
	if len(got) != 2 || got[0].ID == nil || got[1].ID == nil || *got[0].ID == *got[1].ID {
		t.Fatalf("expected two generated IDs: %+v", got)
	}
	if want[0].ID != nil || want[1].ID != nil {
		t.Fatal("replacement modified the input")
	}
	want[0].ID, want[1].ID = got[0].ID, got[1].ID
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("round trip: got %+v, want %+v", got, want)
	}
	var groupSort, memberSort int
	var options string
	if err := db.QueryRow(`SELECT g.sort, m.sort, m.options FROM service_composite_hosts g
JOIN service_composite_host_members m ON m.composite_id = g.id WHERE g.id = ? AND m.host_id = 3`, *got[0].ID).
		Scan(&groupSort, &memberSort, &options); err != nil {
		t.Fatal(err)
	}
	if groupSort != 0 || memberSort != 1 || options != "{}" {
		t.Fatalf("unexpected stored order or inherit options: %d, %d, %s", groupSort, memberSort, options)
	}

	want[0], want[1] = want[1], want[0]
	want[0].Name = "Renamed"
	want[0].FallbackHostID = nil
	want[0].Members[0], want[0].Members[1] = want[0].Members[1], want[0].Members[0]
	if got = storeGroups(t, db, 10, want); !reflect.DeepEqual(got, want) {
		t.Fatalf("reorder: got %+v, want %+v", got, want)
	}
	for _, tc := range []struct {
		ids     []int64
		want    map[int64][]Group
		queries int
	}{
		{nil, map[int64][]Group{10: want, 20: other}, 1},
		{[]int64{20, 10}, map[int64][]Group{10: want, 20: other}, 1},
		{[]int64{10, 10}, map[int64][]Group{10: want}, 1},
		{[]int64{}, map[int64][]Group{}, 0},
	} {
		q := &countingQuerier{Querier: db}
		all, err := ListByService(ctx, q, tc.ids)
		if err != nil || q.queries != tc.queries || !reflect.DeepEqual(all, tc.want) {
			t.Fatalf("filter %#v: got %+v, %d queries, err %v", tc.ids, all, q.queries, err)
		}
	}

	removedID := *want[1].ID
	want[1].ID = nil
	got = storeGroups(t, db, 10, want)
	if len(got) != 2 || *got[0].ID != *want[0].ID || *got[1].ID == removedID {
		t.Fatalf("unexpected IDs after replacing one group: %+v", got)
	}
	if got := storeGroups(t, db, 10, []Group{}); got == nil || len(got) != 0 {
		t.Fatalf("cleared groups: %#v", got)
	}
	if got, err := List(ctx, db, 20); err != nil || !reflect.DeepEqual(got, other) {
		t.Fatalf("other service changed: %+v, %v", got, err)
	}
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM service_composite_host_members`).Scan(&count); err != nil || count != 2 {
		t.Fatalf("remaining memberships: %d, %v", count, err)
	}
}

func TestStoreValidatesBeforeWriting(t *testing.T) {
	db := newStoreDB(t)
	ctx := t.Context()
	groups := []Group{{Name: "Auto", Strategy: StrategyRandom, Monitoring: Monitoring{Enabled: new(false)}, OtherClients: OtherExpand,
		Members: []Member{{HostID: 7, Mode: ModeInherit}, {HostID: 3, Mode: ModeInherit}}}}
	first := storeGroups(t, db, 10, groups)
	second := storeGroups(t, db, 20, groups)
	unassigned := Group{Name: "Bad host", Strategy: StrategyRandom, Members: []Member{
		{HostID: 7, Mode: ModeInherit}, {HostID: 99, Mode: ModeInherit},
	}}
	for _, input := range [][]Group{nil, second, {first[0], first[0]}, {unassigned}} {
		tx, err := db.BeginTx(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		err = ReplaceTx(ctx, tx, 10, input, storeHostOptions())
		got, readErr := ListByService(ctx, tx, nil)
		if rollbackErr := tx.Rollback(); rollbackErr != nil {
			t.Fatal(rollbackErr)
		}
		if !errors.Is(err, ErrInvalid) {
			t.Fatalf("expected invalid replacement for %#v, got %v", input, err)
		}
		if readErr != nil || !reflect.DeepEqual(got, map[int64][]Group{10: first, 20: second}) {
			t.Fatalf("invalid replacement changed stored groups: %+v, %v", got, readErr)
		}
	}
}
