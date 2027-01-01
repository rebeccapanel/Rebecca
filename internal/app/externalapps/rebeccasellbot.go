package externalapps

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const (
	RebeccaSellBotTemplate               = "rebeccasellbot"
	rebeccaSellBotRepositoryURL          = "https://github.com/Ho3einK84/RebeccaSellBot"
	rebeccaSellBotReleaseKey             = "7maVhZYmVi9E8NH1r6g5us6Ym3mTFlWUWP7xBSFqtSI="
	rebeccaSellBotDefaultNodeMinimum     = 22
	rebeccaSellBotDefaultPostgresMinimum = 15
	maxRebeccaSellBotFiles               = 2000
)

var (
	errRebeccaSellBotUpToDate     = errors.New("RebeccaSellBot is already up to date")
	rebeccaSellBotReadyTimeout    = 30 * time.Second
	rebeccaSellBotAdminIDPattern  = regexp.MustCompile(`^[1-9][0-9]{0,15}$`)
	rebeccaSellBotSHA256Pattern   = regexp.MustCompile(`^[0-9a-fA-F]{64}$`)
	rebeccaSellBotRequiredArchive = []string{
		"package.json",
		"package-lock.json",
		"dist/index.js",
		"dist/infra/migrate.js",
		"dist/webapp/index.html",
		"drizzle/0000_initial_schema.sql",
		"drizzle/meta/_journal.json",
	}
)

type rebeccaSellBotManifest struct {
	Version         string `json:"version"`
	File            string `json:"file"`
	Size            int64  `json:"size"`
	SHA256          string `json:"sha256"`
	NodeMinimum     string `json:"node_minimum,omitempty"`
	PostgresMinimum string `json:"postgres_minimum,omitempty"`
}

type rebeccaSellBotRelease struct {
	manifest rebeccaSellBotManifest
	archive  []byte
}

func parseRebeccaSellBotMinimum(raw string, fallback, floor int, label string) (int, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return fallback, nil
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value < floor {
		return 0, fmt.Errorf("RebeccaSellBot release manifest has invalid %s", label)
	}
	return value, nil
}

func (m rebeccaSellBotManifest) nodeMinimumVersion() (int, error) {
	return parseRebeccaSellBotMinimum(m.NodeMinimum, rebeccaSellBotDefaultNodeMinimum, 20, "node_minimum")
}

func (m rebeccaSellBotManifest) postgresMinimumVersion() (int, error) {
	return parseRebeccaSellBotMinimum(m.PostgresMinimum, rebeccaSellBotDefaultPostgresMinimum, 15, "postgres_minimum")
}

func parseRebeccaSellBotManifest(raw []byte, signature, publicKey string) (rebeccaSellBotManifest, error) {
	key, keyErr := base64.StdEncoding.DecodeString(publicKey)
	signed, signatureErr := base64.StdEncoding.DecodeString(strings.TrimSpace(signature))
	if keyErr != nil || signatureErr != nil || len(key) != ed25519.PublicKeySize || !ed25519.Verify(key, raw, signed) {
		return rebeccaSellBotManifest{}, errors.New("RebeccaSellBot release signature is not valid")
	}
	var manifest rebeccaSellBotManifest
	if err := json.Unmarshal(raw, &manifest); err != nil {
		return rebeccaSellBotManifest{}, errors.New("RebeccaSellBot release manifest is not valid")
	}
	if !amoBotVersionPattern.MatchString(manifest.Version) || manifest.File != "rebeccasellbot-"+manifest.Version+".zip" ||
		manifest.Size <= 0 || manifest.Size > maxExternalAppArchiveBytes || !rebeccaSellBotSHA256Pattern.MatchString(manifest.SHA256) {
		return rebeccaSellBotManifest{}, errors.New("RebeccaSellBot release manifest is not valid")
	}
	if _, err := manifest.nodeMinimumVersion(); err != nil {
		return rebeccaSellBotManifest{}, err
	}
	if _, err := manifest.postgresMinimumVersion(); err != nil {
		return rebeccaSellBotManifest{}, err
	}
	return manifest, nil
}

func (m *Manager) rebeccaSellBotReleaseURLs() (latestBase, archiveBase string) {
	if base := strings.TrimSuffix(strings.TrimSpace(m.rebeccaSellBotReleaseBase), "/"); base != "" {
		return base + "/latest/", base + "/"
	}
	return rebeccaSellBotRepositoryURL + "/releases/latest/download/", rebeccaSellBotRepositoryURL + "/releases/download/"
}

