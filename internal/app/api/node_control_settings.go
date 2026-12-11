package api

import (
	"context"
	"crypto/tls"
	"errors"
	"net"
	"net/http"
	"strings"
	"syscall"
	"time"

	adminapp "github.com/rebeccapanel/rebecca/internal/app/admin"
	"github.com/rebeccapanel/rebecca/internal/app/logging"
	"github.com/rebeccapanel/rebecca/internal/app/nodecontroller"
	settingsapp "github.com/rebeccapanel/rebecca/internal/app/settings"
	"github.com/rebeccapanel/rebecca/internal/controltransport"
)

const defaultControlPort = 62443
const gatewayControlCertificate = "@gateway"

type nodeControlProblem string

func (p nodeControlProblem) Error() string { return string(p) }

const (
	controlDisabled        nodeControlProblem = "disabled"
	controlConfigError     nodeControlProblem = "configuration_error"
	controlPrimaryRequired nodeControlProblem = "primary_host_required"
	controlBadEndpoint     nodeControlProblem = "invalid_endpoint"
	controlNoCertificate   nodeControlProblem = "certificate_unavailable"
	controlCertExpired     nodeControlProblem = "certificate_expired"
	controlCertName        nodeControlProblem = "certificate_hostname_mismatch"
	controlCertTrust       nodeControlProblem = "certificate_trust_error"
	controlPortUnavailable nodeControlProblem = "port_unavailable"
	controlDependencies    nodeControlProblem = "dependent_nodes"
	controlKeyError        nodeControlProblem = "state_key_error"
	controlEnvManaged      nodeControlProblem = "environment_managed"
	controlStale           nodeControlProblem = "settings_changed"
	controlCertBusy        nodeControlProblem = "certificate_busy"
	controlRestartRequired nodeControlProblem = "restart_required"
)

type nodeControlCertificateInfo struct {
	Name      string    `json:"name"`
	Expires   time.Time `json:"expires"`
	AutoRenew bool      `json:"auto_renew"`
}

type nodeControlStatus struct {
	settingsapp.NodeControlInput
	Source              string                      `json:"source"`
	Status              string                      `json:"status"`
	Problem             nodeControlProblem          `json:"problem,omitempty"`
	Endpoint            string                      `json:"endpoint"`
	Bind                string                      `json:"bind"`
	DetectedPrimaryHost string                      `json:"detected_primary_host"`
	ListenerBound       bool                        `json:"listener_bound"`
	ReverseAvailable    bool                        `json:"reverse_available"`
	DependentNodes      int                         `json:"dependent_nodes"`
	CertificateInfo     *nodeControlCertificateInfo `json:"certificate_info,omitempty"`
	Certificates        []string                    `json:"certificates"`
	GatewayCertificate  bool                        `json:"gateway_certificate"`
}

