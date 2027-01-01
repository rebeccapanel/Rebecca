package externalapps

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestRebeccaSellBotReleaseManifestMustBeSigned(t *testing.T) {
	public, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	otherPublic, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	key := base64.StdEncoding.EncodeToString(public)
	otherKey := base64.StdEncoding.EncodeToString(otherPublic)
	validSHA := strings.Repeat("a", 64)
	sign := func(raw []byte) string {
		return base64.StdEncoding.EncodeToString(ed25519.Sign(private, raw))
	}

	raw := []byte(`{"version":"0.8.0","file":"rebeccasellbot-0.8.0.zip","size":1234,"sha256":"` + validSHA + `","node_minimum":"22","postgres_minimum":"15"}`)
	sig := sign(raw)
	manifest, err := parseRebeccaSellBotManifest(raw, sig+"\n", key)
	if err != nil {
		t.Fatalf("expected valid signed manifest, got %v", err)
	}
	if manifest.Version != "0.8.0" {
		t.Fatalf("version=%q want 0.8.0", manifest.Version)
	}
	if nodeMin, err := manifest.nodeMinimumVersion(); err != nil || nodeMin != 22 {
		t.Fatalf("nodeMin=%d err=%v", nodeMin, err)
	}
	if pgMin, err := manifest.postgresMinimumVersion(); err != nil || pgMin != 15 {
		t.Fatalf("pgMin=%d err=%v", pgMin, err)
	}

	// Default minimums when omitted
	minimal := []byte(`{"version":"0.8.0","file":"rebeccasellbot-0.8.0.zip","size":1234,"sha256":"` + validSHA + `"}`)
	parsedMinimal, err := parseRebeccaSellBotManifest(minimal, sign(minimal), key)
	if err != nil {
		t.Fatalf("expected minimal manifest valid, got %v", err)
	}
	if nodeMin, err := parsedMinimal.nodeMinimumVersion(); err != nil || nodeMin != 22 {
		t.Fatalf("default nodeMin=%d err=%v", nodeMin, err)
	}
	if pgMin, err := parsedMinimal.postgresMinimumVersion(); err != nil || pgMin != 15 {
		t.Fatalf("default pgMin=%d err=%v", pgMin, err)
	}

	// Tampered payload and wrong key
	if _, err := parseRebeccaSellBotManifest(append(raw, ' '), sig, key); err == nil {
		t.Fatal("tampered manifest must be refused")
	}
	if _, err := parseRebeccaSellBotManifest(raw, sig, otherKey); err == nil {
		t.Fatal("manifest signed by a different key must be refused")
	}

	// Invalid file, sha256, size, and minimums
	invalidPayloads := []string{
		`{"version":"0.8.0","file":"../x.zip","size":10,"sha256":"` + validSHA + `"}`,
		`{"version":"0.8.0","file":"amobot-0.8.0.zip","size":10,"sha256":"` + validSHA + `"}`,
		`{"version":"0.8.0","file":"rebeccasellbot-0.8.0.zip","size":10,"sha256":"` + strings.Repeat("z", 64) + `"}`,
		`{"version":"0.8.0","file":"rebeccasellbot-0.8.0.zip","size":0,"sha256":"` + validSHA + `"}`,
		`{"version":"0.8.0","file":"rebeccasellbot-0.8.0.zip","size":33554433,"sha256":"` + validSHA + `"}`,
		`{"version":"0.8.0","file":"rebeccasellbot-0.8.0.zip","size":10,"sha256":"` + validSHA + `","node_minimum":"18"}`,
		`{"version":"0.8.0","file":"rebeccasellbot-0.8.0.zip","size":10,"sha256":"` + validSHA + `","postgres_minimum":"14"}`,
	}
	for _, payload := range invalidPayloads {
		data := []byte(payload)
		if _, err := parseRebeccaSellBotManifest(data, sign(data), key); err == nil {
			t.Fatalf("invalid manifest was accepted: %s", payload)
		}
	}
}

