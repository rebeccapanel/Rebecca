package nodecontroller

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"strings"
	"time"

	nodeapp "github.com/rebeccapanel/rebecca/internal/app/node"
	"github.com/rebeccapanel/rebecca/internal/app/nodeclient"
	"github.com/rebeccapanel/rebecca/internal/controltransport"
	nodev1 "github.com/rebeccapanel/rebecca/internal/proto/node/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/connectivity"
	"google.golang.org/grpc/status"
)

var errDirectConnectionChanged = status.Error(codes.Unavailable, "node connection settings changed during dial")

type directConnectionError struct {
	stage string
	code  string
	err   error
}

func (e *directConnectionError) Error() string { return e.err.Error() }
func (e *directConnectionError) Unwrap() error { return e.err }

// CheckForwardProxy uses a disposable authenticated connection without touching the live client.
func (c Controller) CheckForwardProxy(ctx context.Context, nodeID int64, edit nodeapp.NodeModify, proxy controltransport.Proxy) error {
	active, err := loadTransport(ctx, c.repo.db, nodeID)
	if err != nil || active.ActiveDirection != controltransport.Direct {
		return err
	}
	node, err := c.repo.Node(ctx, nodeID)
	if err != nil {
		return err
	}
	material, err := transportTLSMaterial(ctx, c.repo, node)
	if err != nil {
		return err
	}
	if edit.Address != nil {
		node.Address = strings.TrimSpace(*edit.Address)
	}
	if edit.Port != nil {
		node.Port = int(*edit.Port)
	}
	if edit.ControlPort != nil {
		node.Port = int(*edit.ControlPort)
	}
	if edit.APIPort != nil {
		node.APIPort = int(*edit.APIPort)
	}
	node.Proxy, node.ProxyConfigured = NodeProxy(proxy), proxy.Type != ""
	probeCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	client, err := openDirectConnection(probeCtx, node, material, false)
	if err == nil {
		_ = client.Close()
		return nil
	}
	var rejected *controltransport.ProxyAuthenticationError
	if errors.As(err, &rejected) {
		return status.Error(codes.FailedPrecondition, rejected.Error()+". Current proxy settings were kept.")
	}
	return status.Error(codes.FailedPrecondition, "Could not verify the node connection with the new proxy settings. Current settings were kept.")
}

type directClientKey struct {
	address          string
	port, apiPort    int
	generation       uint64
	certificate, key [sha256.Size]byte
	proxy            string
	proxyConfigured  bool
}

type cachedNodeClient struct {
	key    directClientKey
	client *nodeclient.Client
}

func directKey(node NodeRow, material nodeclient.PEMTLSConfig) directClientKey {
	return directClientKey{
		address: strings.TrimSpace(node.Address), port: node.Port, apiPort: node.APIPort,
		generation: node.TransportGeneration, proxy: node.Proxy.cacheKey(), proxyConfigured: node.ProxyConfigured,
		certificate: sha256.Sum256([]byte(material.ClientCertPEM)),
		key:         sha256.Sum256([]byte(material.ClientKeyPEM)),
	}
}

// Candidates are disposable and skip Hello, which requires an active route.
func (c Controller) dialDirect(ctx context.Context, node NodeRow, candidate bool) (*nodeclient.Client, error) {
	if strings.TrimSpace(node.Address) == "" {
		return nil, fmt.Errorf("node has no direct management address")
	}
	material, err := transportTLSMaterial(ctx, c.repo, node)
	if err != nil {
		return nil, err
	}
	if candidate || c.nodeClients == nil {
		return openDirectConnection(ctx, node, material, candidate)
	}
	key := directKey(node, material)
	if client := c.cachedDirectClient(node.ID, key); client != nil {
		if client.HandshakeDue(nodeHandshakeRefreshInterval) {
			refreshNodeHandshake(ctx, client)
		}
		return client, nil
	}
	unlock, err := lockNodeSlot(ctx, c.directDialLocks, node.ID)
	if err != nil {
		return nil, err
	}
	defer unlock()
	// Recheck after waiting. A dial using a stale snapshot must never close a
	// newer connection or publish an obsolete one.
	if err := c.verifyDirectSettings(ctx, node.ID, key); err != nil {
		return nil, err
	}
	if client := c.cachedDirectClient(node.ID, key); client != nil {
		return client, nil
	}
	if value, ok := c.nodeClients.LoadAndDelete(node.ID); ok {
		_ = value.(cachedNodeClient).client.Close()
	}
	client, err := openDirectConnection(ctx, node, material, false)
	if ctx.Err() == nil {
		if currentErr := c.verifyDirectSettings(ctx, node.ID, key); currentErr != nil {
			_ = client.Close()
			return nil, currentErr
		}
	}
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		_ = client.Close()
		return nil, err
	}
	c.nodeClients.Store(node.ID, cachedNodeClient{key: key, client: client})
	return client, nil
}

