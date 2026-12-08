//go:build cgo

package api

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	adminapp "github.com/rebeccapanel/rebecca/internal/app/admin"
	"github.com/rebeccapanel/rebecca/internal/app/nodecontroller"
	"github.com/rebeccapanel/rebecca/internal/controltransport"
)

// Opt in with an SSH configuration pointing rebecca-install-test to a disposable,
// root-accessible amd64 systemd VM. This test installs packages and a node there.
func TestNodeQuickInstallSystemdVM(t *testing.T) {
	sshConfig := os.Getenv("REBECCA_E2E_INSTALL_SSH_CONFIG")
	if sshConfig == "" {
		t.Skip("requires a disposable systemd VM")
	}
	binary := os.Getenv("REBECCA_E2E_NODE")
	dir := t.TempDir()
	if err := os.Symlink(binary, filepath.Join(dir, "rebecca-node-linux-amd64")); err != nil {
		t.Fatal(err)
	}
	endpoint := unusedControlEndpoint(t)
	cert, key := controlTestCertificate(t, dir, "127.0.0.1")
	s, err := New(Config{NodeInstallArtifactDir: dir, Database: "sqlite:///" + filepath.Join(dir, "vm.db"), CertificateBase: dir, ExternalAppsBase: dir,
		ControlTransport: nodecontroller.ControlConfig{Listen: endpoint, Endpoint: endpoint, CertificateFile: cert, KeyFile: key, StateKey: base64.StdEncoding.EncodeToString(make([]byte, 32))}})
	if err != nil {
		t.Fatal(err)
	}
	defer s.db.Close()
	defer s.nodeController.CloseControlTransport()
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() { defer close(done); s.nodeController.RunControlTransport(ctx) }()
	defer func() { cancel(); <-done }()
	const id = 47019
	if _, err := s.db.Exec(`INSERT INTO nodes(id,name,address,port,api_port,status) VALUES(?,'vm','127.0.0.1',62050,62051,'connecting')`, id); err != nil {
		t.Fatal(err)
	}
	proxy := newControlTestProxy(t, "http", endpoint, endpoint, "fixture", nil)
	secret := "fixture"
	if err = s.nodeController.SetControlTransport(ctx, id, nodecontroller.TransportUpdate{Direction: controltransport.Reverse, Proxy: &controltransport.Proxy{Type: "http", Host: "127.0.0.1", Port: proxy.port, Username: "profile"}, Password: &secret}); err != nil {
		t.Fatal(err)
	}
	insertMasterAPIAdmin(t, s.db, 1, "vm-admin", "fixture", adminapp.RoleFullAccess, adminapp.StatusActive)
	admin := adminBearerToken(t, s, "vm-admin", "fixture")
	issue := func() string {
		rec := adminJSONRequest(t, s, "POST", "/api/node/47019/transport/install-token", admin, `{"generation":1}`)
		var ticket nodecontroller.InstallTicket
		if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &ticket) != nil {
			t.Fatal("could not issue ticket", rec.Code)
		}
		return ticket.Token
	}
	handler := s.Handler()
	var finalAttempts atomic.Int32
	web := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/finish") && finalAttempts.Add(1) == 1 {
			w.WriteHeader(503)
			return
		}
		handler.ServeHTTP(w, r)
	}))
	defer web.Close()
	ssh := func(stdin string, command string, args ...string) (string, error) {
		args = append([]string{"-F", sshConfig, "-o", "BatchMode=yes", "-o", "LogLevel=ERROR", "-o", "ExitOnForwardFailure=yes"}, args...)
		args = append(args, "rebecca-install-test", command)
		cmd := exec.CommandContext(t.Context(), "ssh", args...)
		cmd.Stdin = strings.NewReader(stdin)
		out, err := cmd.CombinedOutput()
		return string(out), err
	}
	tmp, err := ssh("", "mktemp -d /tmp/rebecca-install-test.XXXXXXXX")
	tmp = strings.TrimSpace(tmp)
	if err != nil || !strings.HasPrefix(tmp, "/tmp/rebecca-install-test.") || strings.ContainsAny(tmp, " \t\r\n'") {
		t.Fatal("VM fixture unavailable", tmp, err)
	}
	ca := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: web.Certificate().Raw})
	if out, err := ssh(string(ca), "cat >"+tmp+"/trust && cat /etc/ssl/certs/ca-certificates.crt >>"+tmp+"/trust"); err != nil {
		t.Fatal(out, err)
	}
	webAddress := web.Listener.Addr().String()
	proxyAddress := fmt.Sprintf("127.0.0.1:%d", proxy.port)
	// Keep both forwards live while waiting for the real service to reconnect.
	sock := filepath.Join(dir, "ssh")
	args := []string{"-F", sshConfig, "-o", "BatchMode=yes", "-o", "LogLevel=ERROR", "-o", "ExitOnForwardFailure=yes", "-E", filepath.Join(dir, "ssh.log"), "-M", "-S", sock, "-fNT", "-R", webAddress + ":" + webAddress, "-R", proxyAddress + ":" + proxyAddress, "rebecca-install-test"}
	if out, err := exec.Command("ssh", args...).CombinedOutput(); err != nil {
		t.Fatal(string(out), err)
	}
	defer exec.Command("ssh", "-F", sshConfig, "-S", sock, "-O", "exit", "rebecca-install-test").Run()
	command := "export CURL_CA_BUNDLE=" + tmp + "/trust; curl -qfsS --proto '=https' " + web.URL + "/api/node-install/installer.sh -o " + tmp + "/installer && bash " + tmp + "/installer quick-install " + web.URL + "/api 47019"
	if out, err := ssh(issue()+"\n", command); err == nil || finalAttempts.Load() != 1 {
		t.Fatalf("expected interruption at enrollment: %v %s", err, out)
	}
	identity := func() string {
		out, err := ssh("", "sha256sum /var/lib/rebecca-node-47019/control-tunnel-identity.pem")
		if err != nil {
			t.Fatal(out, err)
		}
		return out
	}
	before := identity()
	if out, err := ssh(issue()+"\n", command); err != nil {
		t.Fatal(out, err)
	}
	if before != identity() {
		t.Fatal("retry replaced the reverse identity")
	}
	const service = "rebecca-node-47019.service"
	if out, err := ssh("", "systemctl is-active "+service+" && systemctl is-enabled "+service+" && test \"$(stat -c %a /var/lib/rebecca-node-47019/control-bootstrap.json)\" = 600 && ! ss -ltnH 'sport = :62050' | grep -q ."); err != nil {
		t.Fatal(out, err)
	}
	for deadline := time.Now().Add(60 * time.Second); time.Now().Before(deadline); time.Sleep(time.Second) {
		settings, err := s.nodeController.ControlTransport(ctx, id)
		if err == nil && settings.ReverseConnected && proxy.accepted.Load() > 0 {
			h, err := s.nodeController.Health(ctx, nodecontroller.Request{NodeID: id})
			if err == nil && h.Connected {
				return
			}
		}
	}
	logs, _ := ssh("", "journalctl -u "+service+" -n 20 --no-pager")
	t.Fatal("VM failed to connect", logs)
}