func TestExtractRebeccaSellBotArchive(t *testing.T) {
	validFiles := map[string]string{
		"package.json":                    `{"scripts":{"start":"node dist/index.js","db:migrate":"node dist/infra/migrate.js"}}`,
		"package-lock.json":               `{"name":"rsbot","lockfileVersion":3}`,
		"dist/index.js":                   "console.log('ok');",
		"dist/infra/migrate.js":           "console.log('migrate');",
		"dist/webapp/index.html":          "<html></html>",
		"drizzle/0000_initial_schema.sql": "SELECT 1;",
		"drizzle/meta/_journal.json":      `{"entries":[]}`,
	}
	archive := externalAppTestZIP(t, validFiles)
	root, err := extractRebeccaSellBotArchive(archive, t.TempDir())
	if err != nil {
		t.Fatalf("expected flat runtime archive to extract cleanly, got %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "dist", "index.js")); err != nil {
		t.Fatalf("missing extracted dist/index.js: %v", err)
	}

	missing := map[string]string{}
	for k, v := range validFiles {
		if k != "dist/infra/migrate.js" {
			missing[k] = v
		}
	}
	if _, err := extractRebeccaSellBotArchive(externalAppTestZIP(t, missing), t.TempDir()); err == nil {
		t.Fatal("archive missing required file must fail")
	}

	traversal := externalAppTestZIP(t, map[string]string{"../escape.js": "bad"})
	if _, err := extractRebeccaSellBotArchive(traversal, t.TempDir()); err == nil {
		t.Fatal("traversal archive must fail")
	}
}

func TestRebeccaSellBotEnvAndUnit(t *testing.T) {
	record := Record{
		ID:           "0123456789ab",
		Template:     RebeccaSellBotTemplate,
		Domain:       "panel.example.com",
		Path:         "bot0123456789ab",
		Runtime:      "node",
		Root:         "/var/lib/rebecca/external-apps/apps/0123456789ab",
		Port:         29123,
		SystemUser:   "rbnode_0123456789ab",
		Database:     "rb_rsb_0123456789ab",
		DatabaseUser: "rb_rsb_0123456789ab",
	}
	env := rebeccaSellBotEnv(record, "123456:TOKEN", "987654321", "dbpass", "whsecret", "credkey")
	for _, want := range []string{
		"NODE_ENV=production",
		"EXTERNAL_APP_MODE=rebecca",
		"BOT_TOKEN=123456:TOKEN",
		"ADMIN_IDS=987654321",
		"DATABASE_URL=postgres://rb_rsb_0123456789ab:dbpass@127.0.0.1:5432/rb_rsb_0123456789ab",
		"DATABASE_POOL_SIZE=10",
		"WEBAPP_URL=https://panel.example.com/bot0123456789ab",
		"WEBHOOK_SECRET_TOKEN=whsecret",
		"PANEL_CREDENTIALS_KEY=credkey",
	} {
		if !strings.Contains(env, want) {
			t.Errorf("env missing %q:\n%s", want, env)
		}
	}

	rsbUnit := externalAppNodeUnit(record)
	if !strings.Contains(rsbUnit, "After=network-online.target postgresql.service") {
		t.Fatalf("RebeccaSellBot unit must wait for postgresql.service:\n%s", rsbUnit)
	}

	generic := record
	generic.Template = "archive"
	genericUnit := externalAppNodeUnit(generic)
	if strings.Contains(genericUnit, "postgresql.service") {
		t.Fatalf("generic Node unit must not depend on postgresql.service:\n%s", genericUnit)
	}
}

func TestRebeccaSellBotZeroNetworkCallsWhenNotInstalled(t *testing.T) {
	var rsbHits atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rsbHits.Add(1)
		http.NotFound(w, r)
	}))
	defer server.Close()

	manager := &Manager{
		baseDir:                   t.TempDir(),
		dialect:                   "mysql",
		httpClient:                server.Client(),
		mirzaAPIBase:              server.URL + "/mirza",
		rebeccaSellBotReleaseBase: server.URL + "/rsb",
		apps:                      map[string]Record{},
		release:                   mirzaBotRelease{Version: "v1.0.0", SHA: strings.Repeat("b", 40)},
		releaseUntil:              time.Now().Add(time.Hour),
	}

	req := httptest.NewRequest(http.MethodGet, "/api/settings/external-apps", nil)
	rec := httptest.NewRecorder()
	manager.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if hits := rsbHits.Load(); hits != 0 {
		t.Fatalf("expected 0 outbound requests when RebeccaSellBot is not installed, got %d", hits)
	}
	var payload struct {
		Templates []map[string]any `json:"templates"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, tpl := range payload.Templates {
		if tpl["id"] == RebeccaSellBotTemplate {
			found = true
			if tpl["version"] != "latest" {
				t.Fatalf("template version=%v want latest", tpl["version"])
			}
		}
	}
	if !found {
		t.Fatal("rebeccasellbot template missing from response")
	}
}

func TestRebeccaSellBotUpdateAvailableWhenInstalled(t *testing.T) {
	manifest := rebeccaSellBotManifest{
		Version: "0.9.0",
		File:    "rebeccasellbot-0.9.0.zip",
		Size:    1234,
		SHA256:  strings.Repeat("c", 64),
	}
	manager := &Manager{
		baseDir: t.TempDir(),
		dialect: "mysql",
		apps: map[string]Record{
			"0123456789ab": {
				ID:        "0123456789ab",
				Template:  RebeccaSellBotTemplate,
				Name:      "RebeccaSellBot @testbot",
				Domain:    "panel.example.com",
				Path:      "bot0123456789ab",
				Enabled:   true,
				Runtime:   "node",
				Version:   "0.8.0",
				SourceSHA: strings.Repeat("a", 64),
			},
		},
		release:                    mirzaBotRelease{Version: "v1.0.0", SHA: strings.Repeat("b", 40)},
		releaseUntil:               time.Now().Add(time.Hour),
		rebeccaSellBotRelease:      manifest,
		rebeccaSellBotReleaseUntil: time.Now().Add(time.Hour),
	}
	req := httptest.NewRequest(http.MethodGet, "/api/settings/external-apps", nil)
	rec := httptest.NewRecorder()
	manager.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var payload struct {
		Apps []PublicRecord `json:"apps"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if len(payload.Apps) != 1 || !payload.Apps[0].UpdateAvailable || payload.Apps[0].LatestVersion != "0.9.0" {
		t.Fatalf("unexpected apps payload: %+v", payload.Apps)
	}
	if rebeccaSellBotUpdateAvailable(Record{Template: RebeccaSellBotTemplate, Version: "0.9.0", SourceSHA: manifest.SHA256}, manifest) {
		t.Fatal("same version and sha must not report update available")
	}
	if rebeccaSellBotUpdateAvailable(Record{Template: RebeccaSellBotTemplate, Version: "0.9.1", SourceSHA: strings.Repeat("d", 64)}, manifest) {
		t.Fatal("newer installed version must not report downgrade as update")
	}
}

