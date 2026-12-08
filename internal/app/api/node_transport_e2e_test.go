//go:build cgo

package api

import (
	"bufio"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	adminapp "github.com/rebeccapanel/rebecca/internal/app/admin"
	nodeapp "github.com/rebeccapanel/rebecca/internal/app/node"
	"github.com/rebeccapanel/rebecca/internal/app/nodecontroller"
	"github.com/rebeccapanel/rebecca/internal/controltransport"
)

func TestControlDirectionEndToEnd(t *testing.T) {
	binaryPath, xray := os.Getenv("REBECCA_E2E_NODE"), os.Getenv("REBECCA_E2E_XRAY")
	if binaryPath == "" || xray == "" {
		t.Skip("set REBECCA_E2E_NODE and REBECCA_E2E_XRAY to built binaries")
	}
	t.Setenv("HTTP_PROXY", "http://127.0.0.1:1")
	t.Setenv("HTTPS_PROXY", "http://127.0.0.1:1")
	t.Setenv("NO_PROXY", "127.0.0.1")
	work := t.TempDir()
	const reverseHost = "master-through-proxy.invalid"
	masterCert, masterKey := controlTestCertificate(t, work, reverseHost)
	nodeCert, nodeKey := controlTestCertificate(t, work, "node")
	read := func(t *testing.T, path string) string {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	endpoint := unusedControlEndpoint(t)
	masterTarget := net.JoinHostPort(reverseHost, strconv.Itoa(controlTestPort(t, endpoint)))
	nodeEndpoint := unusedControlEndpoint(t)
	nodePort := controlTestPort(t, nodeEndpoint)
	xrayPort := controlTestPort(t, unusedControlEndpoint(t))

	serverConfig := Config{
		ControlTransport: nodecontroller.ControlConfig{Listen: endpoint, Endpoint: masterTarget,
			CertificateFile: masterCert, KeyFile: masterKey, StateKey: base64.StdEncoding.EncodeToString(make([]byte, 32))},
		Database: "sqlite:///" + filepath.Join(work, "master.db"), CertificateBase: filepath.Join(work, "certs"),
		ExternalAppsBase: filepath.Join(work, "external"), JWTAccessTokenExpireMinutes: 60,
	}
	server, err := New(serverConfig)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = server.db.Close() })
	t.Cleanup(server.nodeController.CloseControlTransport)
	if _, err := server.db.Exec(`INSERT INTO default_certificates(id,private_key,certificate) VALUES(1,?,?)
		ON CONFLICT (id) DO UPDATE SET private_key=excluded.private_key, certificate=excluded.certificate`, read(t, nodeKey), read(t, nodeCert)); err != nil {
		t.Fatal(err)
	}
	insertMasterAPIAdmin(t, server.db, 1, "control-admin", "test-pass", adminapp.RoleFullAccess, adminapp.StatusActive)
	token := adminBearerToken(t, server, "control-admin", "test-pass")
	startWorker := func(controller nodecontroller.Controller) func() {
		ctx, cancel := context.WithCancel(t.Context())
		done := make(chan struct{})
		go func() { defer close(done); controller.RunControlTransport(ctx) }()
		return func() { cancel(); <-done }
	}
	stopWorker := startWorker(server.nodeController)
	t.Cleanup(func() { stopWorker(); server.nodeController.CloseControlTransport() })

	const forwardHost = "node-through-proxy.invalid"
	const forwardPassword = " fixture "
	forwardTarget := net.JoinHostPort(forwardHost, strconv.Itoa(nodePort))
	forward := newControlTestProxy(t, "http", forwardTarget, nodeEndpoint, forwardPassword, nil)
	forwardSOCKS := newControlTestProxy(t, "socks5", forwardTarget, nodeEndpoint, forwardPassword, nil)
	reverseHTTP := newControlTestProxy(t, "http", masterTarget, endpoint, "fixture", nil)
	reverseSOCKS := newControlTestProxy(t, "socks5", masterTarget, endpoint, "fixture", nil)

	nodeDir := filepath.Join(work, "node-data")
	if err := os.MkdirAll(nodeDir, 0700); err != nil {
		t.Fatal(err)
	}
	agent := &controlAgentProcess{
		binary: binaryPath, dir: work, env: []string{
			"SERVICE_HOST=127.0.0.1", "SERVICE_PORT=" + strconv.Itoa(nodePort),
			"XRAY_API_HOST=127.0.0.1", "XRAY_API_PORT=" + strconv.Itoa(xrayPort),
			"XRAY_EXECUTABLE_PATH=" + xray, "XRAY_ASSETS_PATH=" + filepath.Dir(xray),
			"REBECCA_DATA_DIR=" + nodeDir, "XRAY_LOG_DIR=" + nodeDir,
			"SSL_CERT_FILE=" + nodeCert, "SSL_KEY_FILE=" + nodeKey, "SSL_CLIENT_CERT_FILE=" + nodeCert,
		}, log: filepath.Join(work, "node.log"),
	}
	agent.start(t)
	t.Cleanup(func() {
		agent.stop()
		if t.Failed() {
			t.Log(read(t, agent.log))
		}
	})

	response := adminJSONRequest(t, server, http.MethodPost, "/api/node", token, jsonBody(t, map[string]any{
		"name": "control-e2e", "address": forwardHost, "control_port": nodePort, "api_port": xrayPort,
		"proxy_enabled": true, "proxy_type": "http", "proxy_host": "127.0.0.1",
		"proxy_port": forward.port, "proxy_username": "profile", "proxy_password": forwardPassword,
		"certificate": read(t, nodeCert), "certificate_key": read(t, nodeKey),
	}))
	if response.Code != http.StatusOK {
		t.Fatalf("create node: %d %s", response.Code, response.Body)
	}
	path := "/api/node/1/transport"
	get := func(t *testing.T) nodecontroller.TransportSettings {
		t.Helper()
		response := adminJSONRequest(t, server, http.MethodGet, path, token, "")
		var settings nodecontroller.TransportSettings
		if response.Code != http.StatusOK || json.Unmarshal(response.Body.Bytes(), &settings) != nil {
			t.Fatalf("read transport: %d %s", response.Code, response.Body)
		}
		if strings.Contains(response.Body.String(), "fixture") {
			t.Fatal("proxy credentials were returned by the settings endpoint")
		}
		return settings
	}
	set := func(t *testing.T, direction string, generation uint64, p *controlTestProxy, secret string, expected int) {
		t.Helper()
		update := nodecontroller.TransportUpdate{Direction: direction, Generation: generation}
		if p != nil {
			update.Proxy = &controltransport.Proxy{Type: p.kind, Host: "127.0.0.1", Port: p.port, Username: "profile"}
			update.Password = &secret
		}
		response := adminJSONRequest(t, server, http.MethodPut, path, token, jsonBody(t, update))
		if response.Code != expected {
			t.Fatalf("update transport: %d %s, expected %d", response.Code, response.Body, expected)
		}
	}
	wait := func(t *testing.T, mode string, generation uint64) nodecontroller.TransportSettings {
		t.Helper()
		deadline := time.Now().Add(25 * time.Second)
		for {
			s := get(t)
			if s.ActiveDirection == mode && s.ActiveGeneration == generation &&
				(mode != controltransport.Reverse || s.ReverseConnected) {
				return s
			}
			if time.Now().After(deadline) {
				t.Fatalf("transport did not activate: %+v; node log %s", s, read(t, agent.log))
			}
			time.Sleep(100 * time.Millisecond)
		}
	}
	health := func(t *testing.T) nodecontroller.RuntimeResult {
		t.Helper()
		ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
		defer cancel()
		res, err := server.nodeController.Health(ctx, nodecontroller.Request{NodeID: 1})
		if err != nil {
			t.Fatal(err)
		}
		return res
	}
	diagnose := func(t *testing.T, direction string, generation uint64, code string) {
		t.Helper()
		rec := adminJSONRequest(t, server, http.MethodPost, path+"/diagnostics", token, "")
		var result nodecontroller.ConnectionDiagnostic
		if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &result) != nil ||
			result.ActiveDirection != direction || result.ActiveGeneration != generation || result.Code != code {
			t.Fatalf("diagnose active transport: %d %s", rec.Code, rec.Body)
		}
	}
	change := func(t *testing.T, fields map[string]any, expected int) string {
		t.Helper()
		rec := adminJSONRequest(t, server, http.MethodPut, "/api/node/1", token, jsonBody(t, fields))
		if rec.Code != expected {
			t.Fatalf("update legacy node: %d %s, expected %d", rec.Code, rec.Body, expected)
		}
		return rec.Body.String()
	}

	t.Run("legacy direct path uses existing proxy", func(t *testing.T) {
		wait(t, controltransport.Direct, 0)
		diagnose(t, controltransport.Direct, 0, "ok")
		res := health(t)
		if !res.Connected || forward.accepted.Load() == 0 {
			t.Fatal("master did not use the legacy proxy")
		}
		if !slices.Contains(res.Capabilities, "usage_buffered_preview") {
			preview, err := server.nodeController.CollectUsage(t.Context(), nodecontroller.CollectUsageRequest{NodeID: 1, Users: true, NoReset: true})
			if err != nil || len(preview.Errors) != 1 || !strings.Contains(preview.Errors[0], "upgrade Rebecca-node") || preview.UserAcked != 0 {
				t.Fatalf("unsafe legacy preview: %+v, %v", preview, err)
			}
		}
	})
	t.Run("legacy proxy changes validate and reconnect", func(t *testing.T) {
		rejectCredentials := func(p *controlTestProxy, kind string) {
			t.Helper()
			body := change(t, map[string]any{"proxy_password": "wrong", "note": "unsaved"}, http.StatusUnprocessableEntity)
			if !strings.Contains(body, kind+" proxy authentication was rejected") ||
				strings.Contains(body, forwardPassword) || strings.Contains(body, "wrong") || p.denied.Load() == 0 {
				t.Fatalf("expected a safe proxy authentication error, got %s", body)
			}
			assertDBInt64(t, server.db, `SELECT COUNT(*) FROM nodes WHERE id = 1 AND status = 'connected' AND note IS NULL`, 1)
			if !health(t).Connected {
				t.Fatal("the rejected profile affected the healthy route")
			}
		}
		rejectCredentials(forward, "HTTP CONNECT")
		change(t, map[string]any{"proxy_type": "socks5", "proxy_port": forwardSOCKS.port, "proxy_password": forwardPassword}, http.StatusOK)
		if !health(t).Connected || forwardSOCKS.accepted.Load() == 0 {
			t.Fatal("master did not reconnect through SOCKS5")
		}
		change(t, map[string]any{"proxy_host": "http://127.0.0.1"}, http.StatusBadRequest)
		if !health(t).Connected {
			t.Fatal("an invalid proxy update changed the active profile")
		}
		rejectCredentials(forwardSOCKS, "SOCKS5")
		change(t, map[string]any{"proxy_enabled": false, "proxy_type": "socks5", "proxy_host": "127.0.0.1", "address": "127.0.0.1"}, http.StatusOK)
		assertDBInt64(t, server.db, `SELECT COUNT(*) FROM nodes WHERE id = 1 AND NOT proxy_enabled
			AND proxy_type IS NULL AND proxy_host IS NULL AND proxy_port IS NULL AND proxy_username IS NULL
			AND proxy_password IS NULL AND proxy_password_sealed IS NULL`, 1)
		if !health(t).Connected {
			t.Fatal("direct connection did not recover after intentionally disabling the proxy")
		}
		change(t, map[string]any{"address": forwardHost, "proxy_enabled": true, "proxy_type": "http", "proxy_host": "127.0.0.1",
			"proxy_port": forward.port, "proxy_username": "profile", "proxy_password": forwardPassword}, http.StatusOK)
		if !health(t).Connected || forward.accepted.Load() < 2 {
			t.Fatal("HTTP CONNECT did not recover after restoring the legacy profile")
		}
	})
	t.Run("an offline proxy edit supersedes an in-flight connection", func(t *testing.T) {
		entered, releaseTunnel := make(chan struct{}), make(chan struct{})
		signal := sync.OnceFunc(func() { close(entered) })
		release := sync.OnceFunc(func() { close(releaseTunnel) })
		defer release()
		slow := newControlTestProxy(t, "http", forwardTarget, nodeEndpoint, forwardPassword, func() {
			signal()
			<-releaseTunnel
		})
		if _, err := server.db.Exec(`UPDATE nodes SET status='connecting' WHERE id=1`); err != nil {
			t.Fatal(err)
		}
		change(t, map[string]any{"proxy_port": slow.port}, http.StatusOK)
		ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
		defer cancel()
		result := make(chan error, 1)
		go func() {
			_, err := server.nodeController.Health(ctx, nodecontroller.Request{NodeID: 1})
			result <- err
		}()
		select {
		case <-ctx.Done():
			t.Fatal("the old proxy did not receive CONNECT")
		case <-entered:
		}
		change(t, map[string]any{"proxy_port": forward.port}, http.StatusOK)
		release()
		select {
		case <-ctx.Done():
			t.Fatal("the superseded dial did not return")
		case err := <-result:
			if err == nil || !strings.Contains(err.Error(), "node connection settings changed during dial") {
				t.Fatalf("expected the old dial to be discarded, got %v", err)
			}
		}
		if !health(t).Connected {
			t.Fatal("the current proxy could not connect after the previous dial was discarded")
		}
	})
	t.Run("concurrent direct probes share a connection", func(t *testing.T) {
		proxy := newControlTestProxy(t, "http", forwardTarget, nodeEndpoint, forwardPassword, nil)
		change(t, map[string]any{"proxy_port": proxy.port}, http.StatusOK)
		before := proxy.accepted.Load()
		ctx, cancel := context.WithTimeout(t.Context(), 12*time.Second)
		defer cancel()
		const probes = 12
		start := make(chan struct{})
		type probeResult struct {
			connected bool
			err       error
		}
		results := make(chan probeResult, probes)
		for range probes {
			go func() {
				<-start
				result, err := server.nodeController.Health(ctx, nodecontroller.Request{NodeID: 1})
				results <- probeResult{connected: result.Connected, err: err}
			}()
		}
		close(start)
		for range probes {
			result := <-results
			if result.err != nil || !result.connected {
				t.Errorf("concurrent health probe failed: %v", result.err)
			}
		}
		if tunnels := proxy.accepted.Load() - before; tunnels != 1 {
			t.Fatalf("expected %d probes to use one proxy tunnel, got %d tunnels", probes, tunnels)
		}
		change(t, map[string]any{"proxy_port": forward.port}, http.StatusOK)
		if !health(t).Connected {
			t.Fatal("the original proxy did not reconnect")
		}
	})
	// A second, direct-only node shares this master for the entire cutover.
	secondaryPort := controlTestPort(t, unusedControlEndpoint(t))
	secondaryXrayPort := controlTestPort(t, unusedControlEndpoint(t))
	secondaryDir := filepath.Join(work, "secondary")
	if err := os.MkdirAll(secondaryDir, 0700); err != nil {
		t.Fatal(err)
	}
	secondCert, secondKey := controlTestCertificate(t, work, "secondary")
	secondary := &controlAgentProcess{
		binary: binaryPath, dir: work, log: filepath.Join(secondaryDir, "node.log"),
		env: append(append([]string(nil), agent.env...),
			"SERVICE_PORT="+strconv.Itoa(secondaryPort), "XRAY_API_PORT="+strconv.Itoa(secondaryXrayPort),
			"REBECCA_DATA_DIR="+secondaryDir, "XRAY_LOG_DIR="+secondaryDir,
			"SSL_CERT_FILE="+secondCert, "SSL_KEY_FILE="+secondKey, "SSL_CLIENT_CERT_FILE="+secondCert),
	}
	secondary.start(t)
	t.Cleanup(secondary.stop)
	response = adminJSONRequest(t, server, http.MethodPost, "/api/node", token, jsonBody(t, map[string]any{
		"name": "other-node", "address": "127.0.0.1", "port": secondaryPort, "api_port": secondaryXrayPort,
		"certificate": read(t, secondCert), "certificate_key": read(t, secondKey),
	}))
	if response.Code != http.StatusOK {
		t.Fatalf("create second node: %d %s", response.Code, response.Body)
	}
	verifySecondary := func(t *testing.T) {
		t.Helper()
		ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
		defer cancel()
		other, err := server.nodeController.ControlTransport(ctx, 2)
		if err != nil || other.ActiveDirection != controltransport.Direct || other.ActiveGeneration != 0 {
			t.Fatalf("switching another node affected the direct node's configuration: %+v %v", other, err)
		}
		result, err := server.nodeController.Health(ctx, nodecontroller.Request{NodeID: 2})
		if err != nil || !result.Connected {
			t.Fatalf("second direct node could not be reached: %v", err)
		}
	}
	verifySecondary(t)
	const config = `{"inbounds":[],"outbounds":[{"protocol":"freedom","tag":"direct"}]}`
	if _, err := server.nodeController.Connect(t.Context(), nodecontroller.Request{NodeID: 1, ConfigJSON: config}); err != nil {
		t.Fatalf("start the real Xray process: %v; node log %s", err, read(t, agent.log))
	}
	pid := health(t).XrayMetrics.PID
	if pid == 0 {
		t.Fatal("expected a running Xray process")
	}

	t.Run("automatic enrollment and reverse SOCKS5", func(t *testing.T) {
		set(t, controltransport.Reverse, 0, reverseSOCKS, "fixture", http.StatusAccepted)
		settings := wait(t, controltransport.Reverse, 1)
		if !settings.HasCertificate || !settings.HasPassword || reverseSOCKS.accepted.Load() == 0 || health(t).XrayMetrics.PID != pid {
			t.Fatal("reverse SOCKS5 did not preserve the active Xray process")
		}
		diagnose(t, controltransport.Reverse, 1, "ok")
		set(t, controltransport.Direct, 0, nil, "", http.StatusConflict)
		verifySecondary(t)
	})
	t.Run("bad reverse password preserves current route", func(t *testing.T) {
		set(t, controltransport.Reverse, 1, reverseHTTP, "incorrect", http.StatusAccepted)
		deadline := time.Now().Add(10 * time.Second)
		for reverseHTTP.denied.Load() == 0 && time.Now().Before(deadline) {
			time.Sleep(100 * time.Millisecond)
		}
		settings := get(t)
		if reverseHTTP.denied.Load() == 0 || settings.ActiveGeneration != 1 || settings.Generation != 2 || health(t).XrayMetrics.PID != pid {
			t.Fatalf("invalid candidate affected the active route: %+v", settings)
		}
		diagnose(t, controltransport.Reverse, 1, "ok")
	})
	t.Run("replace reverse proxy with HTTP CONNECT", func(t *testing.T) {
		set(t, controltransport.Reverse, 2, reverseHTTP, "fixture", http.StatusAccepted)
		wait(t, controltransport.Reverse, 3)
		if reverseHTTP.accepted.Load() == 0 || health(t).XrayMetrics.PID != pid {
			t.Fatal("reverse HTTP replacement did not preserve the active Xray process")
		}
	})
	t.Run("back to master initiated on the existing proxy", func(t *testing.T) {
		set(t, controltransport.Direct, 3, nil, "", http.StatusAccepted)
		stored := wait(t, controltransport.Direct, 4)
		if stored.Proxy.Type != "http" || !stored.HasPassword {
			t.Fatal("switching to direct management erased the saved reverse proxy")
		}
		if health(t).XrayMetrics.PID != pid {
			t.Fatal("switching back restarted Xray")
		}
	})
	t.Run("persistent reverse restart with listen port disabled", func(t *testing.T) {
		set(t, controltransport.Reverse, 4, nil, "", http.StatusAccepted)
		wait(t, controltransport.Reverse, 5)
		agent.stop()
		agent.env = append(agent.env, "REBECCA_CONTROL_REVERSE_ONLY=true")
		agent.start(t)
		wait(t, controltransport.Reverse, 5)
		if !health(t).Connected {
			t.Fatal("restarted reverse node was not connected")
		}
		dial := net.Dialer{Timeout: 200 * time.Millisecond}
		if conn, err := dial.Dial("tcp", nodeEndpoint); err == nil {
			_ = conn.Close()
			t.Fatal("reverse-only node accepted an inbound control socket")
		}
	})
	t.Run("revocation and reverse-only re-enrollment with a new key", func(t *testing.T) {
		oldIdentity, err := agent.certificate("--control-certificate")
		if err != nil {
			t.Fatal(err)
		}
		rec := adminJSONRequest(t, server, http.MethodDelete, path+"/identity", token, "")
		if rec.Code != http.StatusNoContent || !get(t).IdentityRevoked || get(t).ReverseConnected {
			t.Fatalf("revocation failed: %d %s", rec.Code, rec.Body)
		}
		diagnose(t, controltransport.Reverse, 5, "identity_revoked")
		rec = adminJSONRequest(t, server, http.MethodPut, path, token, jsonBody(t, nodecontroller.TransportUpdate{
			Direction: controltransport.Reverse, Generation: 5, NodeCertificatePEM: oldIdentity,
		}))
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("revoked identity was accepted: %d %s", rec.Code, rec.Body)
		}
		newIdentity, err := agent.certificate("--rotate-control-certificate")
		if err != nil || newIdentity == oldIdentity {
			t.Fatalf("could not rotate the identity: %v", err)
		}
		rec = adminJSONRequest(t, server, http.MethodPut, path, token, jsonBody(t, nodecontroller.TransportUpdate{
			Direction: controltransport.Reverse, Generation: 5, NodeCertificatePEM: newIdentity,
		}))
		if rec.Code != http.StatusAccepted {
			t.Fatalf("re-enrollment: %d %s", rec.Code, rec.Body)
		}
		rec = adminJSONRequest(t, server, http.MethodGet, path+"/bootstrap", token, "")
		if rec.Code != http.StatusOK || rec.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("bootstrap response invalid: %d", rec.Code)
		}
		bootstrap := filepath.Join(work, "bootstrap.json")
		if err := os.WriteFile(bootstrap, rec.Body.Bytes(), 0600); err != nil {
			t.Fatal(err)
		}
		agent.stop()
		agent.env = append(agent.env, "REBECCA_CONTROL_BOOTSTRAP="+bootstrap)
		agent.start(t)
		s := wait(t, controltransport.Reverse, 6)
		if s.IdentityRevoked || !health(t).Connected {
			t.Fatal("reverse-only bootstrap did not recover management")
		}
	})

	t.Run("master reconnects the enrolled reverse node after restart", func(t *testing.T) {
		pid := health(t).XrayMetrics.PID
		if pid == 0 {
			t.Fatal("Xray did not recover its cached configuration")
		}
		stopWorker()
		server.nodeController.CloseControlTransport()
		repository := nodecontroller.NewRepository(server.db, server.dialect).WithProxyPasswords(server.nodeProxyPasswords)
		controller, err := nodecontroller.ConfigureControlTransport(nodecontroller.NewController(repository), serverConfig.ControlTransport)
		if err != nil {
			t.Fatal(err)
		}
		server.nodeController = controller
		stopWorker = startWorker(controller)
		wait(t, controltransport.Reverse, 6)
		if health(t).XrayMetrics.PID != pid {
			t.Fatal("master restart disturbed the running Xray process")
		}
	})

	// Run after the mixed-version compatibility cases. This scenario uses the
	// periodic usage checkpoint implemented by the upgraded node.
	t.Run("offline usage survives a node crash and a failed master commit", func(t *testing.T) {
		if _, err := server.db.Exec(`INSERT INTO users (id,username,status) VALUES (93761,'offline-usage','active')`); err != nil {
			t.Fatal(err)
		}
		stopWorker()
		server.nodeController.CloseControlTransport()
		// Supply the same disconnect record that the OpenVPN hook appends.
		source := filepath.Join(nodeDir, "openvpn", "usage.tsv")
		if err := os.MkdirAll(filepath.Dir(source), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(source, []byte("openvpn:93761\t8193\n"), 0600); err != nil {
			t.Fatal(err)
		}
		deadline := time.Now().Add(140 * time.Second)
		for {
			data, _ := os.ReadFile(filepath.Join(nodeDir, "usage-spool.json"))
			if bytes.Contains(data, []byte("openvpn:93761")) {
				break
			}
			if time.Now().After(deadline) {
				t.Fatal("offline node did not checkpoint the user's traffic")
			}
			time.Sleep(100 * time.Millisecond)
		}
		if err := agent.cmd.Process.Kill(); err != nil {
			t.Fatal(err)
		}
		_ = agent.cmd.Wait()
		agent.cmd = nil
		repository := nodecontroller.NewRepository(server.db, server.dialect).WithProxyPasswords(server.nodeProxyPasswords)
		controller, err := nodecontroller.ConfigureControlTransport(nodecontroller.NewController(repository), serverConfig.ControlTransport)
		if err != nil {
			t.Fatal(err)
		}
		server.nodeController = controller
		stopWorker = startWorker(controller)
		agent.start(t)
		wait(t, controltransport.Reverse, 6)
		if !health(t).Connected {
			t.Fatal("management did not recover")
		}
		collect := func(preview bool) nodecontroller.CollectUsageResult {
			t.Helper()
			res, err := controller.CollectUsage(t.Context(), nodecontroller.CollectUsageRequest{NodeID: 1, Users: true, NoReset: preview})
			if err != nil {
				t.Fatal(err)
			}
			return res
		}
		for range 2 {
			if result := collect(true); len(result.Errors) > 0 || result.UserSamples < 1 || result.UserAcked != 0 {
				t.Fatalf("invalid preview: %+v", result)
			}
		}
		assertDBInt64(t, server.db, `SELECT COUNT(*) FROM node_usage_user_queue WHERE user_id=93761`, 0)
		if _, err := server.db.Exec(`CREATE TRIGGER reject_test_receipt BEFORE INSERT ON node_usage_receipts BEGIN SELECT RAISE(ABORT,'usage storage fixture'); END`); err != nil {
			t.Fatal(err)
		}
		if result := collect(false); len(result.Errors) == 0 || result.UserAcked != 0 {
			t.Fatalf("master acknowledged failed write: %+v", result)
		}
		if _, err := server.db.Exec("DROP TRIGGER reject_test_receipt"); err != nil {
			t.Fatal(err)
		}
		if result := collect(false); len(result.Errors) > 0 || result.UserAcked != 1 {
			t.Fatalf("batch retry failed: %+v", result)
		}
		if result := collect(false); len(result.Errors) > 0 || result.UserAcked != 0 {
			t.Fatalf("unexpected second delivery: %+v", result)
		}
		if _, err := controller.FlushStagedUsage(t.Context(), 100, nodecontroller.UsagePersistOptions{}); err != nil {
			t.Fatal(err)
		}
		assertDBInt64(t, server.db, `SELECT used_traffic FROM users WHERE id=93761`, 8193)
	})
	t.Run("SIGTERM checkpoints usage before stopping Xray", func(t *testing.T) {
		if health(t).XrayMetrics.PID == 0 {
			t.Fatal("expected running Xray before service stop")
		}
		source := filepath.Join(nodeDir, "openvpn", "usage.tsv")
		if err := os.WriteFile(source, []byte("openvpn:93762\t12345\n"), 0600); err != nil {
			t.Fatal(err)
		}
		before := len(read(t, agent.log))
		if err := agent.stopWithSignal(syscall.SIGTERM); err != nil {
			t.Fatal(err)
		}
		if data := read(t, filepath.Join(nodeDir, "usage-spool.json")); !strings.Contains(data, "openvpn:93762") {
			t.Fatal("usage collected at shutdown was not persisted")
		}
		if conn, err := net.DialTimeout("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(xrayPort)), time.Second); err == nil {
			_ = conn.Close()
			t.Fatal("Xray continued running after the agent exited")
		}
		if strings.Contains(read(t, agent.log)[before:], "xray exited unexpectedly") {
			t.Fatal("normal service stop triggered watchdog recovery")
		}
		agent.start(t)
		wait(t, controltransport.Reverse, 6)
		if health(t).XrayMetrics.PID == 0 {
			t.Fatal("Xray did not recover its cached configuration after service stop")
		}
	})
	t.Run("authenticated sing-box in both directions", func(t *testing.T) {
		binary := os.Getenv("REBECCA_E2E_PROXY_BINARY")
		if binary == "" {
			t.Skip("set REBECCA_E2E_PROXY_BINARY to sing-box for the independent proxy test")
		}
		proxy, host, port := startControlInteropProxy(t, binary, forwardHost, reverseHost, forwardPassword)
		agent.stop()
		agent.env = append(agent.env, "REBECCA_CONTROL_REVERSE_ONLY=false")
		agent.start(t)
		state := wait(t, controltransport.Reverse, 6)
		initialPID := health(t).XrayMetrics.PID
		if initialPID == 0 {
			t.Fatal("Xray did not recover after the node restart")
		}
		for _, kind := range []string{"http", "socks5"} {
			t.Run(kind, func(t *testing.T) {
				change(t, map[string]any{"proxy_type": kind, "proxy_host": host, "proxy_port": port}, http.StatusOK)
				set(t, controltransport.Direct, state.Generation, nil, "", http.StatusAccepted)
				state = wait(t, controltransport.Direct, state.Generation+1)
				if health(t).XrayMetrics.PID != initialPID {
					t.Fatal("changing the forward proxy interrupted Xray")
				}
				proxy.stop()
				// This address is directly reachable. An implicit direct fallback would succeed.
				change(t, map[string]any{"address": "127.0.0.1"}, http.StatusOK)
				probe, cancel := context.WithTimeout(t.Context(), 2*time.Second)
				_, err := server.nodeController.Health(probe, nodecontroller.Request{NodeID: 1})
				cancel()
				if err == nil {
					t.Fatal("management bypassed the unavailable forward proxy")
				}
				change(t, map[string]any{"address": forwardHost}, http.StatusOK)
				proxy.start(t)
				if health(t).XrayMetrics.PID != initialPID {
					t.Fatal("recovering the forward proxy interrupted Xray")
				}

				password := forwardPassword
				edit := nodecontroller.TransportUpdate{
					Generation: state.Generation, Direction: controltransport.Reverse, Password: &password,
					Proxy: &controltransport.Proxy{Type: kind, Host: host, Port: port, Username: "profile"},
				}
				rec := adminJSONRequest(t, server, http.MethodPut, path, token, jsonBody(t, edit))
				if rec.Code != http.StatusAccepted {
					t.Fatalf("set reverse proxy: %d %s", rec.Code, rec.Body)
				}
				state = wait(t, controltransport.Reverse, state.Generation+1)
				proxy.stop()
				deadline := time.Now().Add(10 * time.Second)
				for get(t).ReverseConnected && time.Now().Before(deadline) {
					time.Sleep(50 * time.Millisecond)
				}
				if get(t).ReverseConnected {
					t.Fatal("master still reports a connected reverse tunnel after stopping the proxy")
				}
				if _, err := server.nodeController.Health(t.Context(), nodecontroller.Request{NodeID: 1}); err == nil {
					t.Fatal("management succeeded while the required proxy was down")
				}
				proxy.start(t)
				state = wait(t, controltransport.Reverse, state.Generation)
				if health(t).XrayMetrics.PID != initialPID {
					t.Fatal("recovering the reverse proxy interrupted Xray")
				}
				verifySecondary(t)
			})
		}
	})

}