func (m *Manager) fetchRebeccaSellBotFile(ctx context.Context, location string, limit int64) ([]byte, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, location, nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("User-Agent", "Rebecca")
	response, err := m.doExternalAppRequest(request)
	if err != nil {
		return nil, errors.New("download RebeccaSellBot release failed")
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("download RebeccaSellBot release returned HTTP %d", response.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, limit+1))
	if err != nil {
		return nil, fmt.Errorf("read RebeccaSellBot release: %w", err)
	}
	if len(data) == 0 || int64(len(data)) > limit {
		return nil, errors.New("RebeccaSellBot release file is empty or too large")
	}
	return data, nil
}

func (m *Manager) fetchRebeccaSellBotManifest(ctx context.Context) (rebeccaSellBotManifest, error) {
	latestBase, _ := m.rebeccaSellBotReleaseURLs()
	raw, err := m.fetchRebeccaSellBotFile(ctx, latestBase+"manifest.json", 64<<10)
	if err != nil {
		return rebeccaSellBotManifest{}, err
	}
	signature, err := m.fetchRebeccaSellBotFile(ctx, latestBase+"manifest.json.sig", 1<<10)
	if err != nil {
		return rebeccaSellBotManifest{}, err
	}
	publicKey := m.rebeccaSellBotPublicKey
	if publicKey == "" {
		publicKey = rebeccaSellBotReleaseKey
	}
	return parseRebeccaSellBotManifest(raw, string(signature), publicKey)
}

func (m *Manager) cachedRebeccaSellBotManifest(ctx context.Context) (rebeccaSellBotManifest, error) {
	m.rebeccaSellBotReleaseMu.Lock()
	defer m.rebeccaSellBotReleaseMu.Unlock()
	if m.rebeccaSellBotRelease.SHA256 != "" && time.Now().Before(m.rebeccaSellBotReleaseUntil) {
		return m.rebeccaSellBotRelease, nil
	}
	manifest, err := m.fetchRebeccaSellBotManifest(ctx)
	if err != nil {
		if m.rebeccaSellBotRelease.SHA256 != "" {
			return m.rebeccaSellBotRelease, nil
		}
		return rebeccaSellBotManifest{}, err
	}
	m.rebeccaSellBotRelease = manifest
	m.rebeccaSellBotReleaseUntil = time.Now().Add(10 * time.Minute)
	return manifest, nil
}

func (m *Manager) downloadRebeccaSellBot(ctx context.Context) (rebeccaSellBotRelease, error) {
	manifest, err := m.fetchRebeccaSellBotManifest(ctx)
	if err != nil {
		return rebeccaSellBotRelease{}, err
	}
	_, archiveBase := m.rebeccaSellBotReleaseURLs()
	archive, err := m.fetchRebeccaSellBotFile(ctx, archiveBase+"v"+manifest.Version+"/"+manifest.File, manifest.Size)
	if err != nil {
		return rebeccaSellBotRelease{}, err
	}
	if int64(len(archive)) != manifest.Size || !strings.EqualFold(sha256Hex(archive), manifest.SHA256) {
		return rebeccaSellBotRelease{}, errors.New("RebeccaSellBot release archive does not match its signed manifest")
	}
	return rebeccaSellBotRelease{manifest: manifest, archive: archive}, nil
}

func extractRebeccaSellBotArchive(data []byte, destination string) (string, error) {
	appDir := filepath.Join(destination, "app")
	if err := os.MkdirAll(appDir, 0o755); err != nil {
		return "", err
	}
	root, err := extractZIPArchiveUpTo(data, appDir, false, maxRebeccaSellBotFiles)
	if err != nil {
		return "", err
	}
	for _, required := range rebeccaSellBotRequiredArchive {
		if info, err := os.Stat(filepath.Join(root, filepath.FromSlash(required))); err != nil || info.IsDir() {
			return "", fmt.Errorf("RebeccaSellBot archive is missing %s", required)
		}
	}
	return root, nil
}

