//go:build cgo

package api

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"math/big"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	adminapp "github.com/rebeccapanel/rebecca/internal/app/admin"
	certificateapp "github.com/rebeccapanel/rebecca/internal/app/certificates"
	"github.com/rebeccapanel/rebecca/internal/app/nodecontroller"
	settingsapp "github.com/rebeccapanel/rebecca/internal/app/settings"
	"github.com/rebeccapanel/rebecca/internal/controltransport"
)

const nodeControlSettingsPath = "/api/settings/node-connectivity"

func TestManagedNodeControlSettings(t *testing.T) {
	dir := t.TempDir()
	cert, key := controlTestCertificate(t, dir, "panel.example")
	cfg := Config{Database: "sqlite:///" + filepath.Join(dir, "master.db"), CertificateBase: dir,
		ExternalAppsBase: dir, PanelDomain: "panel.example"}
	s := newNodeControlTestServer(t, cfg)
	insertMasterAPIAdmin(t, s.db, 1, "control-admin", "fixture", adminapp.RoleFullAccess, adminapp.StatusActive)
	insertMasterAPIAdmin(t, s.db, 2, "control-standard", "fixture", adminapp.RoleStandard, adminapp.StatusActive)
	admin := adminBearerToken(t, s, "control-admin", "fixture")
	standard := adminBearerToken(t, s, "control-standard", "fixture")
	for _, method := range []string{http.MethodGet, http.MethodPut} {
		if rec := adminJSONRequest(t, s, method, nodeControlSettingsPath, standard, ""); rec.Code != http.StatusForbidden {
			t.Fatalf("restricted admin %s: %d", method, rec.Code)
		}
	}
	rec := adminJSONRequest(t, s, http.MethodGet, nodeControlSettingsPath, admin, "")
	var view nodeControlStatus
	if err := json.Unmarshal(rec.Body.Bytes(), &view); err != nil || rec.Code != http.StatusOK ||
		view.Status != "not_configured" || view.Problem != controlNoCertificate || !view.Enabled ||
		view.DetectedPrimaryHost != "panel.example" || view.ReverseAvailable {
		t.Fatalf("unconfigured view: %+v, %v", view, err)
	}
	if _, err := os.Stat(s.cfg.NodeControlKeyFile); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("GET created a key: %v", err)
	}
	cfg.PanelTLSCert, cfg.PanelTLSKey = cert, key
	s.cfg.PanelTLSCert, s.cfg.PanelTLSKey = cert, key
	occupied, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer occupied.Close()
	endpoint := unusedControlEndpoint(t)
	input := settingsapp.NodeControlInput{
		Mode: "automatic", Enabled: true, BindHost: "127.0.0.1",
		ListenPort: controlTestPort(t, endpoint), PublicPort: 62501,
	}
	save := func(input settingsapp.NodeControlInput, want int, problem nodeControlProblem) []byte {
		t.Helper()
		rec := adminJSONRequest(t, s, http.MethodPut, nodeControlSettingsPath, admin, jsonBody(t, input))
		if rec.Code != want || (problem != "" && !strings.Contains(rec.Body.String(), string(problem))) {
			t.Fatalf("PUT: %d, want %d %q: %s", rec.Code, want, problem, rec.Body)
		}
		return rec.Body.Bytes()
	}
	busy := input
	busy.ListenPort = controlTestPort(t, occupied.Addr().String())
	save(busy, http.StatusConflict, controlPortUnavailable)
	body := save(input, http.StatusOK, "")
	if err := json.Unmarshal(body, &view); err != nil || !view.ListenerBound || !view.ReverseAvailable ||
		view.Endpoint != "panel.example:62501" || view.Bind != endpoint || view.Revision != 1 {
		t.Fatalf("activated: %+v, %v", view, err)
	}
	for _, field := range []string{"trust_pem", "state_key_digest", "BEGIN ", "fixture", key} {
		if bytes.Contains(body, []byte(field)) {
			t.Fatalf("settings exposed %q", field)
		}
	}
	save(input, http.StatusConflict, controlStale)
	input.Revision = 1
	busy.Revision = 1
	save(busy, http.StatusConflict, controlPortUnavailable)
	if !s.nodeController.ReverseControlAvailable() {
		t.Fatal("failed bind replaced the working listener")
	}
	if _, err := s.db.Exec(`CREATE TRIGGER fail_control_settings BEFORE UPDATE OF node_control_settings ON settings
		BEGIN SELECT RAISE(ABORT, 'fixture save failure'); END`); err != nil {
		t.Fatal(err)
	}
	stagedEndpoint := unusedControlEndpoint(t)
	staged := input
	staged.ListenPort = controlTestPort(t, stagedEndpoint)
	save(staged, http.StatusInternalServerError, controlConfigError)
	if _, err := s.db.Exec(`DROP TRIGGER fail_control_settings`); err != nil {
		t.Fatal(err)
	}
	if conn, err := net.DialTimeout("tcp", stagedEndpoint, time.Second); err == nil {
		conn.Close()
		t.Fatal("rolled-back settings left a staged port open")
	}
	if !s.nodeController.ReverseControlAvailable() {
		t.Fatal("failed save closed the previous listener")
	}
	stateKey, err := os.ReadFile(s.cfg.NodeControlKeyFile)
	if err != nil || len(stateKey) != 32 {
		t.Fatalf("state key: %v", err)
	}
	info, err := os.Stat(s.cfg.NodeControlKeyFile)
	if err != nil || info.Mode().Perm() != 0600 {
		t.Fatalf("state key permissions: %v %v", info, err)
	}
	rec = adminJSONRequest(t, s, http.MethodPost, "/api/node", admin,
		`{"name":"dependent","transport":{"direction":"node_to_master","generation":0,
			"reverse_proxy":{"type":"http","host":"proxy.example","port":3128,"username":"agent"},
			"reverse_proxy_password":"fixture"}}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("save reverse transport: %d %s", rec.Code, rec.Body)
	}
	candidate := input
	candidate.Enabled = false
	save(candidate, http.StatusConflict, controlDependencies)
	candidate.Enabled, candidate.PublicPort = true, 62442
	save(candidate, http.StatusConflict, controlDependencies)
	s.nodeController.CloseControlTransport()
	s2 := newNodeControlTestServer(t, cfg)
	found, err := s2.nodeController.VerifyControlStateKey(t.Context(), stateKey)
	if !s2.nodeController.ReverseControlAvailable() || !found || err != nil {
		t.Fatalf("restored credentials or listener unavailable: %t, %v", found, err)
	}
	s2.nodeController.CloseControlTransport()
	if err := os.Remove(s.cfg.NodeControlKeyFile); err != nil {
		t.Fatal(err)
	}
	s3 := newNodeControlTestServer(t, cfg)
	if s3.nodeController.ControlListenerBound() || s3.nodeControlProblem != controlKeyError {
		t.Fatal("missing key did not stop the optional listener")
	}
	if _, err := os.Stat(s.cfg.NodeControlKeyFile); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("lost key was replaced: %v", err)
	}
	if err := os.WriteFile(s.cfg.NodeControlKeyFile, stateKey, 0600); err != nil {
		t.Fatal(err)
	}
	s3.startupNodeControl(t.Context())
	if !s3.nodeController.ReverseControlAvailable() {
		t.Fatal("restoring the matching file did not recover the listener")
	}
	before, err := s3.settingsRepo.NodeControlSettings(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	restored := before
	restored.Revision++
	if err := s3.settingsRepo.SaveNodeControlSettings(t.Context(), restored); err != nil {
		t.Fatal(err)
	}
	if warning := s3.restoreNodeControl(t.Context(), before, nil); warning == "" ||
		s3.nodeController.ControlListenerBound() || !s3.nodeControlRestorePending {
		t.Fatal("live restore did not suspend the changed listener until review")
	}
	input.Revision = restored.Revision
	if err := s3.applyNodeControl(t.Context(), input); err != nil {
		t.Fatal(err)
	}
	if !s3.nodeController.ReverseControlAvailable() || s3.nodeControlRestorePending {
		t.Fatal("administrator could not reapply the restored route")
	}

}

func TestManagedNodeControlAutomaticStartupAndOptOut(t *testing.T) {
	dir := t.TempDir()
	cert, key := controlTestCertificate(t, dir, "automatic.example")
	cfg := Config{Database: "sqlite:///" + filepath.Join(dir, "master.db"), CertificateBase: dir,
		ExternalAppsBase: dir, PanelTLSCert: cert, PanelTLSKey: key}
	occupied, err := net.Listen("tcp", ":62443")
	if err != nil {
		t.Fatal(err)
	}
	defer occupied.Close()

	s := newNodeControlTestServer(t, cfg)
	view, err := s.nodeControlView(t.Context())
	if err != nil || !view.Enabled || view.ReverseAvailable || view.Problem != controlPortUnavailable {
		t.Fatalf("blocked automatic listener: %+v, %v", view, err)
	}
	if err := occupied.Close(); err != nil {
		t.Fatal(err)
	}
	s.startupNodeControl(t.Context())
	view, err = s.nodeControlView(t.Context())
	if err != nil || !view.ReverseAvailable || view.Status != "listening" ||
		view.Endpoint != "automatic.example:62443" || view.CertificateInfo == nil ||
		view.CertificateInfo.Name != gatewayControlCertificate {
		t.Fatalf("recovered automatic listener: %+v, %v", view, err)
	}
	input := view.NodeControlInput
	input.Enabled = false
	if err := s.applyNodeControl(t.Context(), input); err != nil {
		t.Fatal(err)
	}
	s2 := newNodeControlTestServer(t, cfg)
	view, err = s2.nodeControlView(t.Context())
	if err != nil || view.Enabled || view.ReverseAvailable || view.Status != "disabled" {
		t.Fatalf("explicit opt-out was lost: %+v, %v", view, err)
	}
}

func TestManagedNodeControlOptOutBeforeHostnameIsKnown(t *testing.T) {
	dir := t.TempDir()
	cfg := Config{Database: "sqlite:///" + filepath.Join(dir, "master.db"), CertificateBase: dir,
		ExternalAppsBase: dir}
	s := newNodeControlTestServer(t, cfg)
	view, err := s.nodeControlView(t.Context())
	if err != nil || !view.Enabled || view.Problem != controlPrimaryRequired {
		t.Fatalf("unresolved automatic listener: %+v, %v", view, err)
	}

	input := view.NodeControlInput
	input.Enabled = false
	if err := s.applyNodeControl(t.Context(), input); err != nil {
		t.Fatal(err)
	}
	s = newNodeControlTestServer(t, cfg)
	view, err = s.nodeControlView(t.Context())
	if err != nil || view.Status != "disabled" || view.Problem != "" || view.Enabled || view.ListenerBound {
		t.Fatalf("explicit opt-out without a hostname: %+v, %v", view, err)
	}
}

func TestManagedNodeControlDetectsUnambiguousManagedTLS(t *testing.T) {
	dir := t.TempDir()
	s := newNodeControlTestServer(t, Config{Database: "sqlite:///" + filepath.Join(dir, "master.db"),
		CertificateBase: dir, ExternalAppsBase: dir})
	ctx := t.Context()

	add := func(domain string) {
		t.Helper()
		certFile, keyFile := controlTestCertificate(t, dir, domain)
		cert, err := os.ReadFile(certFile)
		if err != nil {
			t.Fatal(err)
		}
		key, err := os.ReadFile(keyFile)
		if err != nil {
			t.Fatal(err)
		}
		_, err = s.certificateManager.Import(ctx, certificateapp.ImportRequest{
			Domain: domain, Fullchain: string(cert), PrivateKey: string(key),
		})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := s.certificateManager.SetServeTLS(ctx, domain, true); err != nil {
			t.Fatal(err)
		}
	}
	add("panel.example")
	host, err := s.detectPanelHost(ctx, nil)
	if err != nil || host != "panel.example" {
		t.Fatalf("managed panel hostname: %q, %v", host, err)
	}
	add("other.example")
	if host, err := s.detectPanelHost(ctx, nil); host != "" || !errors.Is(err, controlPrimaryRequired) {
		t.Fatalf("ambiguous managed panel hostname: %q, %v", host, err)
	}
}

func TestManagedNodeControlCertificateRenewal(t *testing.T) {
	dir := t.TempDir()
	s := newNodeControlTestServer(t, Config{Database: "sqlite:///" + filepath.Join(dir, "master.db"), CertificateBase: dir, ExternalAppsBase: dir})
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() { defer close(done); s.nodeController.RunControlTransport(ctx) }()
	defer func() { cancel(); <-done }()
	issuer := newControlTestIssuer(t, "private CA")
	otherIssuer := newControlTestIssuer(t, "other CA")
	now := time.Now()
	cert, key := issueControlTestServer(t, issuer, []string{"panel.example", "*.panel.example"}, nil, now.Add(-time.Hour), now.Add(time.Hour), true)
	importCert := func(cert, key string) error {
		_, err := s.certificateManager.Import(ctx, certificateapp.ImportRequest{Domain: "panel.example", Fullchain: cert, PrivateKey: key})
		return err
	}
	if err := importCert(cert, key); err != nil {
		t.Fatal(err)
	}
	input := settingsapp.NodeControlInput{
		Enabled: true, Mode: "custom", CustomHost: "node.panel.example", Certificate: "panel.example",
		BindHost: "127.0.0.1", ListenPort: controlTestPort(t, unusedControlEndpoint(t)),
	}
	if err := s.applyNodeControl(ctx, input); err != nil {
		t.Fatal(err)
	}
	saved, err := s.settingsRepo.NodeControlSettings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(saved.TrustPEM) != strings.TrimSpace(issuer.pem) {
		t.Fatal("installed trust did not contain exactly the private root")
	}
	roots := x509.NewCertPool()
	roots.AppendCertsFromPEM([]byte(saved.TrustPEM))
	nodeCert, nodeKey := controlTestCertificate(t, dir, "enrolled-node")
	pair, err := tls.LoadX509KeyPair(nodeCert, nodeKey)
	if err != nil {
		t.Fatal(err)
	}
	dial := func() []byte {
		t.Helper()
		dialer := &net.Dialer{Timeout: time.Second}
		conn, err := tls.DialWithDialer(dialer, "tcp", controltransport.JoinEndpoint(input.BindHost, input.ListenPort), &tls.Config{
			MinVersion: tls.VersionTLS13, RootCAs: roots, ServerName: input.CustomHost,
			Certificates: []tls.Certificate{pair}, NextProtos: []string{controltransport.ALPN},
		})
		if err != nil {
			t.Fatal(err)
		}
		defer conn.Close()
		return conn.ConnectionState().PeerCertificates[0].Raw
	}
	original := dial()
	cert, key = issueControlTestServer(t, issuer, []string{"panel.example", "*.panel.example"}, nil, now.Add(-time.Hour), now.Add(2*time.Hour), true)
	if err := importCert(cert, key); err != nil {
		t.Fatal(err)
	}
	s.refreshNodeControl(ctx, saved, false)
	if bytes.Equal(original, dial()) {
		t.Fatal("handshakes still use the previous certificate")
	}
	cert, key = issueControlTestServer(t, otherIssuer, []string{"panel.example", "*.panel.example"}, nil, now.Add(-time.Hour), now.Add(2*time.Hour), true)
	if err := importCert(cert, key); err == nil {
		t.Fatal("certificate change broke stored trust")
	}
	if err := s.certificateManager.Delete(ctx, "panel.example"); err == nil {
		t.Fatal("removed a certificate in use")
	}
	_ = dial()
	input.Enabled, input.Revision = false, saved.Revision
	if err := s.applyNodeControl(ctx, input); err != nil {
		t.Fatal(err)
	}
	if conn, err := net.DialTimeout("tcp", controltransport.JoinEndpoint(input.BindHost, input.ListenPort), time.Second); err == nil {
		conn.Close()
		t.Fatal("listener was left open")
	}
}

func TestManagedNodeControlConfigurationValidation(t *testing.T) {
	dir := t.TempDir()
	certFile, keyFile := filepath.Join(dir, "gateway.pem"), filepath.Join(dir, "gateway.key")
	s := newNodeControlTestServer(t, Config{Database: "sqlite:///" + filepath.Join(dir, "master.db"),
		CertificateBase: dir, ExternalAppsBase: dir, PanelTLSCert: certFile, PanelTLSKey: keyFile})
	issuer := newControlTestIssuer(t, "CA")
	writePair := func(names []string, ips []net.IP, from, until time.Time, includeRoot bool) {
		t.Helper()
		cert, key := issueControlTestServer(t, issuer, names, ips, from, until, includeRoot)
		if err := os.WriteFile(certFile, []byte(cert), 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(keyFile, []byte(key), 0600); err != nil {
			t.Fatal(err)
		}
	}
	now := time.Now()
	input := settingsapp.NodeControlInput{Enabled: true, Mode: "automatic", BindHost: "127.0.0.1",
		ListenPort: controlTestPort(t, unusedControlEndpoint(t))}
	wantError := func(input settingsapp.NodeControlInput, expected nodeControlProblem) {
		t.Helper()
		if err := s.applyNodeControl(t.Context(), input); controlProblem(err) != expected {
			t.Fatalf("got %v, want %v", err, expected)
		}
	}
	wantError(input, controlNoCertificate)
	writePair([]string{"panel.example", "other.example"}, nil, now.Add(-time.Hour), now.Add(time.Hour), true)
	wantError(input, controlPrimaryRequired)
	input.Mode, input.CustomHost, input.Certificate = "custom", "unmatched.example", gatewayControlCertificate
	wantError(input, controlCertName)
	input.CustomHost = "panel.example"
	writePair([]string{"panel.example"}, nil, now.Add(-2*time.Hour), now.Add(-time.Hour), true)
	wantError(input, controlCertExpired)
	writePair([]string{"panel.example"}, nil, now.Add(-time.Hour), now.Add(time.Hour), false)
	wantError(input, controlCertTrust)
	for _, hostname := range []string{"localhost", "127.0.0.1", "::", "0.0.0.0", "fe80::1", "localhost.", "[192.0.2.1]", "broken..example", "https://panel.example", "127.1", "panel.example:123"} {
		input.CustomHost = hostname
		wantError(input, controlBadEndpoint)
	}
	for _, address := range []string{"192.0.2.1", "2001:db8::1"} {
		input.CustomHost = address
		writePair(nil, []net.IP{net.ParseIP(address)}, now.Add(-time.Hour), now.Add(time.Hour), true)
		if err := s.applyNodeControl(t.Context(), input); err != nil {
			t.Fatal(err)
		}
		input.Revision++
		saved, err := s.settingsRepo.NodeControlSettings(t.Context())
		if err != nil || saved.Endpoint != net.JoinHostPort(address, "62443") {
			t.Fatalf("IP endpoint: %s, %v", saved.Endpoint, err)
		}
	}
}

func TestManagedNodeControlKeyConcurrencyAndEnvironment(t *testing.T) {
	dir := t.TempDir()
	cfg := Config{Database: "sqlite:///" + filepath.Join(dir, "master.db"), CertificateBase: dir, ExternalAppsBase: dir}
	s := newNodeControlTestServer(t, cfg)
	var wg sync.WaitGroup
	keys := make(chan string, 12)
	for range cap(keys) {
		wg.Go(func() {
			key, _, err := s.nodeControlKey(t.Context(), "", false)
			if err != nil {
				t.Error(err)
			}
			keys <- string(key)
		})
	}
	wg.Wait()
	close(keys)
	first := <-keys
	for key := range keys {
		if key != first || len(key) != 32 {
			t.Fatal("concurrent initialization generated different keys")
		}
	}
	if err := os.Chmod(s.cfg.NodeControlKeyFile, 0644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.nodeControlKey(t.Context(), "", false); !errors.Is(err, controlKeyError) {
		t.Fatalf("unsafe file permissions: %v", err)
	}
	cert, key := controlTestCertificate(t, dir, "127.0.0.1")
	endpoint := unusedControlEndpoint(t)
	cfg.ControlTransport = nodecontroller.ControlConfig{
		Listen: endpoint, Endpoint: endpoint, CertificateFile: cert, KeyFile: key,
		StateKey: base64.StdEncoding.EncodeToString(make([]byte, 32)),
	}
	legacy := newNodeControlTestServer(t, cfg)
	if !legacy.nodeController.ReverseControlAvailable() {
		t.Fatal("legacy configuration did not activate")
	}
	if err := legacy.applyNodeControl(t.Context(), settingsapp.NodeControlInput{Mode: "automatic"}); !errors.Is(err, controlEnvManaged) {
		t.Fatalf("legacy settings were editable: %v", err)
	}
	conflict := newNodeControlTestServer(t, cfg)
	if conflict.nodeController.ReverseControlAvailable() || conflict.nodeControlProblem != controlPortUnavailable {
		t.Fatal("legacy bind failure was not isolated from API startup")
	}
}

func newNodeControlTestServer(t *testing.T, cfg Config) *Server {
	t.Helper()
	s, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.nodeController.CloseControlTransport(); s.db.Close() })
	return s
}

type controlTestIssuer struct {
	cert *x509.Certificate
	key  ed25519.PrivateKey
	pem  string
}

func newControlTestIssuer(t *testing.T, name string) controlTestIssuer {
	t.Helper()
	pub, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1), NotBefore: time.Now().Add(-24 * time.Hour), NotAfter: time.Now().Add(24 * time.Hour),
		KeyUsage: x509.KeyUsageCertSign, IsCA: true, BasicConstraintsValid: true,
	}
	template.Subject.CommonName = name
	der, err := x509.CreateCertificate(rand.Reader, template, template, pub, key)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	return controlTestIssuer{cert, key, string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))}
}

func issueControlTestServer(t *testing.T, issuer controlTestIssuer, names []string, ips []net.IP, from, until time.Time, includeRoot bool) (string, string) {
	t.Helper()
	pub, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{
		SerialNumber: big.NewInt(until.UnixNano()), DNSNames: names, IPAddresses: ips,
		NotBefore: from, NotAfter: until, KeyUsage: x509.KeyUsageDigitalSignature,
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, template, issuer.cert, pub, issuer.key)
	if err != nil {
		t.Fatal(err)
	}
	rawKey, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	cert := string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))
	if includeRoot {
		cert += issuer.pem
	}
	return cert, string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: rawKey}))
}