func TestRebeccaSellBotPublishedRelease(t *testing.T) {
	dir := os.Getenv("REBECCA_REBECCASELLBOT_RELEASE_DIR")
	if dir == "" {
		t.Skip("set REBECCA_REBECCASELLBOT_RELEASE_DIR to check a downloaded release")
	}
	read := func(name string) []byte {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	manifest, err := parseRebeccaSellBotManifest(read("manifest.json"), string(read("manifest.json.sig")), rebeccaSellBotReleaseKey)
	if err != nil {
		t.Fatal(err)
	}
	archive := read(manifest.File)
	if !strings.EqualFold(sha256Hex(archive), manifest.SHA256) || int64(len(archive)) != manifest.Size {
		t.Fatal("archive does not match the signed manifest")
	}
	if _, err := extractRebeccaSellBotArchive(archive, t.TempDir()); err != nil {
		t.Fatal(err)
	}
}

func TestExternalAppNodeCommandEnvIsolatesPanelSecrets(t *testing.T) {
	root := "/var/lib/rebecca/external-apps/apps/0123456789ab"
	env := externalAppNodeCommandEnv(root, []string{
		"SQLALCHEMY_DATABASE_URL=mysql+pymysql://root:secret@127.0.0.1/rebecca",
		"DATABASE_URL=postgres://wrong:wrong@127.0.0.1:5432/wrong",
		"NODE_ENV=production",
		"BOT_TOKEN=123456:panel-token",
		"JWT_SECRET_KEY=supersecret",
		"HTTPS_PROXY=http://127.0.0.1:8080",
		"no_proxy=localhost,127.0.0.1",
		"LANG=C.UTF-8",
		"TZ=UTC",
	})
	values := map[string]string{}
	for _, entry := range env {
		key, value, ok := strings.Cut(entry, "=")
		if !ok {
			t.Fatalf("malformed env entry %q", entry)
		}
		values[key] = value
	}
	if values["HOME"] != root {
		t.Fatalf("HOME=%q want %q", values["HOME"], root)
	}
	if values["npm_config_cache"] != filepath.Join(root, ".npm") {
		t.Fatalf("npm_config_cache=%q", values["npm_config_cache"])
	}
	if !strings.HasPrefix(values["PATH"], externalAppNodeBin+":") {
		t.Fatalf("PATH=%q must prepend %s", values["PATH"], externalAppNodeBin)
	}
	for _, keep := range []string{"HTTPS_PROXY", "no_proxy", "LANG", "TZ"} {
		if values[keep] == "" {
			t.Fatalf("expected safe env %s to be preserved", keep)
		}
	}
	for _, strip := range []string{"SQLALCHEMY_DATABASE_URL", "DATABASE_URL", "NODE_ENV", "BOT_TOKEN", "JWT_SECRET_KEY"} {
		if _, leaked := values[strip]; leaked {
			t.Fatalf("panel env %s leaked to isolated Node.js command", strip)
		}
	}
}

func TestPrepareExternalAppNodeHostingInstallsLibatomic(t *testing.T) {
	extractFn := func(relPath string) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join("..", "..", "..", filepath.FromSlash(relPath)))
		if err != nil {
			t.Fatal(err)
		}
		content := string(data)
		start := strings.Index(content, "prepare_external_app_node_hosting() {")
		if start < 0 {
			t.Fatalf("%s missing prepare_external_app_node_hosting", relPath)
		}
		end := strings.Index(content[start:], "\nprepare_external_app_postgres_hosting() {")
		if end < 0 {
			t.Fatalf("%s missing end marker after prepare_external_app_node_hosting", relPath)
		}
		return content[start : start+end]
	}

	mainFn := extractFn("scripts/rebecca/rebecca.sh")
	binaryFn := extractFn("scripts/rebecca/rebecca-binary.sh")
	if mainFn != binaryFn {
		t.Fatal("prepare_external_app_node_hosting diverged between rebecca.sh and rebecca-binary.sh")
	}
	for _, want := range []string{"libatomic1", "libatomic", `"$target/bin/node" -v`} {
		if !strings.Contains(mainFn, want) {
			t.Fatalf("prepare_external_app_node_hosting missing %q", want)
		}
	}
}