func controlTestCertificate(t *testing.T, dir, name string) (string, string) {
	t.Helper()
	cert, key, err := nodeapp.GenerateCertificate(name)
	if err != nil {
		t.Fatal(err)
	}
	certFile, keyFile := filepath.Join(dir, name+".pem"), filepath.Join(dir, name+".key")
	if err := os.WriteFile(certFile, []byte(cert), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(keyFile, []byte(key), 0600); err != nil {
		t.Fatal(err)
	}
	return certFile, keyFile
}

type controlAgentProcess struct {
	binary, dir, log string
	readyAddress     string
	env, args        []string
	cmd              *exec.Cmd
}

func (p *controlAgentProcess) certificate(argument string) (string, error) {
	cmd := exec.Command(p.binary, argument)
	cmd.Dir = p.dir
	cmd.Env = append(os.Environ(), p.env...)
	output, err := cmd.Output()
	return string(output), err
}

func (p *controlAgentProcess) start(t *testing.T) {
	t.Helper()
	file, err := os.OpenFile(p.log, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	p.cmd = exec.Command(p.binary, p.args...)
	p.cmd.Dir = p.dir
	p.cmd.Env = append(os.Environ(), p.env...)
	p.cmd.Stdout, p.cmd.Stderr = file, file
	if err := p.cmd.Start(); err != nil {
		t.Fatal(err)
	}
	if p.readyAddress != "" {
		deadline := time.Now().Add(5 * time.Second)
		for {
			conn, err := net.DialTimeout("tcp", p.readyAddress, 100*time.Millisecond)
			if err == nil {
				_ = conn.Close()
				break
			}
			if time.Now().After(deadline) {
				t.Fatalf("process did not open its listener: %v", err)
			}
			time.Sleep(25 * time.Millisecond)
		}
	}
}

func (p *controlAgentProcess) stop() {
	_ = p.stopWithSignal(os.Interrupt)
}

func (p *controlAgentProcess) stopWithSignal(signal os.Signal) error {
	if p.cmd == nil || p.cmd.Process == nil {
		return nil
	}
	cmd := p.cmd
	p.cmd = nil
	if err := cmd.Process.Signal(signal); err != nil {
		_ = cmd.Wait()
		return err
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		return err
	case <-time.After(25 * time.Second):
		_ = cmd.Process.Kill()
		<-done
		return fmt.Errorf("process did not stop after %s", signal)
	}
}

func unusedControlEndpoint(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return l.Addr().String()
}

func controlTestPort(t *testing.T, addr string) int {
	t.Helper()
	_, text, err := net.SplitHostPort(addr)
	if err != nil {
		t.Fatal(err)
	}
	port, err := strconv.Atoi(text)
	if err != nil {
		t.Fatal(err)
	}
	return port
}

type controlTestProxy struct {
	kind     string
	port     int
	accepted atomic.Int64
	denied   atomic.Int64
}

func newControlTestProxy(t *testing.T, kind, target, backend, password string, beforeTunnel func()) *controlTestProxy {
	t.Helper()
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	p := &controlTestProxy{kind: kind, port: listener.Addr().(*net.TCPAddr).Port}
	t.Cleanup(func() { _ = listener.Close() })
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go p.forward(conn, target, backend, password, beforeTunnel)
		}
	}()
	return p
}

