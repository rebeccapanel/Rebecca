package nodecontroller

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/tls"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"os"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/rebeccapanel/rebecca/internal/controltransport"
)

type ControlConfig struct {
	Listen, Endpoint, CertificateFile, KeyFile, TrustFile, StateKey string
}

type ControlManager struct {
	repo    Repository
	runtime atomic.Pointer[controlRuntime]
	mu      sync.Mutex
	ctx     context.Context
	cancel  context.CancelFunc
	stopped bool
}

type controlRuntime struct {
	hub                      *reverseHub
	bind, endpoint, trustPEM string
	sealer                   cipher.AEAD
}

type ControlListenerConfig struct {
	Bind, Endpoint, TrustPEM string
	Certificate              *tls.Certificate
	StateKey                 []byte
}

func ConfigureControlTransport(controller Controller, cfg ControlConfig) (Controller, error) {
	controller.control = &ControlManager{repo: controller.repo}
	if strings.TrimSpace(cfg.Listen) == "" {
		return controller, nil
	}
	cfg.Endpoint = strings.TrimSpace(cfg.Endpoint)
	if err := controltransport.ValidateEndpoint(cfg.Endpoint); err != nil {
		return controller, fmt.Errorf("REBECCA_CONTROL_ENDPOINT: %w", err)
	}
	key, err := DecodeControlStateKey(cfg.StateKey)
	if err != nil {
		return controller, err
	}
	pair, err := tls.LoadX509KeyPair(cfg.CertificateFile, cfg.KeyFile)
	if err != nil {
		return controller, fmt.Errorf("load control listener TLS: %w", err)
	}
	trustFile := cfg.TrustFile
	if trustFile == "" {
		trustFile = cfg.CertificateFile
	}
	trustPEM, err := os.ReadFile(trustFile)
	if err != nil {
		return controller, fmt.Errorf("load control listener trust material: %w", err)
	}
	host, _, _ := net.SplitHostPort(cfg.Endpoint)
	if err := controltransport.VerifyServerCertificate(&pair, host, string(trustPEM)); err != nil {
		return controller, fmt.Errorf("verify gateway control TLS identity: %w", err)
	}
	return controller, controller.ApplyControlListener(context.Background(), &ControlListenerConfig{
		Bind: strings.TrimSpace(cfg.Listen), Endpoint: cfg.Endpoint,
		Certificate: &pair, TrustPEM: string(trustPEM), StateKey: key,
	}, nil)
}

func DecodeControlStateKey(value string) ([]byte, error) {
	key, err := base64.StdEncoding.DecodeString(strings.TrimSpace(value))
	if err != nil || len(key) != 32 {
		return nil, errors.New("REBECCA_CONTROL_STATE_KEY must be a base64-encoded 32-byte key")
	}
	return key, nil
}

func controlSealer(key []byte) (cipher.AEAD, error) {
	if len(key) != 32 {
		return nil, errors.New("control state key must contain 32 bytes")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

// VerifyControlStateKey verifies saved passwords before a new cipher is installed.
func (c Controller) VerifyControlStateKey(ctx context.Context, key []byte) (bool, error) {
	rows, err := c.repo.db.QueryContext(ctx, `SELECT node_id, profile FROM node_control_transports`)
	if err != nil {
		return false, err
	}
	defer rows.Close()
	var sealer cipher.AEAD
	if key != nil {
		sealer, err = controlSealer(key)
		if err != nil {
			return false, err
		}
	}
	found := false
	for rows.Next() {
		var id int64
		var raw string
		if err := rows.Scan(&id, &raw); err != nil {
			return false, err
		}
		password, err := storedControlPassword(raw)
		if err != nil {
			return false, err
		}
		if password == "" {
			continue
		}
		found = true
		if sealer == nil {
			return true, nil
		}
		if _, err := unsealControlPassword(sealer, id, password); err != nil {
			return true, err
		}
	}
	return found, rows.Err()
}

// ApplyControlListener stages a new socket before committing settings. A failed
// bind or save leaves the previous listener and its sessions available.
func (c Controller) ApplyControlListener(ctx context.Context, cfg *ControlListenerConfig, save func() error) error {
	m := c.control
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.stopped || (m.ctx != nil && m.ctx.Err() != nil) {
		return context.Canceled
	}
	if save == nil {
		save = func() error { return nil }
	}
	current := m.runtime.Load()
	var next *controlRuntime
	var staged *reverseHub
	if cfg != nil {
		sealer, err := controlSealer(cfg.StateKey)
		if err != nil {
			return err
		}
		next = &controlRuntime{bind: cfg.Bind, endpoint: cfg.Endpoint, trustPEM: cfg.TrustPEM, sealer: sealer}
		if current != nil && current.bind == cfg.Bind && current.hub.listening.Load() {
			next.hub = current.hub
		} else {
			listener, err := (&net.ListenConfig{}).Listen(ctx, "tcp", cfg.Bind)
			if err != nil {
				return fmt.Errorf("listen for reverse node connections: %w", err)
			}
			staged = &reverseHub{
				listener: listener, repo: m.repo, sessions: make(map[sessionKey]*reverseSession),
			}
			next.hub = staged
		}
	}
	if err := save(); err != nil {
		if staged != nil {
			staged.close()
		}
		return err
	}
	if next != nil {
		next.hub.cert.Store(cfg.Certificate)
	}
	if staged != nil {
		staged.listening.Store(true)
		if m.ctx != nil {
			staged.run(m.ctx)
		}
	}
	m.runtime.Store(next)
	if current != nil && (next == nil || current.hub != next.hub) {
		current.hub.close()
	}
	return nil
}

// RefreshControlCertificate updates the next handshake without dropping sessions.
func (c Controller) RefreshControlCertificate(cert *tls.Certificate) {
	if hub := c.control.hub(); hub != nil {
		hub.cert.Store(cert)
	}
}

func (m *ControlManager) hub() *reverseHub {
	if active := m.runtime.Load(); active != nil && active.hub.listening.Load() {
		return active.hub
	}
	return nil
}

func (c Controller) ReverseControlAvailable() bool {
	if c.control == nil {
		return false
	}
	hub := c.control.hub()
	if hub == nil {
		return false
	}
	cert := hub.cert.Load()
	return cert != nil && controltransport.CertificateCurrent(cert.Leaf)
}

func (c Controller) ControlInitialized() bool {
	return c.control != nil
}

func (c Controller) ControlListenerBound() bool {
	return c.control != nil && c.control.hub() != nil
}

func (c Controller) RunControlTransport(ctx context.Context) {
	m := c.control
	if m == nil {
		return
	}
	m.mu.Lock()
	if m.ctx != nil || m.stopped {
		m.mu.Unlock()
		return
	}
	m.ctx, m.cancel = context.WithCancel(ctx)
	if hub := m.hub(); hub != nil {
		hub.run(m.ctx)
	}
	m.mu.Unlock()
	defer c.CloseControlTransport()
	c.reconcileControlLoop(m.ctx)
}

func (c Controller) CloseControlTransport() {
	if c.control == nil {
		return
	}
	m := c.control
	m.mu.Lock()
	defer m.mu.Unlock()
	m.stopped = true
	if m.cancel != nil {
		m.cancel()
	}
	if current := m.runtime.Swap(nil); current != nil {
		current.hub.close()
	}
}
