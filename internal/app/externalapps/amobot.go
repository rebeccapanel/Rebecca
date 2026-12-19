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
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	AmoBotTemplate       = "amobot"
	amoBotRepositoryURL  = "https://github.com/amir-aghajani/amo-bot"
	amoBotReleaseKey     = "2JiuPaQgB+lOtw3ApTK5KJ7KD7f81MIpeQU5AClC7S0="
	amoBotWebRoot        = "public"
	amoBotPreferredPHP   = "8.4"
	amoBotInitScriptName = ".rebecca-init.php"
	maxAmoBotFiles       = 20000
)

var (
	amoBotVersionPattern       = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+$`)
	amoBotPanelUsernamePattern = regexp.MustCompile(`^[A-Za-z0-9._@-]{2,64}$`)
	amoBotPHPExtensions        = []string{"pdo_mysql", "curl", "mbstring", "openssl", "bcmath", "fileinfo", "zlib", "gd", "zip", "sodium"}
)

type amoBotManifest struct {
	Version     string            `json:"version"`
	File        string            `json:"file"`
	Size        int64             `json:"size"`
	SHA256      string            `json:"sha256"`
	PHPMinimums map[string]string `json:"php_minimums"`
}

type amoBotRelease struct {
	manifest amoBotManifest
	archive  []byte
}

func isHostedBot(template string) bool {
	return template == AmoBotTemplate || template == RebeccaSellBotTemplate || IsTelegramBotTemplate(template)
}

func parseAmoBotManifest(raw []byte, signature, publicKey string) (amoBotManifest, error) {
	key, keyErr := base64.StdEncoding.DecodeString(publicKey)
	signed, signatureErr := base64.StdEncoding.DecodeString(strings.TrimSpace(signature))
	if keyErr != nil || signatureErr != nil || len(key) != ed25519.PublicKeySize || !ed25519.Verify(key, raw, signed) {
		return amoBotManifest{}, errors.New("AmoBot release signature is not valid")
	}
	var manifest amoBotManifest
	if err := json.Unmarshal(raw, &manifest); err != nil {
		return amoBotManifest{}, errors.New("AmoBot release manifest is not valid")
	}
	if !amoBotVersionPattern.MatchString(manifest.Version) || manifest.File != "amobot-"+manifest.Version+".zip" ||
		manifest.Size <= 0 || manifest.Size > maxExternalAppArchiveBytes || len(manifest.SHA256) != 64 {
		return amoBotManifest{}, errors.New("AmoBot release manifest is not valid")
	}
	return manifest, nil
}

func (m *Manager) fetchAmoBotFile(ctx context.Context, location string, limit int64) ([]byte, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, location, nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("User-Agent", "Rebecca")
	response, err := m.doExternalAppRequest(request)
	if err != nil {
		return nil, errors.New("download AmoBot release failed")
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("download AmoBot release returned HTTP %d", response.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, limit+1))
	if err != nil {
		return nil, fmt.Errorf("read AmoBot release: %w", err)
	}
	if len(data) == 0 || int64(len(data)) > limit {
		return nil, errors.New("AmoBot release file is empty or too large")
	}
	return data, nil
}

func (m *Manager) downloadAmoBot(ctx context.Context) (amoBotRelease, error) {
	latest := amoBotRepositoryURL + "/releases/latest/download/"
	raw, err := m.fetchAmoBotFile(ctx, latest+"release.json", 64<<10)
	if err != nil {
		return amoBotRelease{}, err
	}
	signature, err := m.fetchAmoBotFile(ctx, latest+"release.json.sig", 1<<10)
	if err != nil {
		return amoBotRelease{}, err
	}
	manifest, err := parseAmoBotManifest(raw, string(signature), amoBotReleaseKey)
	if err != nil {
		return amoBotRelease{}, err
	}
	archive, err := m.fetchAmoBotFile(ctx, amoBotRepositoryURL+"/releases/download/v"+manifest.Version+"/"+manifest.File, manifest.Size)
	if err != nil {
		return amoBotRelease{}, err
	}
	if int64(len(archive)) != manifest.Size || !strings.EqualFold(sha256Hex(archive), manifest.SHA256) {
		return amoBotRelease{}, errors.New("AmoBot release archive does not match its signed manifest")
	}
	return amoBotRelease{manifest: manifest, archive: archive}, nil
}

func extractAmoBotArchive(data []byte, destination string) (string, error) {
	root, err := extractZIPArchiveUpTo(data, destination, true, maxAmoBotFiles)
	if err != nil {
		return "", err
	}
	for _, required := range []string{"bootstrap/app.php", "vendor/autoload.php", "bin/console", "public/index.php", "public/admin/index.html"} {
		if info, err := os.Stat(filepath.Join(root, filepath.FromSlash(required))); err != nil || info.IsDir() {
			return "", fmt.Errorf("AmoBot archive is missing %s", required)
		}
	}
	return root, nil
}

func versionNumbers(version string) []int {
	var numbers []int
	for _, part := range strings.SplitN(version, ".", 3) {
		end := 0
		for end < len(part) && part[end] >= '0' && part[end] <= '9' {
			end++
		}
		number, _ := strconv.Atoi(part[:end])
		numbers = append(numbers, number)
	}
	for len(numbers) < 3 {
		numbers = append(numbers, 0)
	}
	return numbers
}

func versionLess(left, right string) bool {
	a, b := versionNumbers(left), versionNumbers(right)
	for i := range a {
		if a[i] != b[i] {
			return a[i] < b[i]
		}
	}
	return false
}

func amoBotPHPAccepted(version string, minimums map[string]string) bool {
	numbers := versionNumbers(version)
	branch := fmt.Sprintf("%d.%d", numbers[0], numbers[1])
	if minimum, ok := minimums[branch]; ok {
		return !versionLess(version, minimum)
	}
	if len(minimums) == 0 {
		return false
	}
	for listed := range minimums {
		if !versionLess(listed, branch) {
			return false
		}
	}
	return true
}

func findAmoBotPHP(ctx context.Context, minimums map[string]string) (string, bool) {
	pools, _ := filepath.Glob("/etc/php/*/fpm/pool.d")
	var branches []string
	for _, pool := range pools {
		branches = append(branches, filepath.Base(filepath.Dir(filepath.Dir(pool))))
	}
	sort.Slice(branches, func(i, j int) bool { return versionLess(branches[j], branches[i]) })
	probe := `echo PHP_VERSION; foreach (array_slice($argv, 1) as $e) { if (!extension_loaded($e)) { exit(1); } }`
	for _, branch := range branches {
		output, err := runExternalAppCommand(ctx, time.Minute, "php"+branch, append([]string{"-r", probe, "--"}, amoBotPHPExtensions...)...)
		if err != nil || !amoBotPHPAccepted(strings.TrimSpace(string(output)), minimums) {
			continue
		}
		if _, err := exec.LookPath("php-fpm" + branch); err != nil {
			continue
		}
		return branch, true
	}
	return "", false
}

func prepareAmoBotPHP(ctx context.Context, minimums map[string]string) (string, error) {
	if branch, ok := findAmoBotPHP(ctx, minimums); ok {
		return branch, nil
	}
	minimum := minimums[amoBotPreferredPHP]
	if minimum == "" {
		return "", errors.New("AmoBot release does not support PHP " + amoBotPreferredPHP)
	}
	binary := "/usr/local/bin/rebecca"
	if _, err := os.Stat(binary); err != nil {
		binary = "rebecca"
	}
	output, err := runExternalAppCommand(ctx, 15*time.Minute, binary, "prepare-external-app-php", amoBotPreferredPHP, minimum)
	if err != nil {
		return "", fmt.Errorf("prepare PHP %s or newer for AmoBot: %s", minimum, limitedExternalAppCommandOutput(output, err))
	}
	if branch, ok := findAmoBotPHP(ctx, minimums); ok {
		return branch, nil
	}
	return "", fmt.Errorf("AmoBot needs PHP %s or newer with %s", minimum, strings.Join(amoBotPHPExtensions, ", "))
}

const amoBotInitScript = `<?php
$input = json_decode(stream_get_contents(STDIN), true, 8, JSON_THROW_ON_ERROR);
$app = require __DIR__ . '/bootstrap/app.php';
$installer = $app->container()->get(App\Modules\Installer\Services\Installer::class);
try {
    if ($argv[1] === 'database') {
        $installer->saveDatabase($input['database']);
    } else {
        $installer->createTables();
        $installer->saveAdmin($input['admin']);
        $installer->saveSite($input['site']);
        $installer->finish();
    }
} catch (Throwable $e) {
    $details = property_exists($e, 'errors') || method_exists($e, 'errors') ? json_encode(method_exists($e, 'errors') ? $e->errors() : $e->errors, JSON_UNESCAPED_UNICODE) : '';
    fwrite(STDERR, get_class($e) . ': ' . $e->getMessage() . ' ' . $details . PHP_EOL);
    exit(1);
}
`

func runAmoBotPHP(ctx context.Context, record Record, input []byte, args ...string) error {
	commandCtx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	command := exec.CommandContext(commandCtx, "runuser", append([]string{"-u", record.SystemUser, "--", "php" + record.PHPVersion}, args...)...)
	command.Dir = record.Root
	command.Stdin = bytes.NewReader(input)
	output, err := command.CombinedOutput()
	if err != nil {
		return errors.New(limitedExternalAppCommandOutput(output, err))
	}
	return nil
}

func initializeAmoBot(ctx context.Context, record Record, uid, gid int, input map[string]any) error {
	script := filepath.Join(record.Root, amoBotInitScriptName)
	if err := os.WriteFile(script, []byte(amoBotInitScript), 0o600); err != nil {
		return err
	}
	defer os.Remove(script)
	if err := os.Chown(script, uid, gid); err != nil {
		return err
	}
	payload, err := json.Marshal(input)
	if err != nil {
		return err
	}
	for _, step := range []string{"database", "finish"} {
		if err := runAmoBotPHP(ctx, record, payload, amoBotInitScriptName, step); err != nil {
			return fmt.Errorf("set up AmoBot (%s): %w", step, err)
		}
	}
	return nil
}

func writeAmoBotCron(record Record) error {
	content := fmt.Sprintf("SHELL=/bin/sh\nPATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin\nMAILTO=\"\"\n\n* * * * * %s cd %s && php%s bin/console schedule:run --quiet >> storage/logs/cron.log 2>&1\n",
		record.SystemUser, shellQuote(record.Root), record.PHPVersion)
	return writeAtomicFile(record.CronConfig, []byte(content), 0o644)
}

func (m *Manager) registerAmoBot(ctx context.Context, record Record) error {
	if err := runAmoBotPHP(ctx, record, nil, "bin/console", "bot:webhook:set", "--no-interaction"); err != nil {
		return fmt.Errorf("register the AmoBot webhook: %w", err)
	}
	return nil
}

func (m *Manager) installAmoBot(ctx context.Context, request InstallRequest) (PublicRecord, error) {
	if !m.operationMu.TryLock() {
		return PublicRecord{}, errExternalAppBusy
	}
	defer m.operationMu.Unlock()
	request.BotToken = strings.TrimSpace(request.BotToken)
	request.PanelUsername = strings.TrimSpace(request.PanelUsername)
	if !mirzaBotTokenPattern.MatchString(request.BotToken) {
		return PublicRecord{}, errors.New("a valid Telegram bot token is required")
	}
	if !amoBotPanelUsernamePattern.MatchString(request.PanelUsername) {
		return PublicRecord{}, errors.New("the panel username needs 2 to 64 Latin letters, digits or . _ @ -")
	}
	if len(request.PanelPassword) < 8 || len(request.PanelPassword) > 72 {
		return PublicRecord{}, errors.New("the panel password needs 8 to 72 characters")
	}
	if ok, detail := m.mirzaSupported(); !ok {
		return PublicRecord{}, fmt.Errorf("%w: %s", errExternalAppUnsupported, detail)
	}
	domain, err := m.certificateDomain(ctx, strings.TrimSpace(request.Domain))
	if err != nil {
		return PublicRecord{}, err
	}
	if err := m.ensureBotTokenAvailable(request.BotToken); err != nil {
		return PublicRecord{}, err
	}
	if err := prepareExternalAppHost(ctx); err != nil {
		return PublicRecord{}, err
	}
	botUsername, err := m.telegramBotUsername(ctx, request.BotToken)
	if err != nil {
		return PublicRecord{}, err
	}
	release, err := m.downloadAmoBot(ctx)
	if err != nil {
		return PublicRecord{}, err
	}
	phpVersion, err := prepareAmoBotPHP(ctx, release.manifest.PHPMinimums)
	if err != nil {
		return PublicRecord{}, err
	}
	if err := m.prepareStorage(); err != nil {
		return PublicRecord{}, err
	}
	stage, err := os.MkdirTemp(m.baseDir, ".amobot-install-")
	if err != nil {
		return PublicRecord{}, err
	}
	defer os.RemoveAll(stage)
	sourceRoot, err := extractAmoBotArchive(release.archive, stage)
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
		Template:     AmoBotTemplate,
		Name:         "AmoBot @" + botUsername,
		Domain:       domain,
		Path:         mountPath,
		Runtime:      "php",
		Version:      release.manifest.Version,
		SourceSHA:    release.manifest.SHA256,
		InstalledAt:  time.Now().UTC().Format(time.RFC3339),
		PHPVersion:   phpVersion,
		BotUsername:  botUsername,
		IndexFile:    "index.php",
		Root:         filepath.Join(m.appsDir(), suffix),
		Socket:       filepath.Join("/run/php", "rebecca-"+suffix+".sock"),
		PoolConfig:   filepath.Join("/etc/php", phpVersion, "fpm", "pool.d", "rebecca-"+suffix+".conf"),
		CronConfig:   filepath.Join("/etc/cron.d", "rebecca-php-"+suffix),
		Service:      "php" + phpVersion + "-fpm",
		SystemUser:   "rbphp_" + suffix,
		Database:     "rb_amo_" + suffix,
		DatabaseUser: "rbm_" + suffix,
		storageBase:  m.baseDir,
	}
	if err := m.ensureMirzaInstallTargetsFree(ctx, record); err != nil {
		return PublicRecord{}, err
	}

	var userCreated, appCreated, databaseCreated, poolCreated, cronCreated, webhookSet bool
	completed := false
	defer func() {
		if completed {
			return
		}
		if webhookSet {
			_ = m.deleteTelegramWebhook(context.Background(), request.BotToken)
		}
		m.removeRecord(record.ID)
		_ = os.Remove(m.recordPathFor(record))
		_ = os.Remove(m.secretPathFor(record))
		if cronCreated {
			_ = os.Remove(record.CronConfig)
		}
		if poolCreated {
			_ = os.Remove(record.PoolConfig)
			_, _ = runExternalAppCommand(context.Background(), time.Minute, "systemctl", "reload", record.Service)
		}
		if databaseCreated {
			_ = m.dropExternalAppDatabase(context.Background(), record.Database, record.DatabaseUser)
		}
		if appCreated {
			_ = os.RemoveAll(record.Root)
		}
		if userCreated {
			_, _ = runExternalAppCommand(context.Background(), time.Minute, "userdel", record.SystemUser)
		}
	}()

	if _, err := runExternalAppCommand(ctx, time.Minute, "useradd", "--system", "--user-group", "--home-dir", record.Root, "--shell", "/usr/sbin/nologin", "--no-create-home", record.SystemUser); err != nil {
		return PublicRecord{}, fmt.Errorf("create isolated PHP user: %w", err)
	}
	userCreated = true
	if err := os.Rename(sourceRoot, record.Root); err != nil {
		return PublicRecord{}, fmt.Errorf("install AmoBot source: %w", err)
	}
	appCreated = true
	uid, gid, err := unixUserIDs(ctx, record.SystemUser)
	if err != nil {
		return PublicRecord{}, err
	}
	if err := prepareOwnedExternalAppTree(record.Root, uid, gid); err != nil {
		return PublicRecord{}, err
	}
	databasePassword, err := randomHex(24)
	if err != nil {
		return PublicRecord{}, err
	}
	if err := m.ensureExternalAppDatabaseFree(ctx, record.Database, record.DatabaseUser); err != nil {
		return PublicRecord{}, err
	}
	databaseCreated = true
	if err := m.createExternalAppDatabase(ctx, record.Database, record.DatabaseUser, databasePassword); err != nil {
		return PublicRecord{}, err
	}
	if err := initializeAmoBot(ctx, record, uid, gid, map[string]any{
		"database": map[string]any{"driver": "mysql", "host": "localhost", "port": "3306", "database": record.Database, "username": record.DatabaseUser, "password": databasePassword},
		"admin":    map[string]any{"username": request.PanelUsername, "password": request.PanelPassword, "password_confirmation": request.PanelPassword},
		"site":     map[string]any{"name": botUsername, "url": externalAppPublicURL(record), "token": request.BotToken},
	}); err != nil {
		return PublicRecord{}, err
	}
	if err := writeExternalAppPool(record, false); err != nil {
		return PublicRecord{}, err
	}
	poolCreated = true
	if err := writeAmoBotCron(record); err != nil {
		return PublicRecord{}, err
	}
	cronCreated = true
	if err := reloadPHPFPM(ctx, record); err != nil {
		return PublicRecord{}, err
	}
	if err := m.writeSecrets(record, secrets{BotToken: request.BotToken}); err != nil {
		return PublicRecord{}, err
	}
	record.Enabled = true
	if err := m.writeRecord(record); err != nil {
		return PublicRecord{}, err
	}
	m.setRecord(record)
	webhookSet = true
	if err := m.registerAmoBot(ctx, record); err != nil {
		return PublicRecord{}, err
	}
	completed = true
	return publicExternalAppRecord(record), nil
}

func externalAppEntryURL(record Record) string {
	if record.Template == AmoBotTemplate {
		return externalAppPublicURL(record) + "/admin/"
	}
	return externalAppPublicURL(record) + "/"
}
