package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	adminapp "github.com/rebeccapanel/rebecca/internal/app/admin"
	backupapp "github.com/rebeccapanel/rebecca/internal/app/backup"
	certificateapp "github.com/rebeccapanel/rebecca/internal/app/certificates"
	externalapps "github.com/rebeccapanel/rebecca/internal/app/externalapps"
	"github.com/rebeccapanel/rebecca/internal/app/labels"
	"github.com/rebeccapanel/rebecca/internal/app/logging"
	"github.com/rebeccapanel/rebecca/internal/app/migrations"
	nodeapp "github.com/rebeccapanel/rebecca/internal/app/node"
	"github.com/rebeccapanel/rebecca/internal/app/nodecontroller"
	nordvpnapp "github.com/rebeccapanel/rebecca/internal/app/nordvpn"
	outboundsubapp "github.com/rebeccapanel/rebecca/internal/app/outboundsub"
	settingsapp "github.com/rebeccapanel/rebecca/internal/app/settings"
	systemapp "github.com/rebeccapanel/rebecca/internal/app/system"
	telegramapp "github.com/rebeccapanel/rebecca/internal/app/telegram"
	"github.com/rebeccapanel/rebecca/internal/app/usage"
	userapp "github.com/rebeccapanel/rebecca/internal/app/user"
	warpapp "github.com/rebeccapanel/rebecca/internal/app/warp"
	webhookapp "github.com/rebeccapanel/rebecca/internal/app/webhook"
	"github.com/rebeccapanel/rebecca/internal/app/xrayconfig"
	"github.com/rebeccapanel/rebecca/internal/platform/db"
)

type Server struct {
	cfg                  Config
	db                   *sql.DB
	dialect              string
	adminRepo            adminapp.Repository
	adminAuth            adminapp.Authenticator
	nodeController       nodecontroller.Controller
	nodeMutations        nodeapp.Repository
	nodeProxyPasswords   *nodeapp.ProxyPasswords
	systemService        *systemapp.Service
	maintenance          *systemapp.MaintenanceService
	usageService         usage.Service
	userService          userapp.Service
	labels               labels.Store
	warpService          warpapp.Service
	nordService          nordvpnapp.Service
	outboundSubs         outboundsubapp.Service
	configRepo           xrayconfig.Repository
	settingsRepo         settingsapp.Repository
	telegramRepo         telegramapp.Repository
	telegramSender       telegramapp.Sender
	telegramReports      telegramapp.Reporter
	telegramBackup       telegramapp.BackupDelivery
	webhookRepo          webhookapp.Repository
	webhookDispatch      webhookapp.Dispatcher
	backupService        *backupapp.Service
	certificateManager   *certificateapp.Manager
	externalApps         *externalapps.Manager
	sponsors             *sponsorManager
	backgroundOnce       sync.Once
	nodeCoordinator      *nodecontroller.Coordinator
	nodesBulkMu          sync.Mutex
	liveUserSpeedsMu     sync.RWMutex
	liveUserSpeeds       map[int64]liveUserSpeed
	liveUserSpeedTotals  map[liveUserSpeedScope]liveUserSpeedTotal
	liveUserGlobalSpeed  liveUserSpeedTotal
	sessionAdmissionMu   sync.Mutex
	loginLimiter         loginRateLimiter
	subPushEnabled       atomic.Bool
	subPushLimiter       subPushRateLimiter
	subPushEvalRunning   atomic.Bool
	vapidPublicMu        sync.RWMutex
	vapidPublicKey       string
	pushHostMu           sync.RWMutex
	cachedPushHost       string
	pushClient           *http.Client
	operators            *operatorResolver
	recentActionsEnabled bool

	nodeControlMu             sync.RWMutex
	nodeControlRestorePending bool
	nodeControlProblem        nodeControlProblem
	nodeControlCertificate    *nodeControlCertificateInfo
}

