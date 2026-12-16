package user

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestSanitizeInboundFinalMaskDropsServerKeys(t *testing.T) {
	mask := map[string]any{"udp": []any{map[string]any{"type": "realm", "settings": map[string]any{"tlsConfig": map[string]any{
		"echServerKeys": "k", "echConfigList": "list",
		"certificates": []any{map[string]any{"certificate": []any{"CERT"}, "key": []any{"KEY"}, "keyFile": "/x"}},
	}}}}}
	cleaned := sanitizeInboundFinalMask(mask)
	text := strings.ToLower(mustMarshalForTest(cleaned))
	if strings.Contains(text, "echserverkeys") || strings.Contains(text, `"key"`) || strings.Contains(text, "keyfile") {
		t.Fatalf("server secrets left: %s", text)
	}
	if !strings.Contains(text, "echconfiglist") || !strings.Contains(text, "cert") {
		t.Fatalf("public values removed: %s", text)
	}
	if _, ok := mask["udp"].([]any)[0].(map[string]any)["settings"].(map[string]any)["tlsConfig"].(map[string]any)["echServerKeys"]; !ok {
		t.Fatal("source must not be modified")
	}
}

func TestSanitizeOVExtraClientConfigDropsCommandDirectives(t *testing.T) {
	raw := "remote-cert-tls server\nscript-security 2\nup /tmp/x.sh\n--plugin foo.so\nverb 3\nroute-up cmd"
	got := sanitizeOVExtraClientConfig(raw)
	if got != "remote-cert-tls server\nverb 3" {
		t.Fatalf("got %q", got)
	}
}

func mustMarshalForTest(value any) string {
	raw, _ := json.Marshal(value)
	return string(raw)
}
