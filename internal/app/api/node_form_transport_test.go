//go:build cgo

package api

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	adminapp "github.com/rebeccapanel/rebecca/internal/app/admin"
	"github.com/rebeccapanel/rebecca/internal/app/nodecontroller"
	"github.com/rebeccapanel/rebecca/internal/controltransport"
)

func TestNodeFormTransportSave(t *testing.T) {
	dir := t.TempDir()
	cert, key := controlTestCertificate(t, dir, "127.0.0.1")
	endpoint := unusedControlEndpoint(t)
	server, err := New(Config{
		Database: "sqlite:///" + filepath.Join(dir, "panel.db"), CertificateBase: dir, ExternalAppsBase: dir,
		ControlTransport: nodecontroller.ControlConfig{
			Listen: endpoint, Endpoint: endpoint, CertificateFile: cert, KeyFile: key,
			StateKey: base64.StdEncoding.EncodeToString(make([]byte, 32)),
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { server.nodeController.CloseControlTransport(); server.db.Close() })
	insertMasterAPIAdmin(t, server.db, 1, "form-admin", "fixture", adminapp.RoleFullAccess, adminapp.StatusActive)
	token := adminBearerToken(t, server, "form-admin", "fixture")
	request := func(method, path, body string, want int) []byte {
		t.Helper()
		rec := adminJSONRequest(t, server, method, path, token, body)
		if rec.Code != want {
			t.Fatalf("%s %s: got HTTP %d, want %d: %s", method, path, rec.Code, want, rec.Body.String())
		}
		return rec.Body.Bytes()
	}

	request("POST", "/api/node", `{"name":"invalid","transport":{"direction":"node_to_master","generation":0,
		"reverse_proxy":{"type":"http","host":"proxy.example","port":0}}}`, 400)
	assertDBInt64(t, server.db, `SELECT COUNT(*) FROM nodes`, 0)
	result := request("POST", "/api/node", `{"name":"reverse","transport":{"direction":"node_to_master","generation":0,
		"reverse_proxy":{"type":"socks5","host":"proxy.example","port":1080,"username":"agent"},
		"reverse_proxy_password":"fixture"}}`, 200)
	var node struct {
		ID      int64  `json:"id"`
		Address string `json:"address"`
		Port    int    `json:"port"`
	}
	if err := json.Unmarshal(result, &node); err != nil || node.ID == 0 || node.Address != "" || node.Port != 62050 {
		t.Fatalf("unexpected addressless node: %+v (%v)", node, err)
	}
	path := fmt.Sprintf("/api/node/%d", node.ID)
	request("PUT", path, `{"name":"stale","transport":{"direction":"master_to_node","generation":0},"address":"node.example"}`, 409)
	assertDBInt64(t, server.db, `SELECT COUNT(*) FROM nodes WHERE name='reverse' AND address=''`, 1)
	request("PUT", path, `{"transport":{"direction":"master_to_node","generation":1}}`, 400)
	request("PUT", path, `{"address":"node.example","proxy_enabled":true,"proxy_type":"http","proxy_host":"other.example",
		"proxy_port":3128,"transport":{"direction":"master_to_node","generation":1}}`, 200)
	settings, err := server.nodeController.ControlTransport(t.Context(), node.ID)
	if err != nil || settings.Direction != controltransport.Direct || settings.Proxy.Type != "socks5" || !settings.HasPassword {
		t.Fatalf("reverse profile was not retained: %+v (%v)", settings, err)
	}
}

func TestNodeQuickInstallDirectWithoutReverseListener(t *testing.T) {
	dir := t.TempDir()
	server, err := New(Config{
		Database: "sqlite:///" + filepath.Join(dir, "panel.db"), CertificateBase: dir, ExternalAppsBase: dir,
		NodeInstallArtifactDir: dir,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { server.db.Close() })
	insertMasterAPIAdmin(t, server.db, 1, "direct-admin", "fixture", adminapp.RoleFullAccess, adminapp.StatusActive)
	admin := adminBearerToken(t, server, "direct-admin", "fixture")
	if err := os.WriteFile(filepath.Join(dir, "rebecca-node-linux-amd64"), []byte("node-artifact"), 0600); err != nil {
		t.Fatal(err)
	}
	created := adminJSONRequest(t, server, "POST", "/api/node", admin,
		`{"name":"direct","address":"node.example","transport":{"direction":"master_to_node","generation":0}}`)
	if created.Code != 200 {
		t.Fatalf("create direct node: %d %s", created.Code, created.Body.String())
	}
	var node struct{ ID int64 }
	if err := json.Unmarshal(created.Body.Bytes(), &node); err != nil || node.ID == 0 {
		t.Fatal("invalid node ID", err)
	}
	issue := fmt.Sprintf("/api/node/%d/transport/install-token", node.ID)
	root := fmt.Sprintf("/api/node-install/%d/", node.ID)
	ticketBody := `{"generation":1}`
	issued := adminJSONRequest(t, server, "POST", issue, admin, ticketBody)
	var ticket nodecontroller.InstallTicket
	if err := json.Unmarshal(issued.Body.Bytes(), &ticket); issued.Code != 200 || err != nil || len(ticket.Token) != 43 {
		t.Fatalf("issue direct install ticket: %d (%v)", issued.Code, err)
	}
	bearer := "Bearer " + ticket.Token
	prepared := adminJSONRequest(t, server, "POST", root+"prepare", bearer, "")
	var plan nodecontroller.InstallPlan
	if err := json.Unmarshal(prepared.Body.Bytes(), &plan); prepared.Code != 200 || err != nil {
		t.Fatalf("prepare direct install: %d (%v)", prepared.Code, err)
	}
	var profile struct{ Direction string }
	if err := json.Unmarshal(plan.Profile, &profile); err != nil || profile.Direction != controltransport.Direct {
		t.Fatalf("plan direction: %s (%v)", profile.Direction, err)
	}
	certFile, keyFile := controlTestCertificate(t, dir, "rebecca-direct")
	cert, err := os.ReadFile(certFile)
	if err != nil {
		t.Fatal(err)
	}
	key, err := os.ReadFile(keyFile)
	if err != nil {
		t.Fatal(err)
	}
	identity := nodecontroller.InstallIdentity{Certificate: string(cert), Key: string(key), Port: plan.Port, APIPort: plan.APIPort}
	identity.Reverse = "unexpected"
	if got := adminJSONRequest(t, server, "POST", root+"finish", bearer, jsonBody(t, identity)); got.Code != 400 {
		t.Fatalf("accepted unexpected reverse identity: %d", got.Code)
	}
	identity.Reverse = ""
	body := jsonBody(t, identity)
	if got := adminJSONRequest(t, server, "POST", root+"finish", bearer, body); got.Code != 204 {
		t.Fatalf("finish direct install: %d %s", got.Code, got.Body.String())
	}
	if got := adminJSONRequest(t, server, "POST", root+"finish", bearer, body); got.Code != 403 {
		t.Fatalf("accepted a consumed direct ticket: %d", got.Code)
	}
	if got := adminJSONRequest(t, server, "POST", issue, admin, ticketBody); got.Code != 409 {
		t.Fatalf("issued a new ticket for an enrolled node: %d", got.Code)
	}
}
