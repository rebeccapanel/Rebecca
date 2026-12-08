package nodecontroller

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/rebeccapanel/rebecca/internal/app/nodeclient"
	"github.com/rebeccapanel/rebecca/internal/controltransport"
	nodev1 "github.com/rebeccapanel/rebecca/internal/proto/node/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// ConnectionDiagnostic reports a point-in-time check of the saved active route.
// Codes are safe for the API and UI. Raw transport and RPC errors stay private.
type ConnectionDiagnostic struct {
	ActiveDirection  string `json:"active_direction"`
	ActiveGeneration uint64 `json:"active_generation"`
	Status           string `json:"status"`
	Stage            string `json:"stage"`
	Code             string `json:"code"`
	DurationMS       int64  `json:"duration_ms"`
	RuntimeRunning   *bool  `json:"runtime_running,omitempty"`
}

func (c Controller) DiagnoseConnection(ctx context.Context, nodeID int64) (ConnectionDiagnostic, error) {
	start := time.Now()
	node, err := c.repo.Node(ctx, nodeID)
	if err != nil {
		if err.Error() == "node not found" {
			return ConnectionDiagnostic{}, ErrTransportNotFound
		}
		return ConnectionDiagnostic{}, err
	}
	transport, err := loadTransport(ctx, c.repo.db, nodeID)
	if err != nil {
		return ConnectionDiagnostic{}, err
	}
	result := ConnectionDiagnostic{
		ActiveDirection:  transport.ActiveDirection,
		ActiveGeneration: transport.ActiveGeneration,
	}
	finish := func(outcome, stage, code string) (ConnectionDiagnostic, error) {
		result.Status, result.Stage, result.Code = outcome, stage, code
		result.DurationMS = time.Since(start).Milliseconds()
		return result, nil
	}
	if node.Status == "disabled" || node.Status == "limited" {
		return finish("skipped", "configuration", "node_inactive")
	}

	var client *nodeclient.Client
	if transport.ActiveDirection == controltransport.Reverse {
		if transport.IdentityRevoked {
			return finish("failed", "reverse_session", "identity_revoked")
		}
		if !c.ReverseControlAvailable() {
			return finish("failed", "reverse_session", "listener_unavailable")
		}
		client = c.control.hub.client(nodeID, transport.ActiveGeneration)
		if client == nil {
			return finish("waiting", "reverse_session", "waiting_for_node")
		}
	} else {
		if strings.TrimSpace(node.Address) == "" {
			return finish("failed", "configuration", "address_missing")
		}
		material, err := transportTLSMaterial(ctx, c.repo, node)
		if err != nil {
			return finish("failed", "tls", "tls_configuration")
		}
		// A separate client checks the current settings without replacing the
		// live connection or affecting its health counters or queued operations.
		client, err = openDirectConnection(ctx, node, material, false)
		if err != nil {
			var rejected *controltransport.ProxyAuthenticationError
			if errors.As(err, &rejected) {
				return finish("failed", "proxy", "proxy_authentication")
			}
			var failure *directConnectionError
			if errors.As(err, &failure) {
				return finish("failed", failure.stage, failure.code)
			}
			return finish("failed", "transport", "connect_failed")
		}
		defer client.Close()
	}

	healthCtx, cancel := withNodeDialAttemptTimeout(ctx)
	defer cancel()
	health, err := client.Control().Health(healthCtx, &nodev1.HealthRequest{})
	if err != nil {
		if status.Code(err) == codes.DeadlineExceeded {
			return finish("failed", "health", "health_timeout")
		}
		return finish("failed", "health", "health_failed")
	}
	if runtime := health.GetRuntime(); runtime != nil {
		running := runtime.GetStarted()
		result.RuntimeRunning = &running
	}
	return finish("ok", "health", "ok")
}
