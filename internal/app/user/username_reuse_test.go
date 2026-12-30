package user

import (
	"errors"
	"testing"
)

func TestResolveUsernameOwner(t *testing.T) {
	for _, test := range []struct {
		name     string
		owners   map[int64]bool
		current  int64
		want     int64
		conflict bool
	}{
		{name: "unknown"},
		{name: "single live", owners: map[int64]bool{1: true}, current: 1, want: 1},
		{name: "renamed account", owners: map[int64]bool{1: true}, want: 1},
		{name: "recreated after delete", owners: map[int64]bool{1: false, 2: true}, current: 2, want: 2},
		{name: "every owner deleted", owners: map[int64]bool{1: false, 2: false}},
		{name: "two live owners", owners: map[int64]bool{1: true, 2: true}, current: 2, conflict: true},
		{name: "new owner deleted after rename", owners: map[int64]bool{1: true, 2: false}, conflict: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := resolveUsernameOwner(test.owners, test.current)
			var mutation MutationError
			if errors.As(err, &mutation) != test.conflict || got != test.want {
				t.Fatalf("owner=%d err=%v, want owner=%d conflict=%v", got, err, test.want, test.conflict)
			}
		})
	}
}