func New(cfg Config) (*Server, error) {
	pool, err := db.Open(cfg.Database)
	if err != nil {
		return nil, err
	}
	migrationCtx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	if err := migrations.RunMigrations(migrationCtx, pool.DB, pool.Dialect); err != nil {
		return nil, fmt.Errorf("run database migrations: %w", err)
	}
	if err := checkDatabaseIntegrity(migrationCtx, pool.DB); err != nil {
		return nil, fmt.Errorf("database integrity check: %w", err)
	}
	cfg.NodeControlKeyFile = firstNonEmpty(cfg.NodeControlKeyFile, filepath.Join(firstNonEmpty(cfg.CertificateBase, "/var/lib/rebecca"), "node-control.key"))
	cfg.NodeProxyKeyFile = firstNonEmpty(cfg.NodeProxyKeyFile, filepath.Join(firstNonEmpty(cfg.CertificateBase, "/var/lib/rebecca"), "node-proxy.key"))
	proxyPasswords, err := nodeapp.LoadProxyPasswords(migrationCtx, pool.DB, cfg.NodeProxyKeyFile)
	if err != nil {
		_ = pool.DB.Close()
		return nil, fmt.Errorf("prepare forward-proxy credentials: %w", err)
	}
	adminRepo := adminapp.NewRepository(pool.DB, pool.Dialect)
	nodeRepo := nodecontroller.NewRepository(pool.DB, pool.Dialect, cfg.CertificateBase).WithProxyPasswords(proxyPasswords)
	nodeMutationRepo := nodeapp.NewRepository(pool.DB, pool.Dialect).WithProxyPasswords(proxyPasswords)
	usageRepo := usage.NewRepository(pool.DB, pool.Dialect)
	userRepo := userapp.NewRepository(pool.DB, pool.Dialect)
	warpRepo := warpapp.NewRepository(pool.DB, pool.Dialect)
	nordRepo := nordvpnapp.NewRepository(pool.DB, pool.Dialect)
	settingsRepo := settingsapp.NewRepository(pool.DB, pool.Dialect)
	runtimeSettings, err := settingsRepo.RuntimeSettings(migrationCtx)
	if err != nil {
		return nil, fmt.Errorf("load runtime settings: %w", err)
	}
	applyRuntimeSettingsToConfig(&cfg, runtimeSettings)
	telegramRepo := telegramapp.NewRepository(pool.DB, pool.Dialect)
	telegramSender := telegramapp.NewSender(telegramRepo, cfg.TelegramAPIBase)
	webhookRepo := webhookapp.NewRepository(pool.DB, pool.Dialect)
	webhookDispatch := webhookapp.NewDispatcher(webhookRepo, webhookapp.Config{
		Addresses:     cfg.WebhookAddresses,
		Secret:        cfg.WebhookSecret,
		MaxRetries:    cfg.WebhookMaxRetries,
		RetryInterval: parseWorkerInterval(cfg.WebhookRetryInterval, 30*time.Second),
	})
	backupService := backupapp.NewService(pool.DB, pool.Dialect, cfg.Database)
	certificateManager := certificateapp.NewManager(pool.DB, certificateapp.Config{
		BaseDir:       cfg.CertificateBase,
		CertbotBinary: cfg.CertbotBinary,
	})
	if err := certificateManager.Prepare(migrationCtx); err != nil {
		return nil, fmt.Errorf("prepare managed certificates: %w", err)
	}
	outboundSubs := outboundsubapp.NewService(pool.DB, pool.Dialect)
	server := &Server{
		cfg:                cfg,
		nodeProxyPasswords: proxyPasswords,
		db:                 pool.DB,
		dialect:            pool.Dialect,
		adminRepo:          adminRepo,
		adminAuth:          adminapp.NewAuthenticator(adminRepo),
		nodeController:     nodecontroller.NewController(nodeRepo),
		nodeMutations:      nodeMutationRepo,
		systemService:      systemapp.NewService(pool.DB, pool.Dialect, systemapp.DefaultVersion),
		maintenance:        systemapp.NewMaintenanceService(),
		usageService:       usage.NewService(usageRepo),
		userService:        userapp.NewServiceWithTemplates(userRepo, settingsRepo),
		labels:             labels.NewStore(pool.DB, pool.Dialect),
		warpService:        warpapp.NewService(warpRepo, warpapp.NewClient("")),
		nordService:        nordvpnapp.NewService(nordRepo, nordvpnapp.NewClient("")),
		outboundSubs:       outboundSubs,
		operators:          newOperatorResolver(),
		settingsRepo:       settingsRepo,
		telegramRepo:       telegramRepo,
		telegramSender:     telegramSender,
		telegramReports: telegramapp.NewReporter(
			telegramRepo,
			telegramSender,
		),
		telegramBackup:     telegramapp.NewBackupDelivery(telegramRepo, telegramSender),
		webhookRepo:        webhookRepo,
		webhookDispatch:    webhookDispatch,
		backupService:      backupService,
		certificateManager: certificateManager,
		externalApps: externalapps.New(externalapps.Config{
			BaseDir:           cfg.ExternalAppsBase,
			DatabaseURL:       cfg.Database,
			DatabaseDialect:   pool.Dialect,
			MySQLRootPassword: cfg.MySQLRootPassword,
		}, certificateManager),
		sponsors:             newSponsorManager(cfg.SponsorManifestURL, cfg.SponsorCacheDir, nil),
		recentActionsEnabled: true,
	}
	server.nodeController, err = nodecontroller.ConfigureControlTransport(server.nodeController, cfg.ControlTransport)
	if err != nil {
		server.nodeControlProblem = controlProblem(err)
		logging.Warnf(logging.ComponentNode, "environment node-to-master configuration: %s", server.nodeControlProblem)
	}
	certificateManager.SetControlCertificateGuard(server.guardControlCertificate)
	server.startupNodeControl(migrationCtx)
	server.nodeCoordinator = nodecontroller.NewCoordinator(server.nodeController)
	validateCompositeHosts := func(ctx context.Context, tx *sql.Tx) error {
		return userapp.ValidateCompositeHostsTx(ctx, tx, nil)
	}
	server.configRepo = xrayconfig.NewRepository(pool.DB, pool.Dialect, xrayconfig.Options{
		MutationRecorder:       server.recordXrayMutationTx,
		RollbackMarker:         server.markRecentActionUndoneTx,
		ValidateCompositeHosts: validateCompositeHosts,
	})
	server.nodeMutations = nodeMutationRepo.WithRecentActionRecorder(server.recordRecentActionEventTx).
		WithCompositeHostValidator(validateCompositeHosts)
	certificateManager.SetNodeIssuer(server.issueNodeCertificate)
	if subSettings, err := settingsRepo.SubscriptionSettings(migrationCtx); err == nil {
		server.applySubscriptionSettings(subSettings)
	}
	return server, nil
}

