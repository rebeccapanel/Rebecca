package api

import (
	"crypto/tls"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	externalapps "github.com/rebeccapanel/rebecca/internal/app/externalapps"
)

func listenLoopbackNodePort(t *testing.T) (net.Listener, int) {
	t.Helper()
	for port := 29500; port < 29600; port++ {
		ln, err := net.Listen("tcp", "127.0.0.1:"+strconv.Itoa(port))
		if err == nil {
			return ln, port
		}
	}
	t.Fatal("could not bind a test port in [20000, 39999]")
	return nil, 0
}

func TestServeRebeccaSellBotMiniAppHeadersAndWebhook(t *testing.T) {
	const upstreamCSP = "default-src 'self'; frame-ancestors 'self' https://web.telegram.org https://webk.telegram.org https://webz.telegram.org"
	var seenPath, seenProto, seenHost, seenSecret, seenBody string
	ln, port := listenLoopbackNodePort(t)
	upstream := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenPath = r.URL.Path
		seenProto = r.Header.Get("X-Forwarded-Proto")
		seenHost = r.Header.Get("X-Forwarded-Host")
		seenSecret = r.Header.Get("X-Telegram-Bot-Api-Secret-Token")
		body, _ := io.ReadAll(r.Body)
		seenBody = string(body)

		switch r.URL.Path {
		case "/bot0123456789ab/":
			w.Header().Set("Content-Security-Policy", upstreamCSP)
			w.Header().Set("X-Content-Type-Options", "nosniff")
			w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
			w.Header().Set("Permissions-Policy", "camera=()")
			w.Header().Set("X-Frame-Options", "DENY")
			_, _ = w.Write([]byte("mini app"))
		case "/bot0123456789ab/no-csp":
			_, _ = w.Write([]byte("fallback"))
		case "/bot0123456789ab/webhook":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"ok":true}`))
		default:
			http.NotFound(w, r)
		}
	}))
	upstream.Listener = ln
	upstream.Start()
	defer upstream.Close()

	base := t.TempDir()
	root := filepath.Join(base, "apps", "0123456789ab")
	for _, dir := range []string{root, filepath.Join(base, ".metadata")} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	record := externalapps.Record{
		ID:         "0123456789ab",
		Template:   externalapps.RebeccaSellBotTemplate,
		Domain:     "panel.example.com",
		Path:       "bot0123456789ab",
		Enabled:    true,
		Runtime:    "node",
		Root:       root,
		Port:       port,
		Service:    "rebecca-node-0123456789ab.service",
		UnitConfig: "/etc/systemd/system/rebecca-node-0123456789ab.service",
	}
	data, err := json.Marshal(record)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(base, ".metadata", record.ID+".json"), data, 0o600); err != nil {
		t.Fatal(err)
	}

	handler := &externalAppAwareHandler{
		apps: externalapps.New(externalapps.Config{BaseDir: base}, nil),
		next: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusTeapot) }),
	}

	// 1. Mini App HTML preserves upstream CSP, strips X-Frame-Options, avoids duplicate security headers, and forwards proto/host.
	req := httptest.NewRequest(http.MethodGet, "https://panel.example.com/bot0123456789ab/", nil)
	req.Host = "panel.example.com"
	req.TLS = &tls.ConnectionState{}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || rec.Body.String() != "mini app" {
		t.Fatalf("mini app response = %d %q", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("X-Frame-Options"); got != "" {
		t.Fatalf("X-Frame-Options must be removed for RebeccaSellBot, got %q", got)
	}
	if got := rec.Header().Get("Content-Security-Policy"); got != upstreamCSP {
		t.Fatalf("CSP = %q want %q", got, upstreamCSP)
	}
	for _, header := range []string{"X-Content-Type-Options", "Referrer-Policy", "Permissions-Policy"} {
		if values := rec.Header().Values(header); len(values) != 1 {
			t.Fatalf("header %s expected 1 value, got %v", header, values)
		}
	}
	if seenProto != "https" || seenHost != "panel.example.com" {
		t.Fatalf("forwarded headers mismatch: proto=%q host=%q", seenProto, seenHost)
	}

	// 2. Fallback CSP and nosniff when upstream omits them.
	req = httptest.NewRequest(http.MethodGet, "https://panel.example.com/bot0123456789ab/no-csp", nil)
	req.Host = "panel.example.com"
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || rec.Body.String() != "fallback" {
		t.Fatalf("fallback response = %d %q", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Content-Security-Policy"); got != "frame-ancestors 'self' https://web.telegram.org https://*.telegram.org" {
		t.Fatalf("fallback CSP = %q", got)
	}
	if got := rec.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Fatalf("fallback X-Content-Type-Options = %q", got)
	}

	// 3. Telegram webhook forwards secret token and JSON payload verbatim.
	payload := `{"update_id":42}`
	req = httptest.NewRequest(http.MethodPost, "https://panel.example.com/bot0123456789ab/webhook", strings.NewReader(payload))
	req.Host = "panel.example.com"
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Telegram-Bot-Api-Secret-Token", "secret-token-123")
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || seenPath != "/bot0123456789ab/webhook" || seenSecret != "secret-token-123" || seenBody != payload {
		t.Fatalf("webhook mismatch: code=%d path=%q secret=%q body=%q", rec.Code, seenPath, seenSecret, seenBody)
	}
}

func TestServeRebeccaSellBotIgnoresEnvProxyAndRejectsOversizedChunkedBody(t *testing.T) {
	ln, port := listenLoopbackNodePort(t)
	upstream := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))
	upstream.Listener = ln
	upstream.Start()
	defer upstream.Close()

	base := t.TempDir()
	root := filepath.Join(base, "apps", "0123456789ab")
	for _, dir := range []string{root, filepath.Join(base, ".metadata")} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	record := externalapps.Record{
		ID:               "0123456789ab",
		Template:         externalapps.RebeccaSellBotTemplate,
		Domain:           "panel.example.com",
		Path:             "bot0123456789ab",
		Enabled:          true,
		Runtime:          "node",
		Root:             root,
		Port:             port,
		MaxRequestBodyMB: 1,
		Service:          "rebecca-node-0123456789ab.service",
		UnitConfig:       "/etc/systemd/system/rebecca-node-0123456789ab.service",
	}
	data, err := json.Marshal(record)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(base, ".metadata", record.ID+".json"), data, 0o600); err != nil {
		t.Fatal(err)
	}

	// Poison proxy environment variables to ensure loopback proxying ignores them.
	t.Setenv("HTTP_PROXY", "http://127.0.0.1:1")
	t.Setenv("ALL_PROXY", "socks5h://127.0.0.1:1")
	t.Setenv("NO_PROXY", "")

	handler := &externalAppAwareHandler{
		apps: externalapps.New(externalapps.Config{BaseDir: base}, nil),
		next: http.NotFoundHandler(),
	}

	req := httptest.NewRequest(http.MethodGet, "https://panel.example.com/bot0123456789ab/", nil)
	req.Host = "panel.example.com"
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || rec.Body.String() != "ok" {
		t.Fatalf("loopback proxy failed under HTTP_PROXY/ALL_PROXY: status=%d body=%q", rec.Code, rec.Body.String())
	}

	// Oversized streaming/chunked body (ContentLength = -1) must return 413 instead of 502.
	oversized := io.NopCloser(strings.NewReader(strings.Repeat("x", (1<<20)+1024)))
	req = httptest.NewRequest(http.MethodPost, "https://panel.example.com/bot0123456789ab/webhook", oversized)
	req.Host = "panel.example.com"
	req.ContentLength = -1
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("oversized chunked body status=%d want 413 body=%q", rec.Code, rec.Body.String())
	}
}