func TestStartExternalAppNodeStopsUnitOnTimeoutAndCancel(t *testing.T) {
	prevTimeout := externalAppNodeStartTimeout
	externalAppNodeStartTimeout = 150 * time.Millisecond
	t.Cleanup(func() { externalAppNodeStartTimeout = prevTimeout })

	bin := t.TempDir()
	systemctlLog := filepath.Join(t.TempDir(), "systemctl.log")
	if err := os.WriteFile(filepath.Join(bin, "systemctl"), []byte("#!/bin/sh\necho \"$*\" >> \"$REBECCA_TEST_SYSTEMCTL_LOG\"\nexit 0\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	t.Setenv("REBECCA_TEST_SYSTEMCTL_LOG", systemctlLog)

	// Pick a closed loopback port.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	closedPort := ln.Addr().(*net.TCPAddr).Port
	ln.Close()

	record := Record{Service: "rebecca-node-0123456789ab.service", Port: closedPort}
	if err := startExternalAppNode(context.Background(), record); err == nil {
		t.Fatal("expected timeout error when port never listens")
	}
	logged, err := os.ReadFile(systemctlLog)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(logged), "enable --now "+record.Service) || !strings.Contains(string(logged), "disable --now "+record.Service) {
		t.Fatalf("expected enable followed by disable on start failure, got:\n%s", logged)
	}

	if err := os.Truncate(systemctlLog, 0); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	// Verify canceled context stops cleanly without waiting out the full timeout.
	if err := startExternalAppNode(ctx, record); err == nil {
		t.Fatal("expected error for canceled context")
	}
}

func TestRebeccaSellBotUpdatePreservesEnvAndRollsBackOnStartFailure(t *testing.T) {
	prevStartTimeout := externalAppNodeStartTimeout
	prevReadyTimeout := rebeccaSellBotReadyTimeout
	prevRebeccaBin := externalAppRebeccaBinary
	externalAppNodeStartTimeout = 200 * time.Millisecond
	rebeccaSellBotReadyTimeout = 200 * time.Millisecond
	t.Cleanup(func() {
		externalAppNodeStartTimeout = prevStartTimeout
		rebeccaSellBotReadyTimeout = prevReadyTimeout
		externalAppRebeccaBinary = prevRebeccaBin
	})

	public, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	pubKey := base64.StdEncoding.EncodeToString(public)

	archive := externalAppTestZIP(t, map[string]string{
		"package.json":                    `{"scripts":{"start":"node dist/index.js","db:migrate":"node dist/infra/migrate.js"}}`,
		"package-lock.json":               `{"name":"rsbot","lockfileVersion":3}`,
		"dist/index.js":                   "console.log('v1.0.0');",
		"dist/infra/migrate.js":           "console.log('migrate');",
		"dist/webapp/index.html":          "<html>v1.0.0</html>",
		"drizzle/0000_initial_schema.sql": "SELECT 1;",
		"drizzle/meta/_journal.json":      `{"entries":[]}`,
	})
	manifest := rebeccaSellBotManifest{
		Version:         "1.0.0",
		File:            "rebeccasellbot-1.0.0.zip",
		Size:            int64(len(archive)),
		SHA256:          sha256Hex(archive),
		NodeMinimum:     "22",
		PostgresMinimum: "15",
	}
	manifestBytes, err := json.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}
	manifestSig := base64.StdEncoding.EncodeToString(ed25519.Sign(private, manifestBytes))

	releaseServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/latest/manifest.json":
			_, _ = w.Write(manifestBytes)
		case "/latest/manifest.json.sig":
			_, _ = w.Write([]byte(manifestSig))
		case "/v1.0.0/rebeccasellbot-1.0.0.zip":
			_, _ = w.Write(archive)
		default:
			http.NotFound(w, r)
		}
	}))
	defer releaseServer.Close()

	bin := t.TempDir()
	writeCmd := func(name, body string) string {
		t.Helper()
		p := filepath.Join(bin, name)
		if err := os.WriteFile(p, []byte("#!/bin/sh\n"+body+"\n"), 0o700); err != nil {
			t.Fatal(err)
		}
		return p
	}
	externalAppRebeccaBinary = writeCmd("rebecca", "exit 0")
	writeCmd("id", "if [ \"$1\" = -u ]; then echo "+strconv.Itoa(os.Getuid())+"; else echo "+strconv.Itoa(os.Getgid())+"; fi")
	runuserLog := filepath.Join(t.TempDir(), "runuser.log")
	systemctlLog := filepath.Join(t.TempDir(), "systemctl.log")
	writeCmd("runuser", "echo \"$*\" >> "+shellQuote(runuserLog)+"\nexit 0")
	writeCmd("systemctl", "echo \"$*\" >> "+shellQuote(systemctlLog)+"\nexit 0")
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))

	setupApp := func(t *testing.T, port int) (*Manager, Record) {
		t.Helper()
		base := t.TempDir()
		root := filepath.Join(base, "apps", "0123456789ab")
		if err := os.MkdirAll(filepath.Join(root, "dist"), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, ".env"), []byte("BOT_TOKEN=secret\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, "dist", "index.js"), []byte("console.log('v0.9.7');"), 0o600); err != nil {
			t.Fatal(err)
		}
		record := Record{
			ID:           "0123456789ab",
			Template:     RebeccaSellBotTemplate,
			Name:         "RebeccaSellBot @testbot",
			Domain:       "bot.example.com",
			Path:         "bot0123456789ab",
			Enabled:      true,
			Runtime:      "node",
			Version:      "0.9.7",
			SourceSHA:    strings.Repeat("a", 64),
			Root:         root,
			Port:         port,
			Service:      "rebecca-node-0123456789ab.service",
			SystemUser:   "rbnode_0123456789ab",
			Database:     "rb_rsb_0123456789ab",
			DatabaseUser: "rb_rsb_0123456789ab",
			storageBase:  base,
		}
		manager := &Manager{
			baseDir:                   base,
			apps:                      map[string]Record{record.ID: record},
			httpClient:                releaseServer.Client(),
			rebeccaSellBotReleaseBase: releaseServer.URL,
			rebeccaSellBotPublicKey:   pubKey,
		}
		if err := manager.writeRecord(record); err != nil {
			t.Fatal(err)
		}
		return manager, record
	}

	t.Run("success preserves env and updates version", func(t *testing.T) {
		readyServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/readyz" {
				w.WriteHeader(http.StatusOK)
				return
			}
			http.NotFound(w, r)
		}))
		defer readyServer.Close()
		port := readyServer.Listener.Addr().(*net.TCPAddr).Port

		manager, record := setupApp(t, port)
		updated, err := manager.updateRebeccaSellBot(context.Background(), record.ID)
		if err != nil {
			t.Fatalf("updateRebeccaSellBot failed: %v", err)
		}
		if updated.Version != "1.0.0" || updated.SourceSHA != manifest.SHA256 {
			t.Fatalf("updated=%+v", updated)
		}
		envData, err := os.ReadFile(filepath.Join(record.Root, ".env"))
		if err != nil || string(envData) != "BOT_TOKEN=secret\n" {
			t.Fatalf(".env=%q err=%v", envData, err)
		}
		indexData, err := os.ReadFile(filepath.Join(record.Root, "dist", "index.js"))
		if err != nil || !strings.Contains(string(indexData), "v1.0.0") {
			t.Fatalf("dist/index.js=%q err=%v", indexData, err)
		}
		cmds, _ := os.ReadFile(runuserLog)
		if !strings.Contains(string(cmds), "ci --omit=dev") || !strings.Contains(string(cmds), "run db:migrate") {
			t.Fatalf("expected npm ci and db:migrate in runuser log:\n%s", cmds)
		}
	})

	t.Run("rollback stops broken unit and restores previous files", func(t *testing.T) {
		if err := os.Truncate(systemctlLog, 0); err != nil {
			t.Fatal(err)
		}
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		closedPort := ln.Addr().(*net.TCPAddr).Port
		ln.Close()

		manager, record := setupApp(t, closedPort)
		if _, err := manager.updateRebeccaSellBot(context.Background(), record.ID); err == nil {
			t.Fatal("expected update to fail when loopback port never opens")
		}
		indexData, err := os.ReadFile(filepath.Join(record.Root, "dist", "index.js"))
		if err != nil || !strings.Contains(string(indexData), "v0.9.7") {
			t.Fatalf("previous dist/index.js was not restored: %q err=%v", indexData, err)
		}
		restored, ok := manager.Lookup(record.ID)
		if !ok || restored.Version != "0.9.7" {
			t.Fatalf("metadata version changed on failed update: %+v", restored)
		}
		logged, _ := os.ReadFile(systemctlLog)
		if strings.Count(string(logged), "disable --now "+record.Service) < 2 {
			t.Fatalf("expected service to be stopped before rollback, got:\n%s", logged)
		}
	})
}

func TestUnsupportedExternalAppUpdateReturnsAccurateError(t *testing.T) {
	record := Record{
		ID:       "0123456789ab",
		Template: AmoBotTemplate,
		Domain:   "shop.example.com",
		Runtime:  "php",
	}
	manager := &Manager{baseDir: t.TempDir(), apps: map[string]Record{record.ID: record}}
	req := httptest.NewRequest(http.MethodPost, "/api/settings/external-apps/"+record.ID+"/update", nil)
	rec := httptest.NewRecorder()
	manager.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "only MirzaBot and RebeccaSellBot applications support automatic updates") {
		t.Fatalf("unexpected error body: %s", rec.Body.String())
	}
}