func rebeccaSellBotUpdateAvailable(record Record, manifest rebeccaSellBotManifest) bool {
	if record.Template != RebeccaSellBotTemplate || manifest.SHA256 == "" || manifest.Version == "" {
		return false
	}
	if strings.EqualFold(record.SourceSHA, manifest.SHA256) {
		return false
	}
	if !amoBotVersionPattern.MatchString(record.Version) {
		return true
	}
	return versionLess(record.Version, manifest.Version)
}

func pgIdentifier(value string) string {
	return `"` + strings.ReplaceAll(value, `"`, `""`) + `"`
}

func pgString(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "''") + "'"
}

func postgresRoot(parent context.Context, query string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(parent, time.Minute)
	defer cancel()
	var stdout, stderr bytes.Buffer
	command := exec.CommandContext(ctx, "runuser", "-u", "postgres", "--", "psql", "-v", "ON_ERROR_STOP=1", "-tAq")
	command.Dir = "/"
	command.Stdin = strings.NewReader(query)
	command.Stdout = &stdout
	command.Stderr = &stderr
	if err := command.Run(); err != nil {
		detail := stderr.Bytes()
		if len(bytes.TrimSpace(detail)) == 0 {
			detail = stdout.Bytes()
		}
		return stdout.Bytes(), fmt.Errorf("PostgreSQL command failed: %s", limitedExternalAppCommandOutput(detail, err))
	}
	return stdout.Bytes(), nil
}

func ensureExternalAppPostgresFree(ctx context.Context, database, username string) error {
	if !databaseNamePattern.MatchString(database) || !databaseUserPattern.MatchString(username) {
		return errors.New("invalid PostgreSQL database or user name")
	}
	query := "SELECT EXISTS(SELECT 1 FROM pg_database WHERE datname=" + pgString(database) + "), " +
		"EXISTS(SELECT 1 FROM pg_roles WHERE rolname=" + pgString(username) + ");\n"
	output, err := postgresRoot(ctx, query)
	if err != nil {
		return fmt.Errorf("check PostgreSQL database availability: %w", err)
	}
	parts := strings.Split(strings.TrimSpace(string(output)), "|")
	if len(parts) != 2 || parts[0] != "t" && parts[0] != "f" || parts[1] != "t" && parts[1] != "f" {
		return errors.New("unexpected response while checking PostgreSQL database availability")
	}
	if parts[0] != "f" || parts[1] != "f" {
		return errors.New("PostgreSQL database name or role already exists")
	}
	return nil
}

func createExternalAppPostgresDatabase(ctx context.Context, database, username, password string) error {
	if !databaseNamePattern.MatchString(database) || !databaseUserPattern.MatchString(username) {
		return errors.New("invalid PostgreSQL database or user name")
	}
	var query strings.Builder
	fmt.Fprintf(&query, "CREATE ROLE %s WITH LOGIN PASSWORD %s;\n", pgIdentifier(username), pgString(password))
	fmt.Fprintf(&query, "CREATE DATABASE %s OWNER %s ENCODING 'UTF8';\n", pgIdentifier(database), pgIdentifier(username))
	fmt.Fprintf(&query, "REVOKE ALL ON DATABASE %s FROM PUBLIC;\n", pgIdentifier(database))
	if _, err := postgresRoot(ctx, query.String()); err != nil {
		return fmt.Errorf("create isolated PostgreSQL database: %w", err)
	}
	return nil
}

func dropExternalAppPostgresDatabase(ctx context.Context, database, username string) error {
	if !databaseNamePattern.MatchString(database) || !databaseUserPattern.MatchString(username) {
		return errors.New("invalid PostgreSQL database or user name")
	}
	query := "SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE datname=" + pgString(database) + " AND pid <> pg_backend_pid();\n" +
		"DROP DATABASE IF EXISTS " + pgIdentifier(database) + ";\n" +
		"DROP ROLE IF EXISTS " + pgIdentifier(username) + ";\n"
	_, err := postgresRoot(ctx, query)
	return err
}

