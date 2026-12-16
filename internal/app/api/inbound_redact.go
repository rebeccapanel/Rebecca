package api

import (
	"net/http"
	"strings"

	adminapp "github.com/rebeccapanel/rebecca/internal/app/admin"
)

func canReadInboundSecrets(r *http.Request) bool {
	principal, _ := r.Context().Value(adminContextKey).(adminPrincipal)
	switch principal.Context.Admin.Role {
	case adminapp.RoleFullAccess:
		return true
	case adminapp.RoleSudo:
		return principal.Context.Admin.Permissions.Sudo.Xray
	default:
		return false
	}
}

func isInboundSecretKey(name string) bool {
	lower := strings.ToLower(name)
	switch lower {
	case "key", "keys", "server_key", "ca_key", "tls_auth", "tls_crypt", "dh", "echserverkeys":
		return true
	}
	for _, marker := range []string{"private", "secret", "psk", "password", "passphrase", "token", "preshared"} {
		if strings.Contains(lower, marker) {
			return true
		}
	}
	return false
}

func redactInboundSecrets(value any) any {
	switch typed := value.(type) {
	case map[string]any:
		result := make(map[string]any, len(typed))
		for key, child := range typed {
			if isInboundSecretKey(key) {
				continue
			}
			result[key] = redactInboundSecrets(child)
		}
		return result
	case []any:
		result := make([]any, len(typed))
		for i, child := range typed {
			result[i] = redactInboundSecrets(child)
		}
		return result
	default:
		return value
	}
}

func redactGroupedInbounds(grouped map[string][]map[string]any) map[string][]map[string]any {
	result := make(map[string][]map[string]any, len(grouped))
	for protocol, inbounds := range grouped {
		redacted := make([]map[string]any, 0, len(inbounds))
		for _, inbound := range inbounds {
			if cleaned, ok := redactInboundSecrets(inbound).(map[string]any); ok {
				redacted = append(redacted, cleaned)
			}
		}
		result[protocol] = redacted
	}
	return result
}
