package migrations

import (
	"strings"
	"testing"
)

func TestAddRebConnectRule(t *testing.T) {
	updated, ok := addRebConnectRule(`[{"pattern":"(?i)^incy","result":"incy"}]`)
	if !ok || !strings.HasPrefix(updated, `[{"pattern":"(?i)^rebconnect","result":"rebconnect"},`) {
		t.Fatalf("rule was not added: %v %s", ok, updated)
	}
	for _, raw := range []string{updated, `[]`, ``, `not json`, `[{"pattern":"^RebConnect","result":"v2ray"}]`} {
		if _, ok := addRebConnectRule(raw); ok {
			t.Fatalf("rules %q were changed", raw)
		}
	}
}