func dumpExternalAppPostgresDatabase(parent context.Context, database string) (*os.File, error) {
	if !databaseNamePattern.MatchString(database) {
		return nil, errors.New("application database is invalid")
	}
	dump, err := os.CreateTemp("", "rebecca-external-app-*.sql")
	if err != nil {
		return nil, err
	}
	cleanup := func(err error) (*os.File, error) {
		name := dump.Name()
		_ = dump.Close()
		_ = os.Remove(name)
		return nil, err
	}
	var stderr bytes.Buffer
	ctx, cancel := context.WithTimeout(parent, 10*time.Minute)
	defer cancel()
	command := exec.CommandContext(ctx, "runuser", "-u", "postgres", "--", "pg_dump", "--no-owner", "--no-privileges", "--clean", "--if-exists", database)
	command.Dir = "/"
	command.Stdout = dump
	command.Stderr = &stderr
	if err := command.Run(); err != nil {
		return cleanup(fmt.Errorf("export PostgreSQL database: %s", limitedExternalAppCommandOutput(stderr.Bytes(), err)))
	}
	if err := dump.Sync(); err != nil {
		return cleanup(err)
	}
	if _, err := dump.Seek(0, io.SeekStart); err != nil {
		return cleanup(err)
	}
	return dump, nil
}

func rebeccaSellBotEnv(record Record, botToken, adminID, dbPassword, webhookSecret, panelCredentialsKey string) string {
	return fmt.Sprintf(`NODE_ENV=production
EXTERNAL_APP_MODE=rebecca
BOT_TOKEN=%s
ADMIN_IDS=%s
DATABASE_URL=postgres://%s:%s@127.0.0.1:5432/%s
DATABASE_POOL_SIZE=10
WEBAPP_URL=%s
WEBHOOK_SECRET_TOKEN=%s
PANEL_CREDENTIALS_KEY=%s
`, botToken, adminID, record.DatabaseUser, dbPassword, record.Database, externalAppPublicURL(record), webhookSecret, panelCredentialsKey)
}

func waitForRebeccaSellBotReady(ctx context.Context, port int) error {
	endpoint := "http://" + net.JoinHostPort("127.0.0.1", strconv.Itoa(port)) + "/readyz"
	client := &http.Client{
		Transport: &http.Transport{Proxy: nil},
		Timeout:   2 * time.Second,
	}
	defer client.CloseIdleConnections()
	deadline := time.Now().Add(rebeccaSellBotReadyTimeout)
	for time.Now().Before(deadline) {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
		if err != nil {
			return err
		}
		response, err := client.Do(req)
		if err == nil {
			_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, 4096))
			response.Body.Close()
			if response.StatusCode == http.StatusOK {
				return nil
			}
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(250 * time.Millisecond):
		}
	}
	return errors.New("RebeccaSellBot did not report ready on /readyz within 30 seconds")
}

func (m *Manager) ensureRebeccaSellBotInstallTargetsFree(ctx context.Context, record Record) error {
	for _, target := range []string{
		record.Root,
		record.UnitConfig,
		m.recordPathFor(record),
		m.secretPathFor(record),
	} {
		if _, err := os.Stat(target); err == nil {
			return errExternalAppExists
		} else if !os.IsNotExist(err) {
			return err
		}
	}
	if externalAppSystemUserExists(ctx, record.SystemUser) {
		return errExternalAppExists
	}
	return ensureExternalAppPostgresFree(ctx, record.Database, record.DatabaseUser)
}

