package mcp

import "testing"

func TestPolicyClassifiesAndBlocks(t *testing.T) {
	for _, path := range []string{"/api/core/recent-actions/4/rollback", "/api/nodes/install", "/api/users/actions", "/api/core/config"} {
		if got := Classify("POST", path); got != ActionDestructive {
			t.Errorf("%s classified as %s", path, got)
		}
	}
	for _, path := range []string{"/api/mcp/settings", "/api/admin/token", "/api/admin/bob/api-keys", "/api/users/../mcp", "/api/users/", "/sub/x"} {
		if !Blocked(path) {
			t.Errorf("%s is not blocked", path)
		}
	}
}
