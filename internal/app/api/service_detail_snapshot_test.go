package api

import (
	"context"
	"errors"
	"net/http"
	"reflect"
	"slices"
	"testing"
	"time"

	adminapp "github.com/rebeccapanel/rebecca/internal/app/admin"
	"github.com/rebeccapanel/rebecca/internal/app/xrayconfig"
)

func TestServiceDetailSnapshot(t *testing.T) {
	server, token := newCompositeHostDependencyServer(t)
	execIntegritySQL(t, server.db,
		`INSERT INTO admins (id, username, hashed_password, role, permissions, status)
		 SELECT 2, 'viewer', hashed_password, 'standard', '{"sections":{"hosts":true}}', 'active' FROM admins WHERE id=1`,
		`INSERT INTO service_admins (service_id, admin_id) VALUES (7,2)`,
		`INSERT INTO hosts (id, remark, address, inbound_tag) VALUES (13,'third','c.example','other-in')`)
	viewer := adminapp.Admin{ID: 2, Role: adminapp.RoleStandard}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	// No query inside the detail transaction should borrow another connection.
	server.db.SetMaxOpenConns(1)
	before, err := server.serviceDetail(ctx, 7, viewer, true)
	if err != nil {
		t.Fatal(err)
	}

	// Pin the old snapshot at the visibility check. A second connection can
	// commit the replacement in WAL mode before the detail queries resume.
	server.db.SetMaxOpenConns(2)
	tx, err := xrayconfig.BeginConfigRead(ctx, server.db, server.dialect)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if err := ensureServiceAssignment(ctx, tx, 7, viewer.ID); err != nil {
		t.Fatal(err)
	}
	updated := compositeServiceRequest(t, server, token, http.MethodPut, "/api/v2/services/7", `{
		"name":"changed","admin_ids":[],"hosts":[{"host_id":11},{"host_id":13}],
		"composite_hosts":[{"id":9,"name":"New","strategy":"random",
			"members":[{"host_id":11,"mode":"inherit"},{"host_id":13,"mode":"inherit"}]}]}`, http.StatusOK)
	if !slices.Equal(updated.HostIDs, []int64{11, 13}) || len(updated.AdminIDs) != 0 ||
		len(*updated.CompositeHosts) != 1 || (*updated.CompositeHosts)[0].Name != "New" {
		t.Fatalf("unexpected replacement: %+v", updated)
	}
	got, err := serviceDetailTx(ctx, tx, 7, true)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, before) {
		t.Fatalf("detail changed after the visibility check: got %+v, want %+v", got, before)
	}
	var status statusError
	if _, err := server.serviceDetail(ctx, 7, viewer, true); !errors.As(err, &status) || status.status != http.StatusForbidden {
		t.Fatalf("expected a fresh read to reject the unassigned admin, got %v", err)
	}
}
