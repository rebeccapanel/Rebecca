//go:build cgo

package api

import (
	"context"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"net"
	"net/http"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	adminapp "github.com/rebeccapanel/rebecca/internal/app/admin"
	nodeapp "github.com/rebeccapanel/rebecca/internal/app/node"
	"github.com/rebeccapanel/rebecca/internal/app/nodecontroller"
	"github.com/rebeccapanel/rebecca/internal/controltransport"
	nodev1 "github.com/rebeccapanel/rebecca/internal/proto/node/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/status"
)

type diagnosticNode struct {
	nodev1.UnimplementedNodeControlServiceServer
	helloCode  atomic.Uint32
	healthCode atomic.Uint32
}

const diagnosticPrivateError = "private node endpoint and credentials"

func (n *diagnosticNode) Hello(context.Context, *nodev1.HelloRequest) (*nodev1.HelloResponse, error) {
	if code := codes.Code(n.helloCode.Load()); code != codes.OK {
		return nil, status.Error(code, diagnosticPrivateError)
	}
	return &nodev1.HelloResponse{}, nil
}

func (n *diagnosticNode) Health(_ context.Context, req *nodev1.HealthRequest) (*nodev1.HealthResponse, error) {
	if req.GetIncludeMetrics() {
		return nil, status.Error(codes.InvalidArgument, "diagnostics must omit metrics")
	}
	if code := codes.Code(n.healthCode.Load()); code != codes.OK {
		return nil, status.Error(code, diagnosticPrivateError)
	}
	return &nodev1.HealthResponse{Runtime: &nodev1.RuntimeState{Started: false}}, nil
}