func (p *controlTestProxy) forward(conn net.Conn, target, upstream, password string, beforeTunnel func()) {
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(3 * time.Second))
	reader := bufio.NewReader(conn)
	switch p.kind {
	case "http":
		req, err := http.ReadRequest(reader)
		if err != nil || req.Method != http.MethodConnect || req.Host != target {
			return
		}
		if req.Header.Get("Proxy-Authorization") != "Basic "+base64.StdEncoding.EncodeToString([]byte("profile:"+password)) {
			p.denied.Add(1)
			_, _ = io.WriteString(conn, "HTTP/1.1 407 Proxy Authentication Required\r\nContent-Length: 0\r\n\r\n")
			return
		}
	case "socks5":
		exact := func(want string) bool {
			got := make([]byte, len(want))
			_, err := io.ReadFull(reader, got)
			return err == nil && string(got) == want
		}
		if !exact("\x05\x02\x00\x02") {
			return
		}
		_, _ = conn.Write([]byte{5, 2})
		if !exact("\x01\x07profile") {
			return
		}
		size, err := reader.ReadByte()
		if err != nil {
			return
		}
		provided := make([]byte, int(size))
		if _, err := io.ReadFull(reader, provided); err != nil {
			return
		}
		if string(provided) != password {
			p.denied.Add(1)
			_, _ = conn.Write([]byte{1, 1})
			return
		}
		_, _ = conn.Write([]byte{1, 0})
		var header [4]byte
		if _, err := io.ReadFull(reader, header[:]); err != nil || header[0] != 5 || header[1] != 1 {
			return
		}
		var sizeAndPort int
		switch header[3] {
		case 1:
			sizeAndPort = 4 + 2
		case 3:
			length, err := reader.ReadByte()
			if err != nil {
				return
			}
			sizeAndPort = int(length) + 2
		default:
			return
		}
		address := make([]byte, sizeAndPort)
		if _, err := io.ReadFull(reader, address); err != nil {
			return
		}
		hostBytes := address[:sizeAndPort-2]
		host := string(hostBytes)
		if header[3] == 1 {
			host = net.IP(hostBytes).String()
		}
		port := binary.BigEndian.Uint16(address[sizeAndPort-2:])
		if net.JoinHostPort(host, strconv.Itoa(int(port))) != target {
			return
		}
	}
	if beforeTunnel != nil {
		beforeTunnel()
	}
	backend, err := net.DialTimeout("tcp", upstream, time.Second)
	if err != nil {
		return
	}
	defer backend.Close()
	_ = conn.SetDeadline(time.Time{})
	p.accepted.Add(1)
	if p.kind == "http" {
		_, err = io.WriteString(conn, "HTTP/1.1 200 Connection Established\r\n\r\n")
	} else {
		_, err = conn.Write([]byte{5, 0, 0, 1, 0, 0, 0, 0, 0, 0})
	}
	if err != nil {
		return
	}
	var relay sync.WaitGroup
	relay.Go(func() {
		_, _ = io.Copy(backend, reader)
		_ = backend.Close()
	})
	_, _ = io.Copy(conn, backend)
	_ = conn.Close()
	relay.Wait()
}