func applyRuntimeSettingsToConfig(cfg *Config, settings settingsapp.RuntimeSettings) {
	cfg.RecordNodeUsage = settings.RecordNodeUsage
	cfg.RecordNodeUserUsages = settings.RecordNodeUserUsages
	cfg.SubscriptionReadOnly = settings.SubscriptionReadOnly
	cfg.APIDocsEnabled = settings.APIDocsEnabled
}

func (s *Server) applyRuntimeSettings(settings settingsapp.RuntimeSettings) {
	applyRuntimeSettingsToConfig(&s.cfg, settings)
}

func (s *Server) applySubscriptionSettings(settings settingsapp.SubscriptionSettings) {
	s.subPushEnabled.Store(settings.SubscriptionWebPushEnabled)
}

func (s *Server) RuntimeSettings(ctx context.Context) (settingsapp.RuntimeSettings, error) {
	return s.settingsRepo.RuntimeSettings(ctx)
}

func (s *Server) SubscriptionSettings(ctx context.Context) (settingsapp.SubscriptionSettings, error) {
	return s.settingsRepo.SubscriptionSettings(ctx)
}

func (s *Server) StartBackground(ctx context.Context) {
	s.backgroundOnce.Do(func() {
		cleared, err := s.nodeController.PrepareStartupFullSync(ctx)
		if err != nil {
			logging.Warnf(logging.ComponentNode, "failed to replace startup operation queue: %v", err)
		} else if cleared > 0 {
			logging.Infof(logging.ComponentNode, "startup operation queue replaced with full sync cleared=%d", cleared)
		}
		go s.nodeController.RunControlTransport(ctx)
		go s.runNodeControlRefresh(ctx)
		go s.runNodeCoordinator(ctx)
		go s.externalApps.RepairTelegramBots(ctx)
		go s.runNodeRecoveryWorker(ctx)
		go s.runNodeUsageCollector(ctx)
		go s.runNodeUsageFlushWorker(ctx)
		go s.runNodeUserUsageCompactionWorker(ctx)
		go s.runAdminLifecycleWorker(ctx)
		go s.runNotificationWorker(ctx)
		go s.runSubscriptionPushWorker(ctx)
		s.runUserLifecycleWorkers(ctx)
		go s.runTelegramBackupScheduler(ctx)
		go s.runCertificateRenewalWorker(ctx)
		go s.runWebhookWorker(ctx)
		go s.runTelegramBot(ctx)
		go s.runOutboundSubscriptionRefresher(ctx)
	})
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	if err := s.db.PingContext(r.Context()); err != nil {
		writeError(w, http.StatusServiceUnavailable, err.Error())
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok\n"))
}

func (s *Server) handleNodes(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/api/nodes" {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	result, err := s.nodeController.List(ctx, nodecontroller.Request{})
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	nodes := make([]map[string]any, 0, len(result.Nodes))
	for _, node := range result.Nodes {
		nodes = append(nodes, flattenNodeItem(node))
	}
	writeJSON(w, http.StatusOK, nodes)
}

type nodeServiceUpdateTarget struct {
	ID      int64  `json:"id"`
	Channel string `json:"channel"`
	Version string `json:"version"`
}

type nodesServiceUpdatePayload struct {
	Nodes []nodeServiceUpdateTarget `json:"nodes"`
}

func (s *Server) handleNodesServiceUpdate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var payload nodesServiceUpdatePayload
	if err := decodeOptionalJSON(r, &payload); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	targets := make([]nodeServiceUpdateTarget, 0, len(payload.Nodes))
	names := make([]string, 0, len(payload.Nodes))
	seen := make(map[int64]struct{}, len(payload.Nodes))
	for _, target := range payload.Nodes {
		if target.ID <= 0 {
			writeError(w, http.StatusUnprocessableEntity, "every node id must be positive")
			return
		}
		if _, exists := seen[target.ID]; exists {
			continue
		}
		seen[target.ID] = struct{}{}
		name, err := s.nodeName(r.Context(), target.ID)
		if err != nil {
			writeControllerError(w, err)
			return
		}
		version, err := s.resolveNodeUpdateVersion(r.Context(), target.ID, target.Channel, target.Version)
		if err != nil {
			writeMaintenanceError(w, err)
			return
		}
		target.Version = version
		targets = append(targets, target)
		names = append(names, name)
	}
	if len(targets) == 0 {
		writeError(w, http.StatusUnprocessableEntity, "at least one node is required")
		return
	}
	if err := s.withTx(r.Context(), func(tx *sql.Tx) error {
		return s.recordRecentActionEventDetailsTx(
			r.Context(), tx, "node.service_update", "node",
			fmt.Sprintf("%d nodes", len(names)),
			fmt.Sprintf("Updated %d nodes", len(names)),
			nil, names,
		)
	}); err != nil {
		logging.Warnf(logging.ComponentNode, "record bulk node service update: %v", err)
	}
	go s.updateNodeServices(targets)
	writeJSON(w, http.StatusAccepted, map[string]any{
		"status": "accepted",
		"count":  len(targets),
		"detail": "Node service update started.",
	})
}

