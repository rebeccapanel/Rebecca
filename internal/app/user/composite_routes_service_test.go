package user

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/rebeccapanel/rebecca/internal/app/compositehost"
)

func newCompositeRoutesTestService(t *testing.T) (Service, ConfigLinksResponse) {
	t.Helper()
	service, _ := newSubscriptionClientTestService(t)
	db := service.repo.db
	if _, err := db.Exec(`
		UPDATE hosts SET address_options = '["second.example.com"]', sni = 'edge.example.com', mux_enable = 1 WHERE id = 1;
		INSERT INTO services (id, name) VALUES (2, 'Other service');
		INSERT INTO hosts (id, inbound_tag, remark, address, is_disabled) VALUES
			(7, 'vless-main', 'disabled', 'disabled.example.com', 1),
			(8, 'vless-main', 'hidden', 'hidden.example.com', 0),
			(9, 'vless-main', 'private', 'private.example.com', 0);
		INSERT INTO service_hosts (service_id, host_id, sort) VALUES (1, 7, 6), (1, 8, 7), (2, 6, 0), (2, 9, 1);
		INSERT INTO admin_host_preferences (admin_id, host_id, remark, sort, enabled) VALUES
			(1, 6, NULL, 0, 1), (1, 1, 'personal', 1, 1), (1, 7, NULL, 2, 1), (1, 8, NULL, 3, 0);
	`); err != nil {
		t.Fatal(err)
	}
	before, err := service.ConfigLinks(t.Context(), ConfigLinksRequest{UserID: 1})
	if err != nil {
		t.Fatal(err)
	}
	if len(before.composites) != 0 || len(before.Links) != 3 || !strings.HasPrefix(before.Links[0], "ss://") ||
		!strings.HasSuffix(before.Links[1], "#personal") || !strings.HasPrefix(before.Links[2], "wireguard://") {
		t.Fatal("expected ordinary links in My Hosts order before grouping")
	}

	// The other service shares host 6 and has a stale selection. Neither its
	// routes nor its validation error should affect this service.
	if _, err := db.Exec(`
		INSERT INTO service_composite_hosts (id, service_id, name, strategy, monitoring, other_clients) VALUES
			(10, 1, 'Edge pool', 'random', '{"enabled":false}', 'omit'),
			(11, 2, 'Private pool', 'random', '{"enabled":false}', 'expand');
		INSERT INTO service_composite_host_members (composite_id, host_id, sort, mode, options) VALUES
			(10, 1, 0, 'pairs', '{"pairs":[{"address":"second.example.com","sni":"edge.example.com"},{"address":"edge.example.com","sni":"edge.example.com"}]}'),
			(10, 7, 1, 'inherit', '{}'), (10, 8, 2, 'inherit', '{}'), (10, 6, 3, 'inherit', '{}'),
			(11, 6, 0, 'inherit', '{}'), (11, 9, 1, 'pairs', '{"pairs":[{"address":"old.example.com","sni":"edge.example.com"}]}');
	`); err != nil {
		t.Fatal(err)
	}
	return service, before
}