// Route both test-only hostnames to loopback without adding them to the host resolver.
func startControlInteropProxy(t *testing.T, binary, forwardHost, reverseHost, password string) (*controlAgentProcess, string, int) {
	t.Helper()
	host, fieldHost := "127.0.0.1", "127.0.0.1"
	if probe, err := net.Listen("tcp6", "[::1]:0"); err == nil {
		_ = probe.Close()
		host, fieldHost = "::1", "[::1]"
	}
	listener, err := net.Listen("tcp", net.JoinHostPort(host, "0"))
	if err != nil {
		t.Fatal(err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	_ = listener.Close()
	settings := map[string]any{
		"inbounds": []any{map[string]any{"type": "mixed", "listen": host, "listen_port": port,
			"users": []any{map[string]string{"username": "profile", "password": password}}}},
		"route": map[string]any{"rules": []any{
			map[string]any{"domain": []string{forwardHost, reverseHost}, "action": "route", "outbound": "local", "override_address": "127.0.0.1"},
			map[string]string{"action": "reject"},
		}},
		"outbounds": []any{map[string]string{"type": "direct", "tag": "local"}},
	}
	data, err := json.Marshal(settings)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "proxy.json")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	proxy := &controlAgentProcess{binary: binary, args: []string{"run", "-c", path}, dir: dir, log: filepath.Join(dir, "proxy.log"), readyAddress: net.JoinHostPort(host, strconv.Itoa(port))}
	t.Cleanup(func() {
		proxy.stop()
		if t.Failed() {
			log, _ := os.ReadFile(proxy.log)
			t.Log(string(log))
		}
	})
	proxy.start(t)
	return proxy, fieldHost, port
}

func jsonBody(t *testing.T, value any) string {
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return string(encoded)
}