func (s *Server) updateNodeServices(targets []nodeServiceUpdateTarget) {
	s.nodesBulkMu.Lock()
	defer s.nodesBulkMu.Unlock()
	for index, target := range targets {
		if index > 0 {
			time.Sleep(nodesBulkDefaultGap)
		}
		s.runNodeServiceUpdate(target)
	}
}

var (
	nodeUpdateAttempts     = 3
	nodeUpdateConfirmWait  = 4 * time.Minute
	nodeUpdatePollInterval = 10 * time.Second
	nodeUpdateRetryGap     = 20 * time.Second
)

func (s *Server) runNodeServiceUpdate(target nodeServiceUpdateTarget) {
	before := s.nodeServiceVersion(target.ID)
	err := s.sendNodeServiceUpdate(target)
	go s.confirmNodeServiceUpdate(target, before, err)
}

func (s *Server) sendNodeServiceUpdate(target nodeServiceUpdateTarget) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	_, err := s.nodeController.UpdateService(ctx, nodecontroller.Request{
		NodeID: target.ID, Channel: target.Channel, Version: target.Version,
	})
	return err
}

func (s *Server) confirmNodeServiceUpdate(target nodeServiceUpdateTarget, before string, firstErr error) {
	err := firstErr
	for attempt := 1; attempt <= nodeUpdateAttempts; attempt++ {
		if attempt > 1 {
			time.Sleep(nodeUpdateRetryGap)
			err = s.sendNodeServiceUpdate(target)
		}
		if err == nil {
			version, confirmed := s.waitForNodeServiceUpdate(target, before)
			if confirmed {
				logging.Infof(logging.ComponentNode, "node %d service updated to %s on attempt %d", target.ID, firstNonEmpty(version, "the requested build"), attempt)
				return
			}
			err = fmt.Errorf("node still reports version %q after the update", version)
		}
		logging.Warnf(logging.ComponentNode, "update service on node %d attempt %d/%d: %v", target.ID, attempt, nodeUpdateAttempts, err)
	}
	logging.Warnf(logging.ComponentNode, "update service on node %d gave up after %d attempts: %v", target.ID, nodeUpdateAttempts, err)
}

