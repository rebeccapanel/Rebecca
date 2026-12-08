package nodecontroller

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protojson"
)

var ErrInstallDenied = errors.New("installation command is invalid, expired or already used")

// The same conditions guard issuance, preparation and redemption. Even a current
// token cannot replace an enrolled identity or a node with recorded traffic.
const unusedInstallNode = `status IN ('connecting','error') AND COALESCE(xray_version,'')=''
 AND COALESCE(uplink,0)=0 AND COALESCE(downlink,0)=0`
const installable = `node_id=? AND desired_direction='node_to_master' AND active_generation=0
 AND activating_generation=0 AND certificate_fingerprint IS NULL AND identity_revoked=0
 AND EXISTS (SELECT 1 FROM nodes WHERE nodes.id=node_control_transports.node_id AND ` + unusedInstallNode + `)`
const validInstall = installable + ` AND install_digest=? AND install_expiry>? AND install_generation=desired_generation`

type InstallTicket struct {
	Token   string `json:"token"`
	Expires int64  `json:"expires"`
}

type InstallPlan struct {
	Port    int             `json:"port"`
	APIPort int             `json:"api_port"`
	Profile json.RawMessage `json:"profile"`
}

type InstallIdentity struct {
	Reverse     string `json:"reverse"`
	Certificate string `json:"certificate"`
	Key         string `json:"key"`
	Port        int    `json:"port"`
	APIPort     int    `json:"api_port"`
}

func installDigest(token string) string {
	h := sha256.Sum256([]byte(token))
	return hex.EncodeToString(h[:])
}

func changedOne(r sql.Result, err error) error {
	if err != nil {
		return err
	}
	n, err := r.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return ErrInstallDenied
	}
	return nil
}

func (c Controller) IssueInstall(ctx context.Context, id int64, generation uint64) (InstallTicket, error) {
	if c.control == nil || c.control.hub == nil {
		return InstallTicket{}, ErrControlNotConfigured
	}
	var nonce [32]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return InstallTicket{}, err
	}
	ticket := InstallTicket{base64.RawURLEncoding.EncodeToString(nonce[:]), time.Now().Add(15 * time.Minute).Unix()}
	err := changedOne(c.repo.db.ExecContext(ctx, `UPDATE node_control_transports SET install_digest=?,install_expiry=?,install_generation=desired_generation WHERE `+installable+` AND desired_generation=?`, installDigest(ticket.Token), ticket.Expires, id, generation))
	if errors.Is(err, ErrInstallDenied) {
		return InstallTicket{}, ErrTransportConflict
	}
	return ticket, err
}

func (c Controller) InstallPlan(ctx context.Context, id int64, token string) (InstallPlan, error) {
	if c.control == nil || c.control.hub == nil || len(token) != 43 {
		return InstallPlan{}, ErrInstallDenied
	}
	// Authorize the token and read its exact profile in one database snapshot.
	var plan InstallPlan
	var saved savedTransport
	var profileJSON string
	err := c.repo.db.QueryRowContext(ctx, `SELECT nodes.port, nodes.api_port,
        desired_direction, desired_generation, profile
        FROM node_control_transports JOIN nodes ON nodes.id=node_id WHERE `+validInstall,
		id, installDigest(token), time.Now().Unix()).Scan(&plan.Port, &plan.APIPort,
		&saved.Direction, &saved.Generation, &profileJSON)
	if errors.Is(err, sql.ErrNoRows) {
		return InstallPlan{}, ErrInstallDenied
	}
	if err != nil {
		return InstallPlan{}, err
	}
	var stored controlProfile
	if err := json.Unmarshal([]byte(profileJSON), &stored); err != nil {
		return InstallPlan{}, err
	}
	saved.Proxy, saved.EncryptedPassword = stored.Proxy, stored.Password
	profile, err := c.control.requestedProfile(id, saved)
	if err != nil {
		return InstallPlan{}, err
	}
	plan.Profile, err = protojson.Marshal(profile)
	return plan, err
}

func (c Controller) FinishInstall(ctx context.Context, id int64, token string, identity InstallIdentity) error {
	if _, err := c.InstallPlan(ctx, id, token); err != nil {
		return err
	}
	cert, err := decodeNodeIdentity(identity.Reverse)
	if err != nil {
		return status.Error(codes.InvalidArgument, "invalid reverse certificate")
	}
	pair, err := tls.X509KeyPair([]byte(identity.Certificate), []byte(identity.Key))
	if err != nil || len(pair.Certificate) != 1 {
		return status.Error(codes.InvalidArgument, "invalid service TLS key pair")
	}
	leaf, err := x509.ParseCertificate(pair.Certificate[0])
	if err != nil || leaf.IsCA || leaf.Equal(cert) || !validNodeIdentity(leaf) || len(leaf.DNSNames) == 0 {
		return status.Error(codes.InvalidArgument, "invalid service TLS identity")
	}
	roots := x509.NewCertPool()
	roots.AddCert(leaf)
	if _, err = leaf.Verify(x509.VerifyOptions{Roots: roots, DNSName: leaf.DNSNames[0]}); err != nil {
		return status.Error(codes.InvalidArgument, "invalid service TLS certificate")
	}
	fingerprint := certificateHash(cert)
	tx, err := c.repo.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	err = changedOne(tx.ExecContext(ctx, `UPDATE node_control_transports SET certificate_fingerprint=?,install_digest=NULL,install_expiry=0 WHERE `+validInstall+` AND NOT EXISTS (SELECT 1 FROM node_revoked_control_identities WHERE certificate_fingerprint=?)`, fingerprint, id, installDigest(token), time.Now().Unix(), fingerprint))
	if isNodeOperationUniqueConstraint(err) {
		return ErrTransportConflict
	}
	if err != nil {
		return err
	}
	if err = changedOne(tx.ExecContext(ctx, `UPDATE nodes SET certificate=?,certificate_key=? WHERE id=? AND port=? AND api_port=? AND `+unusedInstallNode, identity.Certificate, identity.Key, id, identity.Port, identity.APIPort)); err != nil {
		return err
	}
	return tx.Commit()
}
