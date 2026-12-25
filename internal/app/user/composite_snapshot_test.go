package user

import (
	"context"
	"testing"
	"time"

	"github.com/rebeccapanel/rebecca/internal/app/compositehost"
	"github.com/rebeccapanel/rebecca/internal/app/xrayconfig"
)

func TestSubscriptionCompositeSnapshot(t *testing.T) {
	s, key := newSubscriptionClientTestService(t)
	db := s.repo.db
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	if _, err := db.ExecContext(ctx, `
		PRAGMA journal_mode=WAL;
		INSERT INTO hosts(id, inbound_tag, remark, address) VALUES
			(11,'vless-main','first','first.example'), (12,'vless-main','second','second.example');`); err != nil {
		t.Fatal(err)
	}
	replace := func(a, b int64) {
		t.Helper()
		tx, err := db.BeginTx(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback()
		if _, err := tx.ExecContext(ctx, "DELETE FROM service_hosts WHERE service_id=1"); err != nil {
			t.Fatal(err)
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO service_hosts(service_id, host_id, sort) VALUES (1,?,0),(1,?,1)", a, b); err != nil {
			t.Fatal(err)
		}
		groups := []compositehost.Group{{
			Name: "Pool", Strategy: compositehost.StrategyRandom, OtherClients: compositehost.OtherOmit,
			Members: []compositehost.Member{{HostID: a, Mode: compositehost.ModeInherit}, {HostID: b, Mode: compositehost.ModeInherit}},
		}}
		if err := ReplaceCompositeHostsTx(ctx, tx, 1, groups); err != nil {
			t.Fatal(err)
		}
		if err := tx.Commit(); err != nil {
			t.Fatal(err)
		}
	}

	replace(1, 6)
	item, err := s.repo.ConfigLinkUser(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	// A subscription must never combine the old omit policy with the new
	// hosts, even if an entire service replacement commits between reads.
	tx, err := xrayconfig.BeginConfigRead(ctx, db, s.repo.dialect)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	item.compositeHosts, err = compositehost.List(ctx, tx, 1)
	if err != nil {
		t.Fatal(err)
	}
	replace(11, 12)
	if err := loadConfigLinkHostsTx(ctx, tx, &item); err != nil {
		t.Fatal(err)
	}
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	links, err := s.repo.buildConfigLinks(ctx, item, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(links.Links) != 2 || len(links.forClient(false).Links) != 0 || len(links.composites) != 1 || len(links.composites[0].routes) != 2 {
		t.Fatal("the old groups and assigned hosts must come from the same snapshot")
	}

	// A fresh request sees the replacement. No nested read or address
	// allocation should need a second connection while holding the snapshot.
	db.SetMaxOpenConns(1)
	req := SubscriptionRenderRequest{Identifier: key, ClientType: "v2ray", ReadOnly: true}
	res, err := s.RenderSubscription(ctx, req)
	if err != nil || len(res.Body) != 0 {
		t.Fatalf("omitted members appeared in the subscription: %d bytes, err=%v", len(res.Body), err)
	}
	current, err := s.ConfigLinks(ctx, ConfigLinksRequest{UserID: 1})
	if err != nil || len(current.Metadata) != 2 || current.Metadata[0].hostID != 11 || current.Metadata[1].hostID != 12 {
		t.Fatalf("expected the new assignment in service order, err=%v", err)
	}
}
