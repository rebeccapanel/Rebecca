//go:build cgo

package notifications

import "testing"

func TestDeleteOnlyRemovesRecipientsOwnNotifications(t *testing.T) {
	s, db := newTestService(t)
	for id, name := range map[int64]string{1: "sender", 2: "alice", 3: "bob"} {
		insertAdmin(t, db, id, name, "standard", 0, 0, 0)
	}
	ctx := t.Context()
	shared, _, err := s.Send(ctx, Sender{ID: 1, Username: "sender"}, "shared", "body", []int64{2, 3})
	if err != nil {
		t.Fatal(err)
	}
	other, _, err := s.Send(ctx, Sender{ID: 1, Username: "sender"}, "private", "body", []int64{3})
	if err != nil {
		t.Fatal(err)
	}
	if n, err := s.Delete(ctx, 2, []int64{shared, shared, other}, false); err != nil || n != 1 {
		t.Fatalf("delete: %d %v", n, err)
	}
	if inboxTotal(t, s, 2) != 0 || inboxTotal(t, s, 3) != 2 {
		t.Fatal("delete crossed recipient boundary")
	}
	if n, err := s.Delete(ctx, 3, nil, false); err != nil || n != 0 {
		t.Fatalf("empty selection: %d %v", n, err)
	}
	if n, err := s.Delete(ctx, 3, nil, true); err != nil || n != 2 {
		t.Fatalf("delete all: %d %v", n, err)
	}
}