func (c Controller) cachedDirectClient(nodeID int64, key directClientKey) *nodeclient.Client {
	if value, ok := c.nodeClients.Load(nodeID); ok {
		cached := value.(cachedNodeClient)
		state := cached.client.State()
		if cached.key == key && state != connectivity.TransientFailure && state != connectivity.Shutdown {
			return cached.client
		}
	}
	return nil
}

func (c Controller) verifyDirectSettings(ctx context.Context, nodeID int64, key directClientKey) error {
	current, err := c.repo.Node(ctx, nodeID)
	if err != nil {
		return err
	}
	if current.Status == "disabled" || current.Status == "limited" {
		return errDirectConnectionChanged
	}
	if c.control != nil {
		active, err := loadTransport(ctx, c.repo.db, nodeID)
		if err != nil {
			return err
		}
		if active.ActiveDirection != controltransport.Direct || active.ActiveGeneration != key.generation {
			return errDirectConnectionChanged
		}
		current.TransportGeneration = active.ActiveGeneration
	}
	material, err := transportTLSMaterial(ctx, c.repo, current)
	if err != nil {
		return err
	}
	if directKey(current, material) != key {
		return errDirectConnectionChanged
	}
	return nil
}

func openDirectConnection(ctx context.Context, node NodeRow, material nodeclient.PEMTLSConfig, candidate bool) (*nodeclient.Client, error) {
	if node.ProxyConfigured && !node.Proxy.enabled() {
		return nil, &directConnectionError{"proxy", "proxy_configuration", errors.New("node proxy is enabled but its type is missing")}
	}
	if err := controltransport.Proxy(node.Proxy).Validate(); err != nil {
		return nil, &directConnectionError{"proxy", "proxy_configuration", err}
	}
	tlsConfig, err := nodeclient.LoadClientTLSFromPEM(material)
	if err != nil {
		return nil, &directConnectionError{"tls", "tls_configuration", err}
	}
	addresses := NodeGRPCAddressCandidates(node.Address, node.Port, node.APIPort)
	dialOptions := []grpc.DialOption{grpc.WithBlock(), grpc.WithNoProxy(), grpc.WithReturnConnectionError()}
	if node.Proxy.enabled() {
		dialOptions = append(dialOptions, grpc.WithContextDialer(node.Proxy.dialer()), grpc.FailOnNonTempDialError(true))
	}
	dialErrors := make([]string, 0, len(addresses))
	stage, code := "transport", "connect_failed"
	for _, address := range addresses {
		attemptCtx, cancel := withNodeDialAttemptTimeout(ctx)
		// Pass the original hostname to CONNECT or SOCKS5 so the proxy can resolve it.
		client, err := nodeclient.Dial(attemptCtx, "passthrough:///"+address, tlsConfig, dialOptions...)
		cancel()
		var rejected *controltransport.ProxyAuthenticationError
		if errors.As(err, &rejected) {
			return nil, rejected
		}
		if err == nil && !candidate {
			// A slow TLS handshake must not use up the first RPC's deadline.
			helloCtx, helloCancel := withNodeDialAttemptTimeout(ctx)
			hello, helloErr := client.Control().Hello(helloCtx, &nodev1.HelloRequest{MasterId: "rebecca-master"})
			helloCancel()
			if helloErr != nil {
				_ = client.Close()
				err = helloErr
				stage, code = "handshake", "hello_failed"
			} else {
				client.SetHandshake(hello.GetNodeVersion(), hello.GetRuntime().GetCapabilities())
			}
		}
		if err == nil {
			return client, nil
		}
		dialErrors = append(dialErrors, address+": "+err.Error())
	}
	return nil, &directConnectionError{stage, code, fmt.Errorf("node gRPC dial failed: %s", strings.Join(dialErrors, "; "))}
}
