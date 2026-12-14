//go:build cgo

package api

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	adminapp "github.com/rebeccapanel/rebecca/internal/app/admin"
	"github.com/rebeccapanel/rebecca/internal/app/nodecontroller"
	settingsapp "github.com/rebeccapanel/rebecca/internal/app/settings"
	"github.com/rebeccapanel/rebecca/internal/controltransport"
)

func TestNodeQuickInstall(t *testing.T) {
	testNodeQuickInstall(t, false)
}

func TestNodeQuickInstallManaged(t *testing.T) {
	testNodeQuickInstall(t, true)
}

func testNodeQuickInstall(t *testing.T, managed bool) {
	dir := t.TempDir()
	endpoint := unusedControlEndpoint(t)
	target := endpoint
	certHost := "127.0.0.1"
	if managed {
		certHost = "panel.example"
		target = controltransport.JoinEndpoint(certHost, controlTestPort(t, endpoint))
	}
	masterCert, masterKey := controlTestCertificate(t, dir, certHost)
	database := os.Getenv("REBECCA_E2E_INSTALL_DATABASE_URL")
	if managed {
		database = os.Getenv("REBECCA_E2E_MANAGED_DATABASE_URL")
	}
	if database == "" {
		database = "sqlite:///" + filepath.Join(dir, "master.db")
	}
	cfg := Config{NodeInstallArtifactDir: dir, Database: database, CertificateBase: dir, ExternalAppsBase: dir, JWTAccessTokenExpireMinutes: 60}
	if managed {
		cfg.PanelTLSCert, cfg.PanelTLSKey = masterCert, masterKey
	} else {
		cfg.ControlTransport = nodecontroller.ControlConfig{
			Listen: endpoint, Endpoint: target, CertificateFile: masterCert, KeyFile: masterKey,
			StateKey: base64.StdEncoding.EncodeToString(make([]byte, 32)),
		}
	}
	server, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { server.nodeController.CloseControlTransport(); server.db.Close() })
	insertMasterAPIAdmin(t, server.db, 1, "quick-admin", "fixture", adminapp.RoleFullAccess, adminapp.StatusActive)
	admin := adminBearerToken(t, server, "quick-admin", "fixture")
	if managed {
		saved, err := server.settingsRepo.NodeControlSettings(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		input := settingsapp.NodeControlInput{
			Revision: saved.Revision,
			Enabled:  true, Mode: "custom", CustomHost: certHost,
			PublicPort: controlTestPort(t, target), ListenPort: controlTestPort(t, endpoint),
			BindHost: "127.0.0.1", Certificate: gatewayControlCertificate,
		}
		rec := adminJSONRequest(t, server, http.MethodPut, "/api/settings/node-connectivity", admin, jsonBody(t, input))
		if rec.Code != http.StatusOK {
			t.Fatalf("enable dashboard listener: %d %s", rec.Code, rec.Body)
		}
	}

	xrayPort := controlTestPort(t, unusedControlEndpoint(t))
	serviceAddr := unusedControlEndpoint(t)
	port := controlTestPort(t, serviceAddr)
	if _, err := server.db.Exec(`INSERT INTO nodes(id,name,address,port,api_port,status) VALUES(1,'quick','127.0.0.1',?,?,'connecting')`, port, xrayPort); err != nil {
		t.Fatal(err)
	}
	proxy := newControlTestProxy(t, "http", target, endpoint, "fixture", nil)
	secret := "fixture"
	update := nodecontroller.TransportUpdate{Direction: controltransport.Reverse, Proxy: &controltransport.Proxy{Type: "http", Host: "127.0.0.1", Port: proxy.port, Username: "profile"}, Password: &secret}
	if err = server.nodeController.SetControlTransport(t.Context(), 1, update); err != nil {
		t.Fatal(err)
	}
	request := func(method, path, token, body string, want int) []byte {
		t.Helper()
		rec := adminJSONRequest(t, server, method, path, token, body)
		if rec.Code != want {
			t.Fatalf("%s %s: got HTTP %d, want %d", method, path, rec.Code, want)
		}
		return rec.Body.Bytes()
	}
	const issue = "/api/node/1/transport/install-token"
	const root = "/api/node-install/1/"
	request("POST", issue, "", `{"generation":1}`, 401)
	request("POST", issue, admin, `{"generation":1}`, 409)
	if err = os.WriteFile(filepath.Join(dir, "rebecca-node-linux-amd64"), []byte("node-artifact"), 0600); err != nil {
		t.Fatal(err)
	}
	newToken := func(generation int) string {
		t.Helper()
		var ticket nodecontroller.InstallTicket
		if err := json.Unmarshal(request("POST", issue, admin, jsonBody(t, map[string]int{"generation": generation}), 200), &ticket); err != nil {
			t.Fatal(err)
		}
		if len(ticket.Token) != 43 || ticket.Expires <= time.Now().Unix() {
			t.Fatal("invalid ticket")
		}
		return "Bearer " + ticket.Token
	}
	old := newToken(1)
	code := newToken(1)
	request("POST", root+"prepare", old, "", 403)
	request("POST", "/api/node-install/2/prepare", code, "", 403)
	request("POST", root+"prepare", "", "", 403)
	if _, err = server.db.Exec(`UPDATE node_control_transports SET install_expiry=1 WHERE node_id=1`); err != nil {
		t.Fatal(err)
	}
	request("GET", root+"binary/amd64", code, "", 403)
	code = newToken(1)
	update.Generation = 1
	if err = server.nodeController.SetControlTransport(t.Context(), 1, update); err != nil {
		t.Fatal(err)
	}
	request("POST", root+"prepare", code, "", 403)
	code = newToken(2)
	if string(request("GET", root+"binary/amd64", code, "", 200)) != "node-artifact" {
		t.Fatal("wrong artifact")
	}
	request("GET", root+"binary/unknown", code, "", 404)
	request("POST", root+"finish", code, `{}`, 400)
	var plan nodecontroller.InstallPlan
	if err = json.Unmarshal(request("POST", root+"prepare", code, "", 200), &plan); err != nil {
		t.Fatal(err)
	}
	if plan.APIPort != xrayPort || plan.Port != port || !strings.Contains(string(plan.Profile), secret) {
		t.Fatal("incomplete bootstrap")
	}
	read := func(p string) string {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	cert, key := controlTestCertificate(t, dir, "local-service")
	binary := os.Getenv("REBECCA_E2E_NODE")
	agent := controlAgentProcess{binary: binary, dir: dir, log: filepath.Join(dir, "node.log"), env: []string{
		"SERVICE_PORT=" + strconv.Itoa(port), "XRAY_API_PORT=" + strconv.Itoa(xrayPort),
		"REBECCA_DATA_DIR=" + dir, "SSL_CERT_FILE=" + cert, "SSL_KEY_FILE=" + key, "SSL_CLIENT_CERT_FILE=" + cert,
		"REBECCA_CONTROL_REVERSE_ONLY=true", "REBECCA_CONTROL_BOOTSTRAP=" + filepath.Join(dir, "bootstrap.json"),
		"XRAY_EXECUTABLE_PATH=" + os.Getenv("REBECCA_E2E_XRAY"),
	}}
	var identity string
	if binary != "" {
		identity, err = agent.certificate("--control-certificate")
		if err != nil {
			t.Fatal(err)
		}
	} else {
		public, _ := controlTestCertificate(t, dir, "reverse")
		identity = read(public)
	}
	payload := nodecontroller.InstallIdentity{Reverse: identity, Certificate: read(cert), Key: read(key), Port: port, APIPort: xrayPort + 1}
	request("POST", root+"finish", code, jsonBody(t, payload), 403)
	// A failed port check rolls back both the fingerprint and the consumed grant.
	request("POST", root+"prepare", code, "", 200)
	payload.APIPort = xrayPort
	body := jsonBody(t, payload)
	var wg sync.WaitGroup
	statuses := make(chan int, 2)
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			statuses <- adminJSONRequest(t, server, "POST", root+"finish", code, body).Code
		}()
	}
	wg.Wait()
	close(statuses)
	got := map[int]int{}
	for code := range statuses {
		got[code]++
	}
	if got[204] != 1 || got[403] != 1 {
		t.Fatalf("concurrent claims: %v", got)
	}
	request("POST", root+"prepare", code, "", 403)
	request("POST", issue, admin, `{"generation":2}`, 409)
	t.Run("real reverse agent through proxy", func(t *testing.T) {
		if binary == "" {
			t.Skip("set REBECCA_E2E_NODE for process integration")
		}
		if err = os.WriteFile(filepath.Join(dir, "bootstrap.json"), plan.Profile, 0600); err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithCancel(t.Context())
		done := make(chan struct{})
		go func() { defer close(done); server.nodeController.RunControlTransport(ctx) }()
		defer func() { cancel(); <-done }()
		agent.start(t)
		defer agent.stop()
		deadline := time.Now().Add(30 * time.Second)
		for time.Now().Before(deadline) {
			s, err := server.nodeController.ControlTransport(t.Context(), 1)
			if err != nil {
				t.Fatal(err)
			}
			if s.ReverseConnected && s.ActiveGeneration == 2 {
				h, err := server.nodeController.Health(t.Context(), nodecontroller.Request{NodeID: 1})
				if err != nil || !h.Connected || proxy.accepted.Load() == 0 {
					t.Fatal("enrolled tunnel failed authenticated health check", err)
				}
				if conn, err := net.DialTimeout("tcp", serviceAddr, time.Second); err == nil {
					conn.Close()
					t.Fatal("inbound socket open")
				}
				return
			}
			time.Sleep(100 * time.Millisecond)
		}
		t.Fatal("enrolled node never connected", read(agent.log))
	})
}
