package api

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/rebeccapanel/rebecca/internal/app/externalapps"
)

func TestServeAmoBotFollowsTheReleaseRewrites(t *testing.T) {
	root := t.TempDir()
	for name, content := range map[string]string{
		"public/admin/index.html": "admin page", "public/app/index.html": "mini app",
		"public/assets/a.js": "script", "config.php": "secret",
	} {
		full := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	record := externalapps.Record{Template: externalapps.AmoBotTemplate, Runtime: "php", Root: root, Path: "botx"}
	get := func(requestPath string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		rec.Header().Set("X-Frame-Options", "SAMEORIGIN")
		if err := serveAmoBot(rec, httptest.NewRequest(http.MethodGet, "/botx/"+requestPath, nil), record, requestPath); err != nil {
			rec.Code = http.StatusBadGateway
		}
		return rec
	}
	if rec := get("admin/orders/5"); rec.Body.String() != "admin page" || rec.Header().Get("X-Frame-Options") == "" {
		t.Fatalf("panel route: %d %q", rec.Code, rec.Body)
	}
	if rec := get("app/main/"); rec.Body.String() != "mini app" || rec.Header().Get("X-Frame-Options") != "" {
		t.Fatalf("mini app must be frameable by Telegram: %d %v", rec.Code, rec.Header())
	}
	if rec := get("assets/a.js"); rec.Body.String() != "script" {
		t.Fatalf("asset: %d %q", rec.Code, rec.Body)
	}
	if rec := get("assets/missing.js"); rec.Code != http.StatusNotFound {
		t.Fatalf("missing asset: %d", rec.Code)
	}
	for _, requestPath := range []string{"config.php", "../config.php", "webhooks/telegram/x"} {
		if rec := get(requestPath); rec.Body.String() == "secret" || rec.Code != http.StatusBadGateway {
			t.Fatalf("%s must go to the front controller: %d %q", requestPath, rec.Code, rec.Body)
		}
	}
}