func (s *Server) handleNodeControlSettings(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	principal, _ := r.Context().Value(adminContextKey).(adminPrincipal)
	if principal.Role != string(adminapp.RoleFullAccess) {
		writeError(w, http.StatusForbidden, "Full access is required to manage the node listener")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	switch r.Method {
	case http.MethodGet:
		s.nodeControlMu.RLock()
		view, err := s.nodeControlView(ctx)
		s.nodeControlMu.RUnlock()
		if err != nil {
			writeError(w, http.StatusInternalServerError, string(controlConfigError))
			return
		}
		writeJSON(w, http.StatusOK, view)
	case http.MethodPut:
		if !strings.HasPrefix(strings.ToLower(r.Header.Get("Authorization")), "bearer ") && !requestOriginAllowed(r) {
			writeError(w, http.StatusForbidden, "Invalid request origin")
			return
		}
		var payload struct {
			settingsapp.NodeControlInput
			Enabled *bool `json:"enabled"`
		}
		r.Body = http.MaxBytesReader(w, r.Body, 8<<10)
		if err := decodeOptionalJSON(r, &payload); err != nil || payload.Mode == "" || payload.Enabled == nil {
			writeError(w, http.StatusBadRequest, string(controlConfigError))
			return
		}
		payload.NodeControlInput.Enabled = *payload.Enabled
		s.nodeControlMu.Lock()
		defer s.nodeControlMu.Unlock()
		if err := s.applyNodeControl(ctx, payload.NodeControlInput); err != nil {
			code := controlProblem(err)
			httpStatus := http.StatusBadRequest
			switch code {
			case controlStale, controlDependencies, controlPortUnavailable, controlEnvManaged, controlCertBusy:
				httpStatus = http.StatusConflict
			case controlConfigError, controlKeyError:
				httpStatus = http.StatusInternalServerError
			}
			writeError(w, httpStatus, string(code))
			return
		}
		view, err := s.nodeControlView(ctx)
		if err != nil {
			writeError(w, http.StatusInternalServerError, string(controlConfigError))
			return
		}
		writeJSON(w, http.StatusOK, view)
	default:
		w.Header().Set("Allow", "GET, PUT")
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (s *Server) legacyNodeControl() bool {
	cfg := s.cfg.ControlTransport
	return cfg.Listen != "" || cfg.Endpoint != "" || cfg.CertificateFile != "" || cfg.KeyFile != "" || cfg.TrustFile != ""
}

func (s *Server) startupNodeControl(ctx context.Context) {
	if s.legacyNodeControl() {
		if !s.nodeController.ControlListenerBound() && s.nodeControlProblem == "" {
			s.nodeControlProblem = controlConfigError
		}
		return
	}
	s.reconcileNodeControl(ctx)
}

func nodeControlEnabled(cfg settingsapp.NodeControlSettings) bool {
	return cfg.Revision == 0 || cfg.Enabled
}

func (s *Server) reconcileNodeControl(ctx context.Context) {
	if s.nodeControlRestorePending {
		return
	}
	cfg, err := s.settingsRepo.NodeControlSettings(ctx)
	if err != nil {
		s.setNodeControlProblem(err)
		return
	}
	if !nodeControlEnabled(cfg) {
		return
	}
	if cfg.Revision == 0 {
		// Commit the resolved endpoint, trust and state key only after binding.
		// An unresolved default remains eligible for retry after a repair.
		input := settingsapp.NodeControlInput{Enabled: true, Mode: "automatic"}
		if err := s.applyNodeControl(ctx, input); err != nil {
			s.setNodeControlProblem(err)
		}
		return
	}
	s.refreshNodeControl(ctx, cfg, !s.nodeController.ControlListenerBound())
}

func (s *Server) nodeControlView(ctx context.Context) (nodeControlStatus, error) {
	cfg, err := s.settingsRepo.NodeControlSettings(ctx)
	if err != nil {
		return nodeControlStatus{}, err
	}
	impact, err := s.nodeControlDependencies(ctx)
	if err != nil {
		return nodeControlStatus{}, err
	}
	view := nodeControlStatus{
		NodeControlInput: cfg.NodeControlInput, Endpoint: cfg.Endpoint,
		Source: "dashboard", Status: "disabled", Problem: s.nodeControlProblem,
		ListenerBound: s.nodeController.ControlListenerBound(), ReverseAvailable: s.nodeController.ReverseControlAvailable(),
		DependentNodes: impact, Certificates: []string{},
		CertificateInfo: s.nodeControlCertificate,
	}
	view.NodeControlInput = controlDefaults(view.NodeControlInput)
	view.Enabled = nodeControlEnabled(cfg)
	if s.legacyNodeControl() {
		legacy := s.cfg.ControlTransport
		view.Source, view.Enabled, view.Endpoint, view.Bind = "environment", legacy.Listen != "", legacy.Endpoint, legacy.Listen
		if port := controlEndpointPort(legacy.Listen); port != 0 {
			view.ListenPort = port
		}
	} else {
		view.DetectedPrimaryHost = cfg.PrimaryHost
		view.Bind, _ = controlBind(view.NodeControlInput)
		view.GatewayCertificate = s.cfg.PanelTLSCert != "" && s.cfg.PanelTLSKey != ""
		records, err := s.certificateManager.List(ctx)
		if err != nil {
			return nodeControlStatus{}, err
		}
		if view.DetectedPrimaryHost == "" {
			view.DetectedPrimaryHost, _ = s.detectPanelHost(ctx, records)
		}
		for _, record := range records {
			if record.NodeID == nil && record.Status != "revoked" && record.Status != "revoking" {
				view.Certificates = append(view.Certificates, record.Domain)
			}
		}
	}
	switch {
	case view.ListenerBound:
		view.Status = "listening"
		if !view.ReverseAvailable && view.Problem == "" {
			view.Problem = controlCertExpired
		}
	case view.Problem == controlPrimaryRequired || view.Problem == controlNoCertificate:
		view.Status = "not_configured"
	case view.Enabled || view.Source == "environment":
		view.Status = "configuration_error"
		if view.Problem == "" {
			view.Problem = controlConfigError
		}
	case view.Problem != "":
		view.Status = "configuration_error"
	case view.PrimaryHost == "" && view.DetectedPrimaryHost == "":
		view.Status = "not_configured"
	}
	return view, nil
}

func (s *Server) applyNodeControl(ctx context.Context, input settingsapp.NodeControlInput) error {
	if s.legacyNodeControl() {
		return controlEnvManaged
	}
	current, err := s.settingsRepo.NodeControlSettings(ctx)
	if err != nil {
		return err
	}
	if input.Revision != current.Revision {
		return controlStale
	}
	input = controlDefaults(input)
	if input.Mode != "automatic" && input.Mode != "custom" {
		return controlBadEndpoint
	}
	input.Revision++
	next := current
	next.NodeControlInput = input
	save := func() error { return s.settingsRepo.SaveNodeControlSettings(ctx, next) }
	impact, err := s.nodeControlDependencies(ctx)
	if err != nil {
		return err
	}
	unlock, err := s.certificateManager.LockControlSelection()
	if err != nil {
		return controlCertBusy
	}
	defer unlock()
	if !input.Enabled {
		if impact != 0 {
			return controlDependencies
		}
		next.Endpoint, next.CertificateID, next.TrustPEM = "", "", ""
		if err := s.nodeController.ApplyControlListener(ctx, nil, save); err != nil {
			return err
		}
		s.nodeControlProblem, s.nodeControlCertificate, s.nodeControlRestorePending = "", nil, false
		return nil
	}

	host, err := s.nodeControlHost(ctx, &next, current)
	if err != nil {
		return err
	}
	next.Endpoint = controltransport.JoinEndpoint(host, next.PublicPort)
	bind, err := controlBind(next.NodeControlInput)
	if err != nil {
		return err
	}
	oldBind, _ := controlBind(controlDefaults(current.NodeControlInput))
	if impact != 0 && (!current.Enabled || next.Endpoint != current.Endpoint || bind != oldBind || current.TrustPEM == "") {
		return controlDependencies
	}
	next.CertificateID, err = s.selectControlCertificate(ctx, next, current, host)
	if err != nil {
		return err
	}
	pair, info, err := s.loadControlCertificate(ctx, next.CertificateID, host)
	if err != nil {
		return err
	}
	if impact == 0 {
		next.TrustPEM, err = controltransport.ServerTrust(pair, host)
		if err != nil {
			return controlCertTrust
		}
	} else if err := controltransport.VerifyServerCertificate(pair, host, current.TrustPEM); err != nil {
		return controlDependencies
	}
	key, digest, err := s.nodeControlKey(ctx, current.StateKeyDigest, current.Enabled)
	if err != nil {
		return err
	}
	next.StateKeyDigest = digest
	if err := s.nodeController.ApplyControlListener(ctx, &nodecontroller.ControlListenerConfig{
		Bind: bind, Endpoint: next.Endpoint, TrustPEM: next.TrustPEM, Certificate: pair, StateKey: key,
	}, save); err != nil {
		return err
	}
	s.nodeControlProblem, s.nodeControlCertificate, s.nodeControlRestorePending = "", info, false
	return nil
}

func (s *Server) nodeControlDependencies(ctx context.Context) (int, error) {
	var count int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM node_control_transports t
		JOIN nodes n ON n.id=t.node_id WHERE t.active_direction=? OR t.desired_direction=?`,
		controltransport.Reverse, controltransport.Reverse).Scan(&count)
	return count, err
}

func (s *Server) guardControlCertificate(ctx context.Context, domain string, replacement *tls.Certificate) error {
	if s.legacyNodeControl() {
		return nil
	}
	cfg, err := s.settingsRepo.NodeControlSettings(ctx)
	if err != nil || !cfg.Enabled {
		return err
	}
	if cfg.CertificateID != domain && (cfg.CertificateID != gatewayControlCertificate ||
		s.certificateManager.ControlCertificateName(s.cfg.PanelTLSCert) != domain) {
		return nil
	}
	host, _, err := net.SplitHostPort(cfg.Endpoint)
	if err != nil || replacement == nil || controltransport.VerifyServerCertificate(replacement, host, cfg.TrustPEM) != nil {
		return errors.New("certificate is in use by Node-to-Master; preserve the endpoint and its trust or migrate the nodes first")
	}
	return nil
}

func (s *Server) refreshNodeControl(ctx context.Context, cfg settingsapp.NodeControlSettings, start bool) {
	unlock, err := s.certificateManager.LockControlSelection()
	if err != nil {
		return
	}
	defer unlock()
	if err := s.refreshNodeControlListener(ctx, cfg, start); err != nil {
		s.setNodeControlProblem(err)
		return
	}
	s.nodeControlProblem = ""
}

func (s *Server) setNodeControlProblem(err error) {
	problem := controlProblem(err)
	if problem != s.nodeControlProblem {
		logging.Warnf(logging.ComponentNode, "node-to-master configuration: %s", problem)
	}
	s.nodeControlProblem = problem
}

func (s *Server) refreshNodeControlListener(ctx context.Context, cfg settingsapp.NodeControlSettings, start bool) error {
	host, _, err := net.SplitHostPort(cfg.Endpoint)
	if err != nil {
		return controlBadEndpoint
	}
	pair, info, err := s.loadControlCertificate(ctx, cfg.CertificateID, host)
	if err != nil {
		return err
	}
	if err := controltransport.VerifyServerCertificate(pair, host, cfg.TrustPEM); err != nil {
		return controlCertTrust
	}
	if start {
		bind, err := controlBind(cfg.NodeControlInput)
		if err != nil {
			return err
		}
		key, _, err := s.nodeControlKey(ctx, cfg.StateKeyDigest, true)
		if err != nil {
			return err
		}
		if err := s.nodeController.ApplyControlListener(ctx, &nodecontroller.ControlListenerConfig{
			Bind: bind, Endpoint: cfg.Endpoint, TrustPEM: cfg.TrustPEM, Certificate: pair, StateKey: key,
		}, nil); err != nil {
			return err
		}
	} else {
		s.nodeController.RefreshControlCertificate(pair)
	}
	s.nodeControlCertificate = info
	return nil
}

func (s *Server) runNodeControlRefresh(ctx context.Context) {
	if s.legacyNodeControl() {
		return
	}
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
		s.nodeControlMu.Lock()
		s.reconcileNodeControl(ctx)
		s.nodeControlMu.Unlock()
	}
}

// A live database import does not automatically change or expose a listener.
func (s *Server) restoreNodeControl(ctx context.Context, before settingsapp.NodeControlSettings, beforeErr error) string {
	if s.legacyNodeControl() {
		if !s.nodeController.ControlListenerBound() {
			return ""
		}
		key, err := nodecontroller.DecodeControlStateKey(s.cfg.ControlTransport.StateKey)
		if err == nil {
			_, err = s.nodeController.VerifyControlStateKey(ctx, key)
		}
		if err == nil {
			return ""
		}
		s.nodeControlProblem = controlKeyError
	} else {
		after, err := s.settingsRepo.NodeControlSettings(ctx)
		if err == nil && beforeErr == nil && !nodeControlEnabled(before) && !nodeControlEnabled(after) {
			return ""
		}
		if err == nil && beforeErr == nil && before == after {
			if before.Revision == 0 {
				return ""
			}
			if _, _, err := s.nodeControlKey(ctx, after.StateKeyDigest, true); err == nil {
				return ""
			}
			s.nodeControlProblem = controlKeyError
		} else {
			s.nodeControlProblem = controlRestartRequired
		}
	}
	_ = s.nodeController.ApplyControlListener(ctx, nil, nil)
	s.nodeControlCertificate, s.nodeControlRestorePending = nil, true
	return "Node-to-Master settings or credentials changed during restore. Restore the matching state key and certificate files, then reapply the settings or restart Rebecca."
}

func controlProblem(err error) nodeControlProblem {
	var problem nodeControlProblem
	switch {
	case errors.As(err, &problem):
		return problem
	case errors.Is(err, syscall.EADDRINUSE), errors.Is(err, syscall.EADDRNOTAVAIL), errors.Is(err, syscall.EACCES):
		return controlPortUnavailable
	default:
		return controlConfigError
	}
}