func (s *Server) nodeServiceVersion(nodeID int64) string {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	result, err := s.nodeController.Health(ctx, nodecontroller.Request{NodeID: nodeID})
	if err != nil {
		return ""
	}
	return strings.TrimSpace(result.NodeServiceVersion)
}

func normalizeNodeVersion(value string) string {
	return strings.TrimPrefix(strings.ToLower(strings.TrimSpace(value)), "v")
}

func concreteNodeVersion(version string) bool {
	switch normalizeNodeVersion(version) {
	case "", "latest", "dev", "current", "auto":
		return false
	}
	return true
}

func (s *Server) waitForNodeServiceUpdate(target nodeServiceUpdateTarget, before string) (string, bool) {
	deadline := time.Now().Add(nodeUpdateConfirmWait)
	wanted := normalizeNodeVersion(target.Version)
	last := ""
	reachedAfterUpdate := false
	for time.Now().Before(deadline) {
		time.Sleep(nodeUpdatePollInterval)
		current := s.nodeServiceVersion(target.ID)
		if current == "" {
			continue
		}
		last = current
		reachedAfterUpdate = true
		if concreteNodeVersion(target.Version) {
			if normalizeNodeVersion(current) == wanted {
				return current, true
			}
			continue
		}
		if normalizeNodeVersion(current) != normalizeNodeVersion(before) {
			return current, true
		}
	}
	if !concreteNodeVersion(target.Version) && reachedAfterUpdate {
		return last, true
	}
	return last, false
}

func (s *Server) handleNodesUsage(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/api/nodes/usage" {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	start, end, err := normalizeUsageRange(r.URL.Query().Get("start"), r.URL.Query().Get("end"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	rows, err := s.usageService.NodesUsage(r.Context(), usage.UsageRequest{Start: start, End: end})
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"usages": rows})
}

