package nodecontroller

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"database/sql"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/rebeccapanel/rebecca/internal/app/nodeclient"
	"github.com/rebeccapanel/rebecca/internal/controltransport"
	nodev1 "github.com/rebeccapanel/rebecca/internal/proto/node/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/connectivity"
	"google.golang.org/grpc/status"
)

var (
	ErrControlNotConfigured = errors.New("reverse control listener is not configured")
	ErrTransportConflict    = errors.New("control transport settings have changed")
	ErrTransportNotFound    = errors.New("node not found")
	ErrTransportActivating  = errors.New("activation is awaiting confirmation; restore the requested connection first")
)

type TransportSettings struct {
	Direction        string                 `json:"direction"`
	ActiveDirection  string                 `json:"active_direction"`
	Generation       uint64                 `json:"generation"`
	ActiveGeneration uint64                 `json:"active_generation"`
	Proxy            controltransport.Proxy `json:"reverse_proxy"`
	Activating       bool                   `json:"activating"`
	HasPassword      bool                   `json:"has_password"`
	IdentityRevoked  bool                   `json:"identity_revoked"`
	HasCertificate   bool                   `json:"has_certificate"`
	ReverseAvailable bool                   `json:"reverse_available"`
	ReverseConnected bool                   `json:"reverse_connected"`
	LastError        string                 `json:"last_error"`
	CanInstall       bool                   `json:"can_install"`
	Connected        bool                   `json:"connected"`
}

type TransportUpdate struct {
	Direction          string                  `json:"direction"`
	Generation         uint64                  `json:"generation"`
	Proxy              *controltransport.Proxy `json:"reverse_proxy"`
	Password           *string                 `json:"reverse_proxy_password"`
	NodeCertificatePEM string                  `json:"node_certificate_pem"`
}

type savedTransport struct {
	TransportSettings
	EncryptedPassword string
	Fingerprint       string
}

type controlProfile struct {
	Proxy    controltransport.Proxy `json:"proxy"`
	Password string                 `json:"encrypted_password,omitempty"`
}

type ControlManager struct {
	repo     Repository
	hub      *reverseHub
	endpoint string
	trustPEM string
	sealer   cipher.AEAD
}

type ControlConfig struct {
	Listen, Endpoint, CertificateFile, KeyFile, TrustFile, StateKey string
}

func ConfigureControlTransport(controller Controller, cfg ControlConfig) (Controller, error) {
	c := &ControlManager{repo: controller.repo}
	controller.control = c
	if strings.TrimSpace(cfg.Listen) == "" {
		return controller, nil
	}
	cfg.Endpoint = strings.TrimSpace(cfg.Endpoint)
	if err := controltransport.ValidateEndpoint(cfg.Endpoint); err != nil {
		return controller, fmt.Errorf("REBECCA_CONTROL_ENDPOINT: %w", err)
	}
	key, err := base64.StdEncoding.DecodeString(strings.TrimSpace(cfg.StateKey))
	if err != nil || len(key) != 32 {
		return controller, errors.New("REBECCA_CONTROL_STATE_KEY must be a base64-encoded 32-byte key")
	}
	cipherBlock, err := aes.NewCipher(key)
	if err != nil {
		return controller, err
	}
	c.sealer, err = cipher.NewGCM(cipherBlock)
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
	roots := x509.NewCertPool()
	if len(trustPEM) > 64<<10 || !roots.AppendCertsFromPEM(trustPEM) {
		return controller, errors.New("control listener trust file has no usable certificates")
	}
	intermediates := x509.NewCertPool()
	for _, der := range pair.Certificate[1:] {
		cert, err := x509.ParseCertificate(der)
		if err != nil {
			return controller, err
		}
		intermediates.AddCert(cert)
	}
	host, _, _ := net.SplitHostPort(cfg.Endpoint)
	if _, err := pair.Leaf.Verify(x509.VerifyOptions{DNSName: host, Roots: roots, Intermediates: intermediates}); err != nil {
		return controller, fmt.Errorf("verify gateway control TLS identity: %w", err)
	}
	listener, err := net.Listen("tcp", strings.TrimSpace(cfg.Listen))
	if err != nil {
		return controller, fmt.Errorf("listen for reverse node connections: %w", err)
	}
	c.endpoint, c.trustPEM = cfg.Endpoint, string(trustPEM)
	c.hub = &reverseHub{
		listener: listener, repo: c.repo, sessions: make(map[sessionKey]*reverseSession),
		tls: &tls.Config{Certificates: []tls.Certificate{pair}, ClientAuth: tls.RequireAnyClientCert,
			MinVersion: tls.VersionTLS13, NextProtos: []string{controltransport.ALPN}},
	}
	return controller, nil
}