func (m *Manager) installRebeccaSellBot(ctx context.Context, request InstallRequest) (PublicRecord, error) {
	if !m.operationMu.TryLock() {
		return PublicRecord{}, errExternalAppBusy
	}
	defer m.operationMu.Unlock()
	request.Domain = strings.TrimSpace(request.Domain)
	request.BotToken = strings.TrimSpace(request.BotToken)
	request.AdminID = strings.TrimSpace(request.AdminID)
	if !mirzaBotTokenPattern.MatchString(request.BotToken) || !rebeccaSellBotAdminIDPattern.MatchString(request.AdminID) {
		return PublicRecord{}, errors.New("a valid Telegram bot token and numeric Telegram admin ID are required")
	}
	if ok, detail := m.hostingSupported(); !ok {
		return PublicRecord{}, fmt.Errorf("%w: %s", errExternalAppUnsupported, detail)
	}
	domain, err := m.certificateDomain(ctx, request.Domain)
	if err != nil {
		return PublicRecord{}, err
	}
	if err := m.ensureBotTokenAvailable(request.BotToken); err != nil {
		return PublicRecord{}, err
	}
	botUsername, err := m.telegramBotUsername(ctx, request.BotToken)
	if err != nil {
		return PublicRecord{}, err
	}
	release, err := m.downloadRebeccaSellBot(ctx)
	if err != nil {
		return PublicRecord{}, err
	}
	nodeMinimum, err := release.manifest.nodeMinimumVersion()
	if err != nil {
		return PublicRecord{}, err
	}
	postgresMinimum, err := release.manifest.postgresMinimumVersion()
	if err != nil {
		return PublicRecord{}, err
	}
	if err := prepareExternalAppNodeHostVersion(ctx, nodeMinimum); err != nil {
		return PublicRecord{}, err
	}
	if err := prepareExternalAppPostgresHost(ctx, postgresMinimum); err != nil {
		return PublicRecord{}, err
	}
	if err := m.prepareStorage(); err != nil {
		return PublicRecord{}, err
	}
	stage, err := os.MkdirTemp(m.baseDir, ".rebeccasellbot-install-")
	if err != nil {
		return PublicRecord{}, err
	}
	defer os.RemoveAll(stage)
	sourceRoot, err := extractRebeccaSellBotArchive(release.archive, stage)
	if err != nil {
		return PublicRecord{}, err
	}
	suffix, err := randomHex(6)
	if err != nil {
		return PublicRecord{}, err
	}
	mountPath := "bot" + suffix
	if m.mountExists(domain, mountPath) {
		return PublicRecord{}, errExternalAppExists
	}
	record := Record{
		ID:           suffix,
		Template:     RebeccaSellBotTemplate,
		Name:         "RebeccaSellBot @" + botUsername,
		Domain:       domain,
		Path:         mountPath,
		Runtime:      "node",
		Version:      release.manifest.Version,
		SourceSHA:    release.manifest.SHA256,
		InstalledAt:  time.Now().UTC().Format(time.RFC3339),
		BotUsername:  botUsername,
		Root:         filepath.Join(m.appsDir(), suffix),
		Port:         m.allocateExternalAppNodePort(suffix),
		Service:      "rebecca-node-" + suffix + ".service",
		UnitConfig:   filepath.Join("/etc/systemd/system", "rebecca-node-"+suffix+".service"),
		SystemUser:   "rbnode_" + suffix,
		Database:     "rb_rsb_" + suffix,
		DatabaseUser: "rb_rsb_" + suffix,
		storageBase:  m.baseDir,
	}
	if err := m.ensureRebeccaSellBotInstallTargetsFree(ctx, record); err != nil {
		return PublicRecord{}, err
	}

	var userCreated, appCreated, databaseCreated, unitCreated, webhookPossible bool
	var rollbackRecord func()
	completed := false
	defer func() {
		if completed {
			return
		}
		if rollbackRecord != nil {
			rollbackRecord()
		}
		_ = os.Remove(m.recordPathFor(record))
		_ = os.Remove(m.secretPathFor(record))
		if unitCreated {
			_, _ = runExternalAppCommand(context.Background(), time.Minute, "systemctl", "disable", "--now", record.Service)
			_ = os.Remove(record.UnitConfig)
			_, _ = runExternalAppCommand(context.Background(), time.Minute, "systemctl", "daemon-reload")
		}
		if webhookPossible {
			_ = m.deleteTelegramWebhook(context.Background(), request.BotToken)
		}
		if databaseCreated {
			_ = dropExternalAppPostgresDatabase(context.Background(), record.Database, record.DatabaseUser)
		}
		if appCreated {
			_ = os.RemoveAll(record.Root)
		}
		if userCreated {
			_, _ = runExternalAppCommand(context.Background(), time.Minute, "userdel", record.SystemUser)
		}
	}()

	if _, err := runExternalAppCommand(ctx, time.Minute, "useradd", "--system", "--user-group", "--home-dir", record.Root, "--shell", "/usr/sbin/nologin", "--no-create-home", record.SystemUser); err != nil {
		return PublicRecord{}, fmt.Errorf("create isolated Node.js user: %w", err)
	}
	userCreated = true
	if err := os.Rename(sourceRoot, record.Root); err != nil {
		return PublicRecord{}, fmt.Errorf("install RebeccaSellBot files: %w", err)
	}
	appCreated = true
	uid, gid, err := unixUserIDs(ctx, record.SystemUser)
	if err != nil {
		return PublicRecord{}, err
	}
	if err := prepareOwnedExternalAppTree(record.Root, uid, gid); err != nil {
		return PublicRecord{}, err
	}
	dbPassword, err := randomHex(24)
	if err != nil {
		return PublicRecord{}, err
	}
	webhookSecret, err := randomHex(32)
	if err != nil {
		return PublicRecord{}, err
	}
	panelCredentialsKey, err := randomHex(32)
	if err != nil {
		return PublicRecord{}, err
	}
	if err := createExternalAppPostgresDatabase(ctx, record.Database, record.DatabaseUser, dbPassword); err != nil {
		return PublicRecord{}, err
	}
	databaseCreated = true
	envPath := filepath.Join(record.Root, ".env")
	envContent := rebeccaSellBotEnv(record, request.BotToken, request.AdminID, dbPassword, webhookSecret, panelCredentialsKey)
	if err := os.WriteFile(envPath, []byte(envContent), 0o600); err != nil {
		return PublicRecord{}, fmt.Errorf("write RebeccaSellBot environment: %w", err)
	}
	if err := os.Chown(envPath, uid, gid); err != nil {
		return PublicRecord{}, err
	}
	if err := runExternalAppNodeCommand(ctx, record, 15*time.Minute, "ci", "--omit=dev", "--no-audit", "--no-fund"); err != nil {
		return PublicRecord{}, err
	}
	if err := runExternalAppNodeCommand(ctx, record, 5*time.Minute, "run", "db:migrate"); err != nil {
		return PublicRecord{}, err
	}
	if err := writeAtomicFile(record.UnitConfig, []byte(externalAppNodeUnit(record)), 0o644); err != nil {
		return PublicRecord{}, err
	}
	unitCreated = true
	if _, err := runExternalAppCommand(ctx, time.Minute, "systemctl", "daemon-reload"); err != nil {
		return PublicRecord{}, fmt.Errorf("reload systemd: %w", err)
	}
	if err := m.writeSecrets(record, secrets{BotToken: request.BotToken, WebhookSecret: webhookSecret}); err != nil {
		return PublicRecord{}, err
	}
	if err := m.writeRecord(record); err != nil {
		return PublicRecord{}, err
	}
	webhookPossible = true
	rollbackRecord, err = m.withEnabledRecord(record, func() error {
		if err := startExternalAppNode(ctx, record); err != nil {
			return err
		}
		return waitForRebeccaSellBotReady(ctx, record.Port)
	})
	if err != nil {
		return PublicRecord{}, err
	}
	record.Enabled = true
	if err := m.writeRecord(record); err != nil {
		return PublicRecord{}, err
	}
	m.setRecord(record)
	completed = true
	return publicExternalAppRecord(record), nil
}