func (s *Server) handleNodePath(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/api/node/settings":
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		s.handleNodeSettings(w, r)
		return
	case "/api/node/certificate/new":
		if r.Method != http.MethodPost {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		s.handleNodeCertificateNew(w, r)
		return
	case "/api/node/master":
		if r.Method != http.MethodGet && r.Method != http.MethodPut {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		writeError(w, http.StatusGone, "master node usage/runtime routes have been removed")
		return
	case "/api/node/master/usage/reset":
		if r.Method != http.MethodPost {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		writeError(w, http.StatusGone, "master node usage/runtime routes have been removed")
		return
	}
	id, suffix, ok := parseNodePath(r.URL.Path)
	if !ok {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	switch suffix {
	case "":
		switch r.Method {
		case http.MethodGet:
			s.handleNode(w, r, id)
		case http.MethodPut:
			s.handleNodeUpdate(w, r, id)
		case http.MethodDelete:
			s.handleNodeDelete(w, r, id)
		default:
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
	case "transport":
		s.handleNodeTransport(w, r, id)
	case "transport/diagnostics":
		s.handleNodeConnectionDiagnostics(w, r, id)
	case "transport/install-token":
		s.handleInstallIssue(w, r, id)
	case "transport/bootstrap":
		s.handleNodeTransportBootstrap(w, r, id)
	case "transport/identity":
		s.handleRevokeNodeTransportIdentity(w, r, id)
	case "reconnect":
		if r.Method != http.MethodPost {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		s.handleNodeReconnect(w, r, id)
	case "restart":
		if r.Method != http.MethodPost {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		s.handleNodeRestart(w, r, id)
	case "sync":
		if r.Method != http.MethodPost {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		s.handleNodeSync(w, r, id)
	case "logs":
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		if strings.EqualFold(r.Header.Get("Upgrade"), "websocket") {
			s.handleNodeLogsWebSocket(w, r, id)
			return
		}
		s.handleNodeLogs(w, r, id)
	case "usage/daily":
		if r.Method != http.MethodGet {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		s.handleNodeUsageDaily(w, r, id)
	case "xray/update":
		if r.Method != http.MethodPost {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		s.handleNodeRuntimeUpdate(w, r, id)
	case "geo/update":
		if r.Method != http.MethodPost {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		s.handleNodeGeoUpdate(w, r, id)
	case "service/restart":
		if r.Method != http.MethodPost {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		s.handleNodeServiceRestart(w, r, id)
	case "service/update":
		if r.Method != http.MethodPost {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		s.handleNodeServiceUpdate(w, r, id)
	case "host/reboot":
		if r.Method != http.MethodPost {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		s.handleNodeHostReboot(w, r, id)
	case "certificate/regenerate":
		if r.Method != http.MethodPost {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		s.handleNodeCertificateRegenerate(w, r, id)
	case "usage/reset":
		if r.Method != http.MethodPost {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		s.handleNodeUsageReset(w, r, id)
	default:
		writeError(w, http.StatusNotFound, "not found")
	}
}

func (s *Server) handleNode(w http.ResponseWriter, r *http.Request, nodeID int64) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	node, err := s.nodeController.Get(ctx, nodecontroller.Request{NodeID: nodeID})
	if err != nil {
		writeControllerError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, flattenNodeItem(node))
}

func (s *Server) handleNodeReconnect(w http.ResponseWriter, r *http.Request, nodeID int64) {
	ctx, cancel := context.WithTimeout(r.Context(), 90*time.Second)
	defer cancel()
	result, err := s.nodeController.Reconnect(ctx, nodecontroller.Request{NodeID: nodeID})
	if err != nil {
		writeControllerError(w, err)
		return
	}
	s.recordNodeRuntimeAction(r.Context(), nodeID, "node.reconnect", "Reconnected node")
	writeJSON(w, http.StatusOK, flattenRuntimeResult(result))
}

func (s *Server) handleNodeRestart(w http.ResponseWriter, r *http.Request, nodeID int64) {
	ctx, cancel := context.WithTimeout(r.Context(), 90*time.Second)
	defer cancel()
	result, err := s.nodeController.Restart(ctx, nodecontroller.Request{NodeID: nodeID})
	if err != nil {
		writeControllerError(w, err)
		return
	}
	s.recordNodeRuntimeAction(r.Context(), nodeID, "node.restart", "Restarted node core")
	writeJSON(w, http.StatusOK, flattenRuntimeResult(result))
}

func (s *Server) handleNodeSync(w http.ResponseWriter, r *http.Request, nodeID int64) {
	ctx, cancel := context.WithTimeout(r.Context(), 90*time.Second)
	defer cancel()
	result, err := s.nodeController.Sync(ctx, nodecontroller.Request{NodeID: nodeID})
	if err != nil {
		writeControllerError(w, err)
		return
	}
	s.recordNodeRuntimeAction(r.Context(), nodeID, "node.sync", "Synced node configuration")
	writeJSON(w, http.StatusOK, flattenRuntimeResult(result))
}

func (s *Server) handleNodeLogs(w http.ResponseWriter, r *http.Request, nodeID int64) {
	maxLines := 200
	if value := strings.TrimSpace(r.URL.Query().Get("max_lines")); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil || parsed <= 0 {
			writeError(w, http.StatusBadRequest, "invalid max_lines")
			return
		}
		maxLines = parsed
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	result, err := s.nodeController.Logs(ctx, nodecontroller.Request{NodeID: nodeID, MaxLines: maxLines})
	if err != nil {
		writeControllerError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"node_id": nodeID,
		"logs":    result.Logs,
	})
}

func (s *Server) handleNodeUsageDaily(w http.ResponseWriter, r *http.Request, nodeID int64) {
	granularity := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("granularity")))
	if granularity == "" {
		granularity = "day"
	}
	if granularity != "day" && granularity != "hour" {
		writeError(w, http.StatusBadRequest, "Invalid granularity. Use 'day' or 'hour'.")
		return
	}
	nodeName, err := s.nodeName(r.Context(), nodeID)
	if err != nil {
		writeControllerError(w, err)
		return
	}
	start, end, err := normalizeUsageRange(r.URL.Query().Get("start"), r.URL.Query().Get("end"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	rows, err := s.usageService.NodeUsageByDay(r.Context(), usage.UsageRequest{
		NodeID:      &nodeID,
		Granularity: granularity,
		Start:       start,
		End:         end,
	})
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"node_id":   nodeID,
		"node_name": nodeName,
		"usages":    rows,
	})
}

func (s *Server) handleNodeRuntimeUpdate(w http.ResponseWriter, r *http.Request, nodeID int64) {
	var payload struct {
		Version string `json:"version"`
		Wait    bool   `json:"wait"`
	}
	if err := decodeOptionalJSON(r, &payload); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if strings.TrimSpace(payload.Version) == "" {
		writeError(w, http.StatusUnprocessableEntity, "version is required")
		return
	}
	version := strings.TrimSpace(payload.Version)
	if payload.Wait {
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Minute)
		defer cancel()
		result, err := s.nodeController.UpdateRuntime(ctx, nodecontroller.Request{
			NodeID:  nodeID,
			Version: version,
		})
		if err != nil {
			writeControllerError(w, err)
			return
		}
		s.recordNodeRuntimeAction(r.Context(), nodeID, "node.runtime_update", "Updated node core")
		writeJSON(w, http.StatusOK, flattenRuntimeResult(result))
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()
		_, _ = s.nodeController.UpdateRuntime(ctx, nodecontroller.Request{
			NodeID:  nodeID,
			Version: version,
		})
	}()
	s.recordNodeRuntimeAction(r.Context(), nodeID, "node.runtime_update", "Started node core update")
	writeJSON(w, http.StatusAccepted, map[string]any{
		"status":  "accepted",
		"node_id": nodeID,
		"detail":  "Node core update started. Refresh the node list to see the final status.",
	})
}

func (s *Server) handleNodeGeoUpdate(w http.ResponseWriter, r *http.Request, nodeID int64) {
	var payload geoUpdatePayload
	if err := decodeOptionalJSON(r, &payload); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	files, status, err := resolveGeoUpdateFiles(r.Context(), payload)
	if err != nil {
		writeError(w, status, err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Minute)
	defer cancel()
	result, err := s.nodeController.UpdateGeo(ctx, nodecontroller.Request{
		NodeID: nodeID,
		Files:  files,
	})
	if err != nil {
		writeControllerError(w, err)
		return
	}
	s.recordNodeRuntimeAction(r.Context(), nodeID, "node.geo_update", "Updated node geo files")
	writeJSON(w, http.StatusOK, flattenRuntimeResult(result))
}

func (s *Server) handleNodeServiceRestart(w http.ResponseWriter, r *http.Request, nodeID int64) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Minute)
	defer cancel()
	result, err := s.nodeController.RestartService(ctx, nodecontroller.Request{NodeID: nodeID})
	if err != nil {
		writeControllerError(w, err)
		return
	}
	s.recordNodeRuntimeAction(r.Context(), nodeID, "node.service_restart", "Restarted node service")
	writeJSON(w, http.StatusOK, flattenRuntimeResult(result))
}

func (s *Server) handleNodeServiceUpdate(w http.ResponseWriter, r *http.Request, nodeID int64) {
	var payload struct {
		Channel string `json:"channel"`
		Version string `json:"version"`
	}
	if err := decodeOptionalJSON(r, &payload); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	version, err := s.resolveNodeUpdateVersion(r.Context(), nodeID, payload.Channel, payload.Version)
	if err != nil {
		writeMaintenanceError(w, err)
		return
	}
	if _, err := s.nodeName(r.Context(), nodeID); err != nil {
		writeControllerError(w, err)
		return
	}
	s.recordNodeRuntimeAction(r.Context(), nodeID, "node.service_update", "Updated node service")
	go func() {
		s.nodesBulkMu.Lock()
		defer s.nodesBulkMu.Unlock()
		s.runNodeServiceUpdate(nodeServiceUpdateTarget{ID: nodeID, Channel: payload.Channel, Version: version})
	}()
	writeJSON(w, http.StatusAccepted, map[string]any{
		"status": "accepted",
		"detail": "Node service update started.",
	})
}

func (s *Server) handleNodeHostReboot(w http.ResponseWriter, r *http.Request, nodeID int64) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Minute)
	defer cancel()
	result, err := s.nodeController.RebootHost(ctx, nodecontroller.Request{NodeID: nodeID})
	if err != nil {
		writeControllerError(w, err)
		return
	}
	s.recordNodeRuntimeAction(r.Context(), nodeID, "node.host_reboot", "Rebooted node host")
	writeJSON(w, http.StatusAccepted, flattenRuntimeResult(result))
}

func (s *Server) recordNodeRuntimeAction(ctx context.Context, nodeID int64, actionType, summary string) {
	name, err := s.nodeName(ctx, nodeID)
	if err != nil {
		return
	}
	if err := s.withTx(ctx, func(tx *sql.Tx) error {
		return s.recordRecentActionEventTx(ctx, tx, actionType, "node", name, summary)
	}); err != nil {
		logging.Warnf(logging.ComponentNode, "record recent action for node %d: %v", nodeID, err)
	}
}

func parseNodePath(path string) (int64, string, bool) {
	rest := strings.TrimPrefix(path, "/api/node/")
	if rest == path || rest == "" {
		return 0, "", false
	}
	parts := strings.Split(rest, "/")
	id, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || id <= 0 {
		return 0, "", false
	}
	return id, strings.Join(parts[1:], "/"), true
}

func (s *Server) nodeName(ctx context.Context, nodeID int64) (string, error) {
	var name string
	err := s.db.QueryRowContext(ctx, `SELECT COALESCE(name, '') FROM nodes WHERE id = ? AND LOWER(COALESCE(status, '')) <> 'deleted' LIMIT 1`, nodeID).Scan(&name)
	if err == sql.ErrNoRows {
		return "", fmt.Errorf("node not found")
	}
	return name, err
}

func normalizeUsageRange(start string, end string) (string, string, error) {
	start = strings.TrimSpace(start)
	end = strings.TrimSpace(end)
	endTime := time.Now().UTC()
	startTime := endTime.Add(-30 * 24 * time.Hour)
	if start != "" {
		parsed, err := parseFlexibleTime(start)
		if err != nil {
			return "", "", fmt.Errorf("invalid date range or format")
		}
		startTime = parsed
	}
	if end != "" {
		parsed, err := parseFlexibleTime(end)
		if err != nil {
			return "", "", fmt.Errorf("invalid date range or format")
		}
		endTime = parsed
	}
	if endTime.Before(startTime) {
		return "", "", fmt.Errorf("start date must be before end date")
	}
	return startTime.Format(time.RFC3339Nano), endTime.Format(time.RFC3339Nano), nil
}

func parseFlexibleTime(value string) (time.Time, error) {
	for _, layout := range []string{
		time.RFC3339Nano,
		time.RFC3339,
		"2006-01-02T15:04:05.999999",
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05.999999",
		"2006-01-02 15:04:05",
	} {
		if parsed, err := time.Parse(layout, value); err == nil {
			return parsed.UTC(), nil
		}
	}
	return time.Time{}, fmt.Errorf("unsupported timestamp")
}

func decodeOptionalJSON(r *http.Request, target any) error {
	if r.Body == nil {
		return nil
	}
	defer r.Body.Close()
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(target); err != nil {
		if errors.Is(err, io.EOF) {
			return nil
		}
		return err
	}
	return nil
}

func writeControllerError(w http.ResponseWriter, err error) {
	status := http.StatusBadGateway
	if errors.Is(err, sql.ErrNoRows) || strings.Contains(strings.ToLower(err.Error()), "not found") {
		status = http.StatusNotFound
	}
	writeError(w, status, err.Error())
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, detail string) {
	writeJSON(w, status, map[string]any{"detail": detail})
}