func (c Controller) ReverseControlAvailable() bool {
	return c.control != nil && c.control.hub != nil
}

func (c Controller) RunControlTransport(ctx context.Context) {
	if c.control == nil || c.control.hub == nil {
		return
	}
	c.control.hub.run(ctx)
	c.reconcileControlLoop(ctx)
}

func (c Controller) CloseControlTransport() {
	if c.control != nil && c.control.hub != nil {
		_ = c.control.hub.listener.Close()
		c.control.hub.drop(0, 0)
	}
}

type controlStore interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}

func loadTransport(ctx context.Context, db controlStore, nodeID int64) (savedTransport, error) {
	var saved savedTransport
	var profile string
	var activating uint64
	err := db.QueryRowContext(ctx, `SELECT desired_direction, desired_generation, active_direction,
		active_generation, activating_generation, profile, COALESCE(certificate_fingerprint, ''), identity_revoked, last_error
		FROM node_control_transports WHERE node_id=?`, nodeID).Scan(
		&saved.Direction, &saved.Generation, &saved.ActiveDirection, &saved.ActiveGeneration,
		&activating, &profile, &saved.Fingerprint, &saved.IdentityRevoked, &saved.LastError)
	if errors.Is(err, sql.ErrNoRows) {
		saved.Direction = controltransport.Direct
		saved.ActiveDirection = controltransport.Direct
		return saved, nil
	}
	if err != nil {
		return savedTransport{}, err
	}
	saved.Activating = activating != 0 && activating == saved.Generation && saved.ActiveGeneration != saved.Generation
	var stored controlProfile
	if err := json.Unmarshal([]byte(profile), &stored); err != nil {
		return savedTransport{}, errors.New("invalid stored control profile")
	}
	saved.Proxy, saved.EncryptedPassword = stored.Proxy, stored.Password
	saved.Proxy.Password = ""
	saved.HasPassword, saved.HasCertificate = stored.Password != "", saved.Fingerprint != ""
	return saved, nil
}

