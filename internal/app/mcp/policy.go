package mcp

import (
	"net/http"
	"path"
	"strings"
)

type Action string

const (
	ActionRead        Action = "read"
	ActionWrite       Action = "write"
	ActionDestructive Action = "destructive"
)

var categoryPrefixes = []struct {
	category string
	prefixes []string
}{
	{"backups", []string{"/api/settings/backup", "/api/settings/telegram/backup"}},
	{"certificates", []string{"/api/settings/subscriptions/certificates"}},
	{"external_apps", []string{"/api/settings/external-apps"}},
	{"settings", []string{"/api/settings"}},
	{"users", []string{"/api/user", "/api/users", "/api/v2/users"}},
	{"services", []string{"/api/v2/services"}},
	{"nodes", []string{"/api/node", "/api/nodes", "/api/haproxy"}},
	{"xray", []string{"/api/core", "/api/inbounds", "/api/hosts", "/api/xray", "/api/panel"}},
	{"admins", []string{"/api/admin", "/api/admins", "/api/myaccount"}},
	{"maintenance", []string{"/api/maintenance"}},
	{"system", []string{"/api/system", "/api/sponsor", "/api/notes", "/api/labels", "/api/groups", "/api/tags", "/api/notifications"}},
}

func under(p, prefix string) bool {
	return p == prefix || strings.HasPrefix(p, prefix+"/")
}

func Categorize(p string) string {
	for _, group := range categoryPrefixes {
		for _, prefix := range group.prefixes {
			if under(p, prefix) {
				return group.category
			}
		}
	}
	return "other"
}

// Blocked lists what no permission can open: credentials that would let the client
// escape its MCP limits, and raw database access.
func Blocked(p string) bool {
	if !strings.HasPrefix(p, "/api/") || path.Clean(p) != p || strings.ContainsAny(p, "?#%\\") {
		return true
	}
	for _, prefix := range []string{"/api/mcp", "/api/auth", "/api/settings/phpmyadmin"} {
		if under(p, prefix) {
			return true
		}
	}
	for _, segment := range strings.Split(p, "/") {
		switch strings.ToLower(segment) {
		case "token", "api-keys", "2fa", "sessions", "change_password":
			return true
		}
	}
	return false
}

func Classify(method, p string) Action {
	switch method {
	case http.MethodGet:
		return ActionRead
	case http.MethodDelete:
		return ActionDestructive
	}
	if p == "/api/core/config" {
		return ActionDestructive
	}
	for _, segment := range strings.Split(strings.ToLower(p), "/") {
		for _, word := range []string{"delete", "reset", "revoke", "restart", "reboot", "reload", "import", "regenerate", "update", "disable", "actions", "bulk", "propagate", "apply", "rollback", "revert", "install", "charge"} {
			if strings.Contains(segment, word) {
				return ActionDestructive
			}
		}
	}
	return ActionWrite
}