func (m *Manager) updateRebeccaSellBot(ctx context.Context, identifier string) (PublicRecord, error) {
	if !m.operationMu.TryLock() {
		return PublicRecord{}, errExternalAppBusy
	}
	defer m.operationMu.Unlock()
	record, ok := m.Lookup(identifier)
	if !ok {
		return PublicRecord{}, errExternalAppNotFound
	}
	if record.Template != RebeccaSellBotTemplate {
		return PublicRecord{}, errors.New("only MirzaBot and RebeccaSellBot applications support automatic updates")
	}
	release, err := m.downloadRebeccaSellBot(ctx)
	if err != nil {
		return PublicRecord{}, err
	}
	m.rebeccaSellBotReleaseMu.Lock()
	m.rebeccaSellBotRelease = release.manifest
	m.rebeccaSellBotReleaseUntil = time.Now().Add(10 * time.Minute)
	m.rebeccaSellBotReleaseMu.Unlock()
	if !rebeccaSellBotUpdateAvailable(record, release.manifest) {
		return PublicRecord{}, errRebeccaSellBotUpToDate
	}
	nodeMinimum, err := release.manifest.nodeMinimumVersion()
	if err != nil {
		return PublicRecord{}, err
	}
	postgresMinimum, err := release.manifest.postgresMinimumVersion()
	if err != nil {
		return PublicRecord{}, err
	}
	if err := prepareExternalAppNodeHostVersion(ctx, nodeMinimum); err != nil {
		return PublicRecord{}, err
	}
	if err := prepareExternalAppPostgresHost(ctx, postgresMinimum); err != nil {
		return PublicRecord{}, err
	}
	envPath := filepath.Join(record.Root, ".env")
	envContent, err := os.ReadFile(envPath)
	if err != nil {
		return PublicRecord{}, fmt.Errorf("preserve RebeccaSellBot environment: %w", err)
	}
	uid, gid, err := unixUserIDs(ctx, record.SystemUser)
	if err != nil {
		return PublicRecord{}, err
	}
	stage, err := os.MkdirTemp(m.baseDir, ".rebeccasellbot-update-")
	if err != nil {
		return PublicRecord{}, err
	}
	defer os.RemoveAll(stage)
	if err := os.Chmod(stage, 0o711); err != nil {
		return PublicRecord{}, err
	}
	nextRoot, err := extractRebeccaSellBotArchive(release.archive, stage)
	if err != nil {
		return PublicRecord{}, err
	}
	if err := prepareOwnedExternalAppTree(nextRoot, uid, gid); err != nil {
		return PublicRecord{}, err
	}
	nextEnvPath := filepath.Join(nextRoot, ".env")
	if err := os.WriteFile(nextEnvPath, envContent, 0o600); err != nil {
		return PublicRecord{}, fmt.Errorf("restore RebeccaSellBot environment: %w", err)
	}
	if err := os.Chown(nextEnvPath, uid, gid); err != nil {
		return PublicRecord{}, err
	}
	stagedRecord := record
	stagedRecord.Root = nextRoot
	if err := runExternalAppNodeCommand(ctx, stagedRecord, 15*time.Minute, "ci", "--omit=dev", "--no-audit", "--no-fund"); err != nil {
		return PublicRecord{}, err
	}
	if err := runExternalAppNodeCommand(ctx, stagedRecord, 5*time.Minute, "run", "db:migrate"); err != nil {
		return PublicRecord{}, err
	}
	if record.Enabled {
		if err := stopExternalAppNode(ctx, record); err != nil {
			return PublicRecord{}, err
		}
	}
	previousRoot := filepath.Join(stage, ".previous")
	if err := os.Rename(record.Root, previousRoot); err != nil {
		if record.Enabled {
			_ = startExternalAppNode(context.Background(), record)
		}
		return PublicRecord{}, fmt.Errorf("stage current RebeccaSellBot files: %w", err)
	}
	if err := os.Rename(nextRoot, record.Root); err != nil {
		_ = os.Rename(previousRoot, record.Root)
		if record.Enabled {
			_ = startExternalAppNode(context.Background(), record)
		}
		return PublicRecord{}, fmt.Errorf("activate RebeccaSellBot update: %w", err)
	}
	rollback := func() error {
		failedRoot := filepath.Join(stage, ".failed")
		if err := os.Rename(record.Root, failedRoot); err != nil {
			return err
		}
		if err := os.Rename(previousRoot, record.Root); err != nil {
			_ = os.Rename(failedRoot, record.Root)
			return err
		}
		return nil
	}
	if record.Enabled {
		if err := startExternalAppNode(ctx, record); err != nil {
			_ = stopExternalAppNode(context.Background(), record)
			if rollbackErr := rollback(); rollbackErr != nil {
				return PublicRecord{}, fmt.Errorf("restart RebeccaSellBot after update: %v; rollback failed: %w", err, rollbackErr)
			}
			_ = startExternalAppNode(context.Background(), record)
			return PublicRecord{}, err
		}
		if err := waitForRebeccaSellBotReady(ctx, record.Port); err != nil {
			_ = stopExternalAppNode(context.Background(), record)
			if rollbackErr := rollback(); rollbackErr != nil {
				return PublicRecord{}, fmt.Errorf("verify RebeccaSellBot after update: %v; rollback failed: %w", err, rollbackErr)
			}
			_ = startExternalAppNode(context.Background(), record)
			return PublicRecord{}, err
		}
	}
	updated := record
	updated.Version = release.manifest.Version
	updated.SourceSHA = release.manifest.SHA256
	if err := m.writeRecord(updated); err != nil {
		if record.Enabled {
			_ = stopExternalAppNode(context.Background(), record)
		}
		if rollbackErr := rollback(); rollbackErr != nil {
			return PublicRecord{}, fmt.Errorf("save RebeccaSellBot version: %v; rollback failed: %w", err, rollbackErr)
		}
		if record.Enabled {
			_ = startExternalAppNode(context.Background(), record)
		}
		return PublicRecord{}, err
	}
	m.setRecord(updated)
	return publicExternalAppRecord(updated), nil
}