func (c Controller) ControlTransport(ctx context.Context, nodeID int64) (TransportSettings, error) {
	if c.control == nil {
		return TransportSettings{}, ErrControlNotConfigured
	}
	node, err := c.repo.Node(ctx, nodeID)
	if err != nil {
		if err.Error() == "node not found" {
			return TransportSettings{}, ErrTransportNotFound
		}
		return TransportSettings{}, err
	}
	saved, err := loadTransport(ctx, c.repo.db, nodeID)
	if err != nil {
		return TransportSettings{}, err
	}
	saved.ReverseAvailable = c.ReverseControlAvailable()
	if saved.ReverseAvailable && !saved.IdentityRevoked && saved.ActiveDirection == controltransport.Reverse {
		saved.ReverseConnected = c.control.hub.client(nodeID, saved.ActiveGeneration) != nil
	}
	saved.Connected = saved.ReverseConnected || (saved.ActiveDirection == controltransport.Direct && node.Status == "connected")
	if saved.Direction == controltransport.Direct && node.Status == "error" && saved.LastError == "" {
		saved.LastError = node.Message
	}
	if (saved.Direction == controltransport.Direct || saved.ReverseAvailable) && saved.Generation != 0 {
		if err := c.repo.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM node_control_transports WHERE `+installable+`)`, nodeID).Scan(&saved.CanInstall); err != nil {
			return TransportSettings{}, err
		}
	}
	return saved.TransportSettings, nil
}

func (c Controller) SetControlTransport(ctx context.Context, nodeID int64, edit TransportUpdate) error {
	if c.control == nil || c.control.hub == nil {
		return ErrControlNotConfigured
	}
	unlock, err := c.lockNodeContext(ctx, nodeID)
	if err != nil {
		return err
	}
	defer unlock()
	node, err := c.repo.Node(ctx, nodeID)
	if err != nil {
		if err.Error() == "node not found" {
			return ErrTransportNotFound
		}
		return err
	}
	if edit.Direction == controltransport.Direct && strings.TrimSpace(node.Address) == "" {
		return status.Error(codes.InvalidArgument, "address is required for master-to-node")
	}
	return c.saveControlTransport(ctx, c.repo.db, nodeID, edit, false)
}

// LockNodeControl serializes a node form update with transport activation.
func (c Controller) LockNodeControl(ctx context.Context, nodeID int64) (func(), error) {
	return c.lockNodeContext(ctx, nodeID)
}

// SaveNodeControl writes the form's control settings using the node mutation's transaction.
func (c Controller) SaveNodeControl(ctx context.Context, tx *sql.Tx, nodeID int64, edit TransportUpdate, creating bool) error {
	return c.saveControlTransport(ctx, tx, nodeID, edit, creating)
}

func (c Controller) saveControlTransport(ctx context.Context, db controlStore, nodeID int64, edit TransportUpdate, creating bool) error {
	if c.control == nil || (edit.Direction == controltransport.Reverse && c.control.hub == nil) {
		return ErrControlNotConfigured
	}
	saved, err := loadTransport(ctx, db, nodeID)
	if err != nil {
		return err
	}
	if !c.ReverseControlAvailable() && (edit.Proxy != nil || edit.Password != nil || edit.NodeCertificatePEM != "" || saved.EncryptedPassword != "") {
		return ErrControlNotConfigured
	}
	if edit.Generation != saved.Generation {
		return ErrTransportConflict
	}
	if saved.Activating {
		return ErrTransportActivating
	}
	if saved.IdentityRevoked && edit.Direction == controltransport.Reverse && strings.TrimSpace(edit.NodeCertificatePEM) == "" {
		return status.Error(codes.InvalidArgument, "provide a new node certificate after revocation")
	}
	profile, fingerprint, err := c.control.validateUpdate(ctx, db, nodeID, saved, edit)
	if err != nil {
		return err
	}
	if saved.Generation == 0 {
		// Editing the unused reverse profile of a legacy direct node never requires a node upgrade.
		active := 0
		if edit.Direction == controltransport.Direct {
			active = 1
		}
		_, err := db.ExecContext(ctx, `INSERT INTO node_control_transports
			(node_id, desired_direction, desired_generation, active_direction, active_generation, profile, certificate_fingerprint, direct_install_pending)
			VALUES (?, ?, 1, ?, ?, ?, NULLIF(?, ''), ?)`, nodeID, edit.Direction, controltransport.Direct, active, profile, fingerprint, creating)
		if isNodeOperationUniqueConstraint(err) {
			return ErrTransportConflict
		}
		return err
	}
	activeGeneration := saved.ActiveGeneration
	if saved.Direction == controltransport.Direct && saved.ActiveDirection == controltransport.Direct &&
		saved.Generation == saved.ActiveGeneration && edit.Direction == controltransport.Direct {
		activeGeneration = saved.Generation + 1
	}
	res, err := db.ExecContext(ctx, `UPDATE node_control_transports SET
		desired_direction=?, desired_generation=?, profile=?, certificate_fingerprint=NULLIF(?, ''),
		active_generation=?, activating_generation=0, identity_revoked=?, last_error='',
		install_digest=NULL, install_expiry=0 WHERE node_id=? AND desired_generation=?`,
		edit.Direction, saved.Generation+1, profile, fingerprint, activeGeneration,
		saved.IdentityRevoked && fingerprint == "", nodeID, saved.Generation)
	if isNodeOperationUniqueConstraint(err) {
		return ErrTransportConflict
	}
	if err != nil {
		return err
	}
	if count, err := res.RowsAffected(); err != nil || count != 1 {
		if err != nil {
			return err
		}
		return ErrTransportConflict
	}
	return nil
}

func (c Controller) RevokeControlIdentity(ctx context.Context, nodeID int64) error {
	if c.control == nil || c.control.hub == nil {
		return ErrControlNotConfigured
	}
	unlock, err := c.lockNodeContext(ctx, nodeID)
	if err != nil {
		return err
	}
	defer unlock()
	saved, err := loadTransport(ctx, c.repo.db, nodeID)
	if err != nil {
		return err
	}
	if saved.Generation == 0 {
		return ErrTransportNotFound
	}
	tx, err := c.repo.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if saved.Fingerprint != "" {
		if _, err := tx.ExecContext(ctx, `INSERT INTO node_revoked_control_identities (certificate_fingerprint)
			VALUES (?)`, saved.Fingerprint); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `UPDATE node_control_transports SET
		certificate_fingerprint=NULL, identity_revoked=1, activating_generation=0,
		last_error='reverse identity revoked' WHERE node_id=?`, nodeID); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	c.control.hub.drop(nodeID, 0)
	return nil
}

func (c *ControlManager) validateUpdate(ctx context.Context, db controlStore, nodeID int64, saved savedTransport, edit TransportUpdate) (string, string, error) {
	if edit.Direction != controltransport.Direct && edit.Direction != controltransport.Reverse {
		return "", "", status.Error(codes.InvalidArgument, "invalid control direction")
	}
	profile := controlProfile{Proxy: saved.Proxy, Password: saved.EncryptedPassword}
	if edit.Proxy != nil {
		profile.Proxy = *edit.Proxy
	}
	if profile.Proxy.Password != "" {
		return "", "", status.Error(codes.InvalidArgument, "use the reverse proxy password field")
	}
	if profile.Proxy.Type == "" || profile.Proxy.Username == "" {
		profile.Password = ""
	}
	if edit.Password != nil {
		var err error
		profile.Password, err = c.sealPassword(nodeID, *edit.Password)
		if err != nil {
			return "", "", err
		}
	}
	validation := profile.Proxy
	if profile.Password != "" {
		var err error
		validation.Password, err = c.unsealPassword(nodeID, profile.Password)
		if err != nil {
			return "", "", err
		}
	}
	if err := validation.Validate(); err != nil {
		return "", "", status.Error(codes.InvalidArgument, err.Error())
	}
	fingerprint := saved.Fingerprint
	if strings.TrimSpace(edit.NodeCertificatePEM) != "" {
		cert, err := decodeNodeIdentity(edit.NodeCertificatePEM)
		if err != nil {
			return "", "", status.Error(codes.InvalidArgument, err.Error())
		}
		fingerprint = certificateHash(cert)
		var revoked string
		err = db.QueryRowContext(ctx, `SELECT certificate_fingerprint FROM node_revoked_control_identities
			WHERE certificate_fingerprint=?`, fingerprint).Scan(&revoked)
		if err == nil {
			return "", "", status.Error(codes.InvalidArgument, "the submitted identity was revoked")
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return "", "", err
		}
		if saved.ActiveDirection == controltransport.Reverse && saved.Fingerprint != "" && fingerprint != saved.Fingerprint {
			return "", "", status.Error(codes.InvalidArgument, "switch to master-to-node before replacing the reverse identity")
		}
	}
	data, err := json.Marshal(profile)
	return string(data), fingerprint, err
}

func (c *ControlManager) sealPassword(id int64, password string) (string, error) {
	if password == "" {
		return "", nil
	}
	nonce := make([]byte, c.sealer.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	sealed := c.sealer.Seal(nonce, nonce, []byte(password), []byte(strconv.FormatInt(id, 10)))
	return base64.StdEncoding.EncodeToString(sealed), nil
}

func (c *ControlManager) unsealPassword(id int64, encrypted string) (string, error) {
	if encrypted == "" {
		return "", nil
	}
	token, err := base64.StdEncoding.DecodeString(encrypted)
	if err != nil || len(token) < c.sealer.NonceSize() {
		return "", errors.New("invalid stored proxy credential")
	}
	nonce, token := token[:c.sealer.NonceSize()], token[c.sealer.NonceSize():]
	secret, err := c.sealer.Open(nil, nonce, token, []byte(strconv.FormatInt(id, 10)))
	if err != nil {
		return "", errors.New("could not decrypt proxy credential with the configured state key")
	}
	return string(secret), nil
}

func (c *ControlManager) requestedProfile(nodeID int64, saved savedTransport) (*nodev1.TransportProfile, error) {
	profile := &nodev1.TransportProfile{Direction: saved.Direction, Generation: saved.Generation}
	if saved.Direction != controltransport.Reverse {
		return profile, nil
	}
	password, err := c.unsealPassword(nodeID, saved.EncryptedPassword)
	if err != nil {
		return nil, err
	}
	profile.MasterEndpoint, profile.MasterTrustPem = c.endpoint, c.trustPEM
	if saved.Proxy.Type != "" {
		profile.Proxy = &nodev1.TransportProxy{
			Type: saved.Proxy.Type, Host: saved.Proxy.Host, Port: uint32(saved.Proxy.Port),
			Username: saved.Proxy.Username, Password: password,
		}
	}
	return profile, nil
}

func (c Controller) ControlBootstrap(ctx context.Context, nodeID int64) (*nodev1.TransportProfile, error) {
	settings, err := c.ControlTransport(ctx, nodeID)
	if err != nil {
		return nil, err
	}
	if !settings.ReverseAvailable {
		return nil, ErrControlNotConfigured
	}
	if settings.Direction != controltransport.Reverse || !settings.HasCertificate {
		return nil, status.Error(codes.InvalidArgument, "select reverse mode and register the node certificate first")
	}
	saved, err := loadTransport(ctx, c.repo.db, nodeID)
	if err != nil {
		return nil, err
	}
	return c.control.requestedProfile(nodeID, saved)
}

func decodeNodeIdentity(text string) (*x509.Certificate, error) {
	if len(text) > 8192 {
		return nil, errors.New("node transport certificate is too large")
	}
	dec, rest := pem.Decode([]byte(text))
	if dec == nil || dec.Type != "CERTIFICATE" || strings.TrimSpace(string(rest)) != "" {
		return nil, errors.New("provide only the public node transport certificate")
	}
	cert, err := x509.ParseCertificate(dec.Bytes)
	if err != nil || !validNodeIdentity(cert) {
		return nil, errors.New("node transport certificate is invalid or expired")
	}
	return cert, nil
}

func validNodeIdentity(cert *x509.Certificate) bool {
	now := time.Now()
	if now.Before(cert.NotBefore) || now.After(cert.NotAfter) || cert.KeyUsage&x509.KeyUsageDigitalSignature == 0 {
		return false
	}
	for _, usage := range cert.ExtKeyUsage {
		if usage == x509.ExtKeyUsageClientAuth {
			return true
		}
	}
	return false
}

func certificateHash(cert *x509.Certificate) string {
	hash := sha256.Sum256(cert.Raw)
	return hex.EncodeToString(hash[:])
}

type sessionKey struct {
	nodeID     int64
	generation uint64
}

type reverseSession struct {
	client     *nodeclient.Client
	conn       net.Conn
	validUntil time.Time
}

func (s *reverseSession) close() {
	_ = s.conn.Close()
	_ = s.client.Close()
}

type reverseHub struct {
	repo     Repository
	listener net.Listener
	tls      *tls.Config
	mu       sync.Mutex
	sessions map[sessionKey]*reverseSession
}

func (h *reverseHub) run(ctx context.Context) {
	go func() {
		<-ctx.Done()
		_ = h.listener.Close()
		h.drop(0, 0)
	}()
	go func() {
		slots := make(chan struct{}, 32)
		for {
			conn, err := h.listener.Accept()
			if err != nil {
				return
			}
			select {
			case slots <- struct{}{}:
				go func() {
					defer func() { <-slots }()
					h.admit(ctx, conn)
				}()
			default:
				_ = conn.Close()
			}
		}
	}()
}

func (h *reverseHub) admit(parent context.Context, raw net.Conn) {
	ctx, cancel := context.WithTimeout(parent, 10*time.Second)
	defer cancel()
	owned := false
	defer func() {
		if !owned {
			_ = raw.Close()
		}
	}()
	c := tls.Server(raw, h.tls)
	deadline, _ := ctx.Deadline()
	_ = c.SetDeadline(deadline)
	if err := c.HandshakeContext(ctx); err != nil {
		return
	}
	tlsState := c.ConnectionState()
	if tlsState.NegotiatedProtocol != controltransport.ALPN || len(tlsState.PeerCertificates) != 1 ||
		!validNodeIdentity(tlsState.PeerCertificates[0]) {
		return
	}
	var frame [8]byte
	if _, err := io.ReadFull(c, frame[:]); err != nil {
		return
	}
	key := sessionKey{generation: binary.BigEndian.Uint64(frame[:])}
	fingerprint := certificateHash(tlsState.PeerCertificates[0])
	err := h.repo.db.QueryRowContext(ctx, `SELECT t.node_id FROM node_control_transports t JOIN nodes n ON n.id=t.node_id
		WHERE t.certificate_fingerprint=? AND LOWER(n.status) NOT IN ('disabled','limited','deleted')
		AND t.identity_revoked=0 AND NOT EXISTS (
			SELECT 1 FROM node_revoked_control_identities x WHERE x.certificate_fingerprint=t.certificate_fingerprint)
		AND ((t.active_direction=? AND t.active_generation=?) OR (t.desired_direction=? AND t.desired_generation=?))`,
		fingerprint, controltransport.Reverse, key.generation, controltransport.Reverse, key.generation).Scan(&key.nodeID)
	if err != nil {
		return
	}
	node, err := h.repo.Node(ctx, key.nodeID)
	if err != nil {
		return
	}
	conf, err := transportClientTLS(ctx, h.repo, node)
	if err != nil {
		return
	}
	if _, err := c.Write([]byte{1}); err != nil {
		return
	}
	_ = c.SetDeadline(time.Time{})
	var once sync.Once
	dial := func(ctx context.Context, _ string) (net.Conn, error) {
		var result net.Conn
		once.Do(func() { result = c })
		if result != nil {
			return result, nil
		}
		<-ctx.Done()
		return nil, ctx.Err()
	}
	client, err := nodeclient.Dial(ctx, "passthrough:///reverse-node", conf, grpc.WithBlock(),
		grpc.WithContextDialer(dial), grpc.WithIdleTimeout(0))
	if err != nil {
		return
	}
	inspection, err := client.Transport().Inspect(ctx, &nodev1.TransportActivation{
		Generation: key.generation, Direction: controltransport.Reverse,
	})
	if err != nil {
		_ = client.Close()
		return
	}
	if parent.Err() != nil {
		_ = client.Close()
		return
	}
	if inspection.GetAppliedGeneration() == key.generation {
		refreshNodeHandshake(ctx, client)
	}
	s := &reverseSession{client: client, conn: raw, validUntil: tlsState.PeerCertificates[0].NotAfter}
	h.mu.Lock()
	old := h.sessions[key]
	h.sessions[key] = s
	h.mu.Unlock()
	owned = true
	if old != nil {
		old.close()
	}
	go func() {
		client.WaitForDisconnect(parent)
		h.mu.Lock()
		if h.sessions[key] == s {
			delete(h.sessions, key)
		}
		h.mu.Unlock()
		s.close()
	}()
}

func (h *reverseHub) client(nodeID int64, generation uint64) *nodeclient.Client {
	h.mu.Lock()
	defer h.mu.Unlock()
	s := h.sessions[sessionKey{nodeID, generation}]
	if s == nil || time.Now().After(s.validUntil) || s.client.State() != connectivity.Ready {
		return nil
	}
	return s.client
}

// keep is the remaining reverse generation, or zero to close all sessions for the node.
func (h *reverseHub) drop(nodeID int64, keep uint64) {
	h.mu.Lock()
	var closing []*reverseSession
	for key, s := range h.sessions {
		if (nodeID == 0 || nodeID == key.nodeID) && (keep == 0 || key.generation != keep) {
			delete(h.sessions, key)
			closing = append(closing, s)
		}
	}
	h.mu.Unlock()
	for _, s := range closing {
		s.close()
	}
}

func transportClientTLS(ctx context.Context, repo Repository, node NodeRow) (*tls.Config, error) {
	material, err := transportTLSMaterial(ctx, repo, node)
	if err != nil {
		return nil, err
	}
	return nodeclient.LoadClientTLSFromPEM(material)
}

func transportTLSMaterial(ctx context.Context, repo Repository, node NodeRow) (nodeclient.PEMTLSConfig, error) {
	cert, key := node.Certificate, node.CertificateKey
	if strings.TrimSpace(cert) == "" || strings.TrimSpace(key) == "" {
		defaults, err := repo.TLS(ctx)
		if err != nil {
			return nodeclient.PEMTLSConfig{}, err
		}
		cert = firstNonEmpty(cert, defaults.Certificate)
		key = firstNonEmpty(key, defaults.Key)
	}
	if key == "" {
		return nodeclient.PEMTLSConfig{}, errors.New("node client certificate key is required")
	}
	return nodeclient.PEMTLSConfig{
		ClientCertPEM: cert, ClientKeyPEM: key, ServerCertPEM: cert,
	}, nil
}
