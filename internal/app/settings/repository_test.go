package settings

import (
	"context"
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rebeccapanel/rebecca/templates"
	_ "modernc.org/sqlite"
)

func newTemplateTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })

	if _, err := db.Exec(`CREATE TABLE subscription_settings (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		subscription_url_prefix TEXT NULL,
		subscription_profile_title TEXT NULL,
		subscription_support_url TEXT NULL,
		subscription_update_interval TEXT NULL,
		custom_templates_directory TEXT NULL,
		clash_subscription_template TEXT NULL,
		clash_settings_template TEXT NULL,
		subscription_page_template TEXT NULL,
		home_page_template TEXT NULL,
		v2ray_subscription_template TEXT NULL,
		v2ray_settings_template TEXT NULL,
		happ_subscription_template TEXT NULL,
		incy_subscription_template TEXT NULL,
		singbox_subscription_template TEXT NULL,
		singbox_settings_template TEXT NULL,
		mux_template TEXT NULL,
		client_routing_rules TEXT NULL,
		template_defaults TEXT NULL,
		subscription_announce TEXT NULL,
		subscription_announce_url TEXT NULL,
		subscription_placeholder_enabled INTEGER NULL,
		subscription_placeholder_remark TEXT NULL,
		subscription_web_push_enabled INTEGER NULL,
		subscription_path TEXT NULL,
		subscription_aliases TEXT NULL,
		subscription_ports TEXT NULL,
		created_at DATETIME NULL,
		updated_at DATETIME NULL
	)`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`CREATE TABLE admins (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		username TEXT NOT NULL,
		status TEXT NULL,
		subscription_domain TEXT NULL,
		subscription_settings TEXT NULL
	)`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO subscription_settings (
		subscription_url_prefix,
		subscription_profile_title,
		subscription_support_url,
		subscription_update_interval,
		custom_templates_directory,
		clash_subscription_template,
		clash_settings_template,
		subscription_page_template,
		home_page_template,
		v2ray_subscription_template,
		v2ray_settings_template,
		happ_subscription_template,
		incy_subscription_template,
		singbox_subscription_template,
		singbox_settings_template,
		mux_template,
		subscription_placeholder_enabled,
		subscription_placeholder_remark,
		subscription_path,
		subscription_aliases,
		subscription_ports,
		client_routing_rules
	) VALUES (
		'', 'Subscription', 'https://t.me/', '12', NULL,
		'clash/default.yml', 'clash/settings.yml',
		'subscription/index.html', 'home/index.html',
		'v2ray/default.json', 'v2ray/settings.json',
		'v2ray/default.json', 'v2ray/default.json',
		'singbox/default.json', 'singbox/settings.json',
		'mux/default.json',
		0, 'disabled', 'sub', '[]', '[]', '` + defaultClientRoutingRules + `'
	)`); err != nil {
		t.Fatal(err)
	}
	return db
}

func TestReadTemplateContentServesEmbeddedDefaultIgnoringDisk(t *testing.T) {
	db := newTemplateTestDB(t)
	defer db.Close()

	dataDir := t.TempDir()
	t.Setenv("REBECCA_DATA_DIR", dataDir)
	staleTemplatePath := filepath.Join(dataDir, "templates", "subscription", "index.html")
	if err := os.MkdirAll(filepath.Dir(staleTemplatePath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(staleTemplatePath, []byte("persistent subscription template"), 0o644); err != nil {
		t.Fatal(err)
	}

	templateRoot := t.TempDir()
	t.Chdir(templateRoot)
	appTemplatePath := filepath.Join(templateRoot, "templates", "subscription", "index.html")
	if err := os.MkdirAll(filepath.Dir(appTemplatePath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(appTemplatePath, []byte("app subscription template"), 0o644); err != nil {
		t.Fatal(err)
	}

	content, err := NewRepository(db, "sqlite").ReadTemplateContent(context.Background(), "subscription_page_template", nil)
	if err != nil {
		t.Fatal(err)
	}
	embedded, err := templates.FS.ReadFile("subscription/index.html")
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(content.Content) != strings.TrimSpace(strings.ReplaceAll(string(embedded), "\r\n", "\n")) {
		t.Fatalf("expected embedded template content, got %q", content.Content)
	}
	if !content.UseDefault {
		t.Fatal("expected use_default to be true")
	}
	if content.ResolvedPath == nil || *content.ResolvedPath != "templates/subscription/index.html" {
		t.Fatalf("unexpected resolved path %#v", content.ResolvedPath)
	}
}

func TestReadTemplateContentCustomDirectoryOnlyWhenDefaultDisabled(t *testing.T) {
	db := newTemplateTestDB(t)
	defer db.Close()
	customDir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(customDir, "subscription"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(customDir, "subscription", "index.html"), []byte("custom page"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE subscription_settings SET custom_templates_directory = ?`, customDir); err != nil {
		t.Fatal(err)
	}
	repo := NewRepository(db, "sqlite")
	ctx := context.Background()

	content, err := repo.ReadTemplateContent(ctx, "subscription_page_template", nil)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(content.Content, "custom page") || !content.UseDefault {
		t.Fatalf("custom directory must be ignored while default is on, got %q", content.Content)
	}

	if _, err := repo.UpdateSubscriptionSettings(ctx, map[string]json.RawMessage{"template_defaults": json.RawMessage(`{"subscription_page_template": false}`)}); err != nil {
		t.Fatal(err)
	}
	settings, err := repo.SubscriptionSettings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if settings.TemplateDefaults["subscription_page_template"] || !settings.TemplateDefaults["home_page_template"] {
		t.Fatalf("unexpected defaults %#v", settings.TemplateDefaults)
	}
	content, err = repo.ReadTemplateContent(ctx, "subscription_page_template", nil)
	if err != nil {
		t.Fatal(err)
	}
	if content.Content != "custom page" || content.UseDefault {
		t.Fatalf("expected custom file, got %q default=%v", content.Content, content.UseDefault)
	}

	home, err := repo.ReadTemplateContent(ctx, "home_page_template", nil)
	if err != nil {
		t.Fatal(err)
	}
	if !home.UseDefault || strings.TrimSpace(home.Content) == "" {
		t.Fatalf("other templates must stay on the embedded default, got default=%v", home.UseDefault)
	}

	if err := os.Remove(filepath.Join(customDir, "subscription", "index.html")); err != nil {
		t.Fatal(err)
	}
	content, err = repo.ReadTemplateContent(ctx, "subscription_page_template", nil)
	if err != nil {
		t.Fatal(err)
	}
	if !content.UseDefault || strings.TrimSpace(content.Content) == "" {
		t.Fatalf("missing custom file must fall back to the embedded template")
	}
}