func TestNodeConnectionDiagnostics(t *testing.T) {
	dir := t.TempDir()
	certFile, keyFile := controlTestCertificate(t, dir, "127.0.0.1")
	endpoint := unusedControlEndpoint(t)
	server, err := New(Config{Database: "sqlite:///" + filepath.Join(dir, "diagnostics.db"),
		CertificateBase: dir, ExternalAppsBase: dir, JWTAccessTokenExpireMinutes: 60,
		ControlTransport: nodecontroller.ControlConfig{Listen: endpoint, Endpoint: endpoint,
			CertificateFile: certFile, KeyFile: keyFile, StateKey: base64.StdEncoding.EncodeToString(make([]byte, 32))}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { server.nodeController.CloseControlTransport(); server.db.Close() })
	insertMasterAPIAdmin(t, server.db, 1, "diagnostics-admin", "test-pass", adminapp.RoleFullAccess, adminapp.StatusActive)
	insertMasterAPIAdmin(t, server.db, 2, "diagnostics-standard", "test-pass", adminapp.RoleStandard, adminapp.StatusActive)
	admin := adminBearerToken(t, server, "diagnostics-admin", "test-pass")
	standard := adminBearerToken(t, server, "diagnostics-standard", "test-pass")
	const path = "/api/node/1/transport/diagnostics"
	request := func(method, path, token string, want int) string {
		t.Helper()
		rec := adminJSONRequest(t, server, method, path, token, "")
		if rec.Code != want {
			t.Fatalf("%s %s: got HTTP %d, want %d: %s", method, path, rec.Code, want, rec.Body)
		}
		if want == http.StatusOK && rec.Header().Get("Cache-Control") != "no-store" {
			t.Fatal("diagnostic response may be cached")
		}
		return rec.Body.String()
	}
	request(http.MethodPost, path, "", http.StatusUnauthorized)
	request(http.MethodPost, path, standard, http.StatusForbidden)
	request(http.MethodGet, path, admin, http.StatusMethodNotAllowed)
	request(http.MethodPost, path, admin, http.StatusNotFound)

	certPEM, keyPEM, err := nodeapp.GenerateCertificate("diagnostics-node")
	if err != nil {
		t.Fatal(err)
	}
	cert, err := tls.X509KeyPair([]byte(certPEM), []byte(keyPEM))
	if err != nil {
		t.Fatal(err)
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	stub := &diagnosticNode{}
	grpcServer := grpc.NewServer(grpc.Creds(credentials.NewTLS(&tls.Config{
		Certificates: []tls.Certificate{cert}, ClientAuth: tls.RequireAnyClientCert, MinVersion: tls.VersionTLS12,
	})))
	nodev1.RegisterNodeControlServiceServer(grpcServer, stub)
	go func() { _ = grpcServer.Serve(listener) }()
	t.Cleanup(grpcServer.Stop)
	execSQL := func(query string, args ...any) {
		t.Helper()
		if _, err := server.db.Exec(query, args...); err != nil {
			t.Fatal(err)
		}
	}
	execSQL(`INSERT INTO nodes(id,name,address,port,api_port,status,certificate,certificate_key)
		VALUES(1,'diagnostic','127.0.0.1',?,0,'error',?,?)`, listener.Addr().(*net.TCPAddr).Port, certPEM, keyPEM)
	execSQL(`INSERT INTO node_control_transports(node_id,desired_direction,desired_generation,active_direction,active_generation,profile)
		VALUES(1,?,2,?,1,'{}')`, controltransport.Reverse, controltransport.Direct)
	check := func(code, resultStatus, stage, direction string, gen uint64) nodecontroller.ConnectionDiagnostic {
		t.Helper()
		body := request(http.MethodPost, path, admin, http.StatusOK)
		if strings.Contains(body, diagnosticPrivateError) || strings.Contains(body, "127.0.0.1") || strings.Contains(body, "PRIVATE KEY") {
			t.Fatalf("diagnostic exposed private data: %s", body)
		}
		var result nodecontroller.ConnectionDiagnostic
		if err := json.Unmarshal([]byte(body), &result); err != nil || result.Code != code || result.Status != resultStatus ||
			result.Stage != stage || result.ActiveDirection != direction || result.ActiveGeneration != gen || result.DurationMS < 0 {
			t.Fatalf("unexpected result %s (%v)", body, err)
		}
		return result
	}
	result := check("ok", "ok", "health", controltransport.Direct, 1)
	if result.RuntimeRunning == nil || *result.RuntimeRunning {
		t.Fatal("stopped runtime was not reported")
	}
	stub.helloCode.Store(uint32(codes.PermissionDenied))
	check("hello_failed", "failed", "handshake", controltransport.Direct, 1)
	stub.helloCode.Store(0)
	stub.healthCode.Store(uint32(codes.Unavailable))
	check("health_failed", "failed", "health", controltransport.Direct, 1)
	stub.healthCode.Store(uint32(codes.DeadlineExceeded))
	check("health_timeout", "failed", "health", controltransport.Direct, 1)
	stub.healthCode.Store(0)
	for _, kind := range []string{"http", "socks5"} {
		proxy := newControlTestProxy(t, kind, listener.Addr().String(), listener.Addr().String(), "fixture-password", nil)
		execSQL(`UPDATE nodes SET proxy_enabled=1,proxy_type=?,proxy_host='127.0.0.1',proxy_port=?,proxy_username='profile' WHERE id=1`, kind, proxy.port)
		check("proxy_authentication", "failed", "proxy", controltransport.Direct, 1)
		if proxy.denied.Load() == 0 {
			t.Fatalf("%s proxy did not receive authentication", kind)
		}
	}
	execSQL(`UPDATE nodes SET proxy_enabled=0,certificate='invalid' WHERE id=1`)
	check("tls_configuration", "failed", "tls", controltransport.Direct, 1)
	execSQL(`UPDATE nodes SET address='' WHERE id=1`)
	check("address_missing", "failed", "configuration", controltransport.Direct, 1)
	assertDBInt64(t, server.db, `SELECT COUNT(*) FROM nodes WHERE id=1 AND status='error'`, 1)
	assertDBInt64(t, server.db, `SELECT COUNT(*) FROM node_operations`, 0)
	execSQL(`UPDATE node_control_transports SET active_direction=desired_direction,active_generation=desired_generation WHERE node_id=1`)
	check("waiting_for_node", "waiting", "reverse_session", controltransport.Reverse, 2)
	execSQL(`UPDATE node_control_transports SET identity_revoked=1 WHERE node_id=1`)
	check("identity_revoked", "failed", "reverse_session", controltransport.Reverse, 2)
	execSQL(`UPDATE nodes SET status='disabled' WHERE id=1`)
	check("node_inactive", "skipped", "configuration", controltransport.Reverse, 2)
}
