package user

import "testing"

func TestHostPreferencesKeepSharedHostsAndServiceOrderIntact(t *testing.T) {
	hosts := []Host{{ID: 1, Remark: "one"}, {ID: 2, Remark: "two"}, {ID: 3, Remark: "disabled", IsDisabled: true}, {ID: 4, Remark: "new"}}
	orders := map[int64]int64{1: 0, 2: 1, 3: 2, 4: 3}
	personalized, merged := applyHostPreferences(hosts, orders, map[int64]AdminHostPreference{
		1: {Enabled: false, Sort: 1}, 2: {Remark: "custom", Enabled: true, Sort: 0}, 3: {Enabled: true, Sort: 2},
	})
	if hosts[0].IsDisabled || hosts[1].Remark != "two" || orders[2] != 1 {
		t.Fatal("shared host data was modified")
	}
	if !personalized[0].IsDisabled || personalized[1].Remark != "custom" || !personalized[2].IsDisabled {
		t.Fatal("visibility or naming was not applied safely")
	}
	selected := selectConfigHosts(personalized, nil)
	sortConfigHosts(selected, merged, nil)
	if len(selected) != 2 || selected[0].host.ID != 2 || selected[1].host.ID != 4 {
		t.Fatalf("unexpected visible host order: %+v", selected)
	}
}