func TestReadTemplateContentAdminDefaultOverride(t *testing.T) {
	db := newTemplateTestDB(t)
	defer db.Close()
	customDir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(customDir, "subscription"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(customDir, "subscription", "index.html"), []byte("admin page"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO admins (username, status, subscription_settings) VALUES ('a', 'active', ?)`, `{"custom_templates_directory": "`+filepath.ToSlash(customDir)+`", "template_defaults": {"subscription_page_template": false}}`); err != nil {
		t.Fatal(err)
	}
	adminID := int64(1)
	repo := NewRepository(db, "sqlite")
	content, err := repo.ReadTemplateContent(context.Background(), "subscription_page_template", &adminID)
	if err != nil {
		t.Fatal(err)
	}
	if content.Content != "admin page" || content.UseDefault {
		t.Fatalf("expected admin custom file, got default=%v", content.UseDefault)
	}
	global, err := repo.ReadTemplateContent(context.Background(), "subscription_page_template", nil)
	if err != nil {
		t.Fatal(err)
	}
	if !global.UseDefault {
		t.Fatal("global scope must stay on the embedded default")
	}
}

func TestSubscriptionAnnounceRoundTripAndLimit(t *testing.T) {
	db := newTemplateTestDB(t)
	defer db.Close()
	repo := NewRepository(db, "sqlite")
	ctx := context.Background()
	updated, err := repo.UpdateSubscriptionSettings(ctx, map[string]json.RawMessage{
		"subscription_announce":     json.RawMessage(`"  Maintenance at 02:00  "`),
		"subscription_announce_url": json.RawMessage(`"https://status.example.com"`),
	})
	if err != nil {
		t.Fatal(err)
	}
	if updated.SubscriptionAnnounce != "Maintenance at 02:00" || updated.SubscriptionAnnounceURL != "https://status.example.com" {
		t.Fatalf("unexpected announce %q %q", updated.SubscriptionAnnounce, updated.SubscriptionAnnounceURL)
	}
	tooLong, _ := json.Marshal(strings.Repeat("x", 129))
	if _, err := repo.UpdateSubscriptionSettings(ctx, map[string]json.RawMessage{"subscription_announce": tooLong}); err == nil {
		t.Fatal("expected an error for an announcement longer than 128 characters")
	}
}