func TestServiceCompositeRoutesRespectServiceAndHostPreferences(t *testing.T) {
	service, before := newCompositeRoutesTestService(t)
	got, err := service.ConfigLinks(t.Context(), ConfigLinksRequest{UserID: 1})
	if err != nil {
		t.Fatal(err)
	}
	// Host 1 rotates its address independently on each request.
	if len(got.Links) != 3 || got.Links[0] != before.Links[0] || got.Links[2] != before.Links[2] ||
		!strings.HasSuffix(got.Links[1], "#personal") {
		t.Fatal("ordinary link count, order or personalization changed after grouping")
	}
	if len(got.composites) != 1 || got.composites[0].group.Name != "Edge pool" {
		t.Fatalf("expected only the user's service group, got %d groups", len(got.composites))
	}
	routes := got.composites[0].routes
	if len(routes) != 3 || routes[0].metadata.hostID != 1 || routes[1].metadata.hostID != 1 ||
		routes[2].metadata.hostID != 6 || routes[2].link != got.Links[0] {
		t.Fatal("expected two explicit routes for host 1 followed by the ordinary route for host 6")
	}
	for i, address := range []string{"second.example.com", "edge.example.com"} {
		if !routes[i].metadata.MuxEnabled || !strings.Contains(routes[i].link, "@"+address+":443") {
			t.Fatalf("route %d lost its address or mux setting", i)
		}
	}
	if got.Links[1] != routes[0].link && got.Links[1] != routes[1].link {
		t.Fatal("ordinary link must use one of the two host addresses")
	}
	raw, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	want, err := json.Marshal(map[string][]string{"links": got.Links})
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != string(want) {
		t.Fatal("serialized config links must expose only ordinary links")
	}

	if _, err := service.repo.db.Exec(`UPDATE admins SET permissions = '{"self_permissions":{"self_myhosts":false}}' WHERE id = 1`); err != nil {
		t.Fatal(err)
	}
	got, err = service.ConfigLinks(t.Context(), ConfigLinksRequest{UserID: 1})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.composites) != 1 || len(got.composites[0].routes) != 4 || got.composites[0].routes[2].metadata.hostID != 8 {
		t.Fatal("revoking My Hosts must restore host 8 while globally disabled host 7 stays hidden")
	}
}

func TestServiceCompositeRoutesRejectStaleSelection(t *testing.T) {
	service, _ := newCompositeRoutesTestService(t)
	if _, err := service.repo.db.Exec(`UPDATE hosts SET address_options = NULL WHERE id = 1`); err != nil {
		t.Fatal(err)
	}
	got, err := service.ConfigLinks(t.Context(), ConfigLinksRequest{UserID: 1})
	if !errors.Is(err, compositehost.ErrInvalid) {
		t.Fatalf("expected invalid composite host, got %v", err)
	}
	if len(got.Links) != 0 || len(got.Metadata) != 0 || len(got.composites) != 0 {
		t.Fatal("a stale selection returned a partial response")
	}
}

func TestDeferredSubscriptionUsesAuthenticatedServiceAndCredentials(t *testing.T) {
	service, key := newSubscriptionClientTestService(t)
	ctx := t.Context()
	admin, err := service.UserGet(ctx, UserGetRequest{UserID: 1, Admin: AdminContext{Username: "owner"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(admin.Links) == 0 || !strings.HasPrefix(admin.Links[0], "vless://11111111-1111-4111-8111-111111111111@edge.example.com:443") {
		t.Fatal("admin detail must include the user's original VLESS link")
	}
	user, err := service.resolveSubscriptionUser(ctx, SubscriptionRenderRequest{Identifier: key})
	if err != nil {
		t.Fatal(err)
	}
	if len(user.Links) != 0 {
		t.Fatal("subscription lookup built links before rendering")
	}

	// Simulate a service change and credential rotation after authentication.
	if _, err := service.repo.db.Exec(`
		INSERT INTO services (id, name) VALUES (2, 'Other service');
		INSERT INTO service_hosts (service_id, host_id, sort) VALUES (2, 6, 0);
		UPDATE users SET service_id = 2, credential_key = 'abcdef0123456789abcdef0123456789' WHERE id = 1;
		UPDATE user_credentials SET settings = '{"id":"22222222-2222-4222-8222-222222222222"}' WHERE user_id = 1 AND type = 'vless';
	`); err != nil {
		t.Fatal(err)
	}
	body, err := service.generateSubscriptionConfig(ctx, user, SubscriptionClientConfig{Format: "v2ray"}, "")
	if err != nil {
		t.Fatal(err)
	}
	if body != strings.Join(admin.Links, "\n") {
		t.Fatal("deferred links did not match the authenticated service and credentials")
	}
}
