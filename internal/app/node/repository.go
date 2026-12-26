package node

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/rebeccapanel/rebecca/internal/app/xrayconfig"
)

const DefaultPendingCertificateTTL = 30 * time.Minute
const (
	MaxNodeNameLength = 120
	MaxNodeNoteLength = 500
)

type Repository struct {
	db                     *sql.DB
	dialect                string
	now                    func() time.Time
	recentActionRecorder   RecentActionRecorder
	validateCompositeHosts func(context.Context, *sql.Tx) error
	writeControlSettings   func(context.Context, *sql.Tx, int64) error
	allowAddressless       bool
	proxyPasswords         *ProxyPasswords
}

type RecentActionRecorder func(context.Context, *sql.Tx, string, string, string, string) error

func NewRepository(db *sql.DB, dialect string) Repository {
	return Repository{db: db, dialect: dialect, now: func() time.Time { return time.Now().UTC() }}
}

func (r Repository) WithNow(now func() time.Time) Repository {
	r.now = now
	return r
}

func (r Repository) WithProxyPasswords(passwords *ProxyPasswords) Repository {
	r.proxyPasswords = passwords
	return r
}

func (r Repository) WithRecentActionRecorder(recorder RecentActionRecorder) Repository {
	r.recentActionRecorder = recorder
	return r
}

// WithCompositeHostValidator checks custom inbounds before committing node changes.
func (r Repository) WithCompositeHostValidator(validate func(context.Context, *sql.Tx) error) Repository {
	r.validateCompositeHosts = validate
	return r
}

// WithControlSettings saves the management settings in the same transaction as the node.
func (r Repository) WithControlSettings(allowAddressless bool, write func(context.Context, *sql.Tx, int64) error) Repository {
	r.allowAddressless, r.writeControlSettings = allowAddressless, write
	return r
}

func (r Repository) Settings(ctx context.Context) (NodeSettings, error) {
	tls, err := r.tls(ctx)
	if err != nil {
		return NodeSettings{}, err
	}
	return NodeSettings{
		MinNodeVersion: "v0.2.0",
		Certificate:    tls.Certificate,
	}, nil
}

func (r Repository) CreatePendingCertificate(ctx context.Context, ttl time.Duration) (PendingNodeCertificate, error) {
	if ttl <= 0 {
		ttl = DefaultPendingCertificateTTL
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return PendingNodeCertificate{}, err
	}
	defer rollbackQuiet(tx)
	pending, err := r.createPendingCertificateTx(ctx, tx, ttl)
	if err != nil {
		return PendingNodeCertificate{}, err
	}
	if err := tx.Commit(); err != nil {
		return PendingNodeCertificate{}, err
	}
	return pending, nil
}

func (r Repository) beginNodeWrite(ctx context.Context, changesConfig bool) (*sql.Tx, error) {
	if changesConfig {
		return xrayconfig.BeginConfigWrite(ctx, r.db, r.dialect)
	}
	return r.db.BeginTx(ctx, nil)
}

func (r Repository) CreateNode(ctx context.Context, payload NodeCreate) (NodeResponse, error) {
	if payload.ControlPort > 0 {
		payload.Port = payload.ControlPort
	}
	if err := validateNodeCreate(payload, r.allowAddressless); err != nil {
		return NodeResponse{}, err
	}
	if err := r.DeleteExpiredPendingCertificates(ctx); err != nil {
		return NodeResponse{}, err
	}
	tx, err := r.beginNodeWrite(ctx, len(payload.XrayConfig) > 0)
	if err != nil {
		return NodeResponse{}, err
	}
	defer rollbackQuiet(tx)

	if err := r.ensureNodeNameAvailableTx(ctx, tx, payload.Name, 0); err != nil {
		return NodeResponse{}, err
	}

	geoMode := defaultString(payload.GeoMode, GeoModeDefault)
	configMode := defaultString(payload.XrayConfigMode, XrayConfigModeDefault)
	if configMode != XrayConfigModeCustom {
		payload.XrayConfig = nil
	}
	xrayConfig := nullableJSON(payload.XrayConfig)
	now := r.now().UTC()
	res, err := tx.ExecContext(ctx, `
INSERT INTO nodes (
	name, note, address, port, api_port, status, last_status_change, created_at,
	uplink, downlink, usage_coefficient, geo_mode, data_limit,
	proxy_enabled, proxy_type, proxy_host, proxy_port,
	proxy_username, xray_config_mode, xray_config
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, 0, 0, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		strings.TrimSpace(payload.Name),
		nullableStringPtr(payload.Note, true),
		strings.TrimSpace(payload.Address),
		defaultInt(payload.Port, 62050),
		defaultInt(payload.APIPort, 62051),
		StatusConnecting,
		dbTimestamp(now),
		dbTimestamp(now),
		defaultFloat(payload.UsageCoefficient, 1),
		geoMode,
		nullableInt64Ptr(payload.DataLimit),
		boolInt(payload.ProxyEnabled),
		nullableProxyType(payload.ProxyType, payload.ProxyEnabled),
		nullableStringPtr(payload.ProxyHost, payload.ProxyEnabled),
		nullableInt64PtrIf(payload.ProxyPort, payload.ProxyEnabled),
		nullableProxyCredential(payload.ProxyUsername, payload.ProxyEnabled),
		configMode,
		xrayConfig,
	)
	if err != nil {
		if isUniqueConstraint(err) {
			return NodeResponse{}, typedError(ErrorConflict, fmt.Sprintf("Node %q already exists", payload.Name))
		}
		return NodeResponse{}, err
	}
	nodeID, err := res.LastInsertId()
	if err != nil || nodeID == 0 {
		if scanErr := tx.QueryRowContext(ctx, `SELECT id FROM nodes WHERE name = ? ORDER BY id DESC LIMIT 1`, payload.Name).Scan(&nodeID); scanErr != nil {
			return NodeResponse{}, errors.Join(err, scanErr)
		}
	}
	if xrayConfig != nil && r.validateCompositeHosts != nil {
		if err := r.validateCompositeHosts(ctx, tx); err != nil {
			return NodeResponse{}, err
		}
	}
	if payload.ProxyEnabled && payload.ProxyPassword != nil && *payload.ProxyPassword != "" {
		if _, err := tx.ExecContext(ctx, `UPDATE nodes SET `+r.proxyPasswords.Column()+` = ? WHERE id = ?`,
			r.proxyPasswords.seal(nodeID, *payload.ProxyPassword), nodeID); err != nil {
			return NodeResponse{}, err
		}
	}

	if r.writeControlSettings != nil {
		if err := r.writeControlSettings(ctx, tx, nodeID); err != nil {
			return NodeResponse{}, err
		}
	}
	cert, key, err := r.certificateForCreateTx(ctx, tx, nodeID, payload)
	if err != nil {
		return NodeResponse{}, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE nodes SET certificate = ?, certificate_key = ? WHERE id = ?`, cert, key, nodeID); err != nil {
		return NodeResponse{}, err
	}
	if err := r.enqueueNodeOperationTx(ctx, tx, NodeOperationSyncConfig, &nodeID, nil, map[string]any{"node_id": nodeID}, now); err != nil {
		return NodeResponse{}, err
	}
	if err := r.recordRecentActionTx(ctx, tx, "node.create", strings.TrimSpace(payload.Name), "Created node"); err != nil {
		return NodeResponse{}, err
	}
	if err := tx.Commit(); err != nil {
		return NodeResponse{}, err
	}
	node, err := r.GetNode(ctx, nodeID)
	if err != nil {
		return NodeResponse{}, err
	}
	node.NodeCertificateKey = &key
	return node, nil
}

func (r Repository) GetNode(ctx context.Context, nodeID int64) (NodeResponse, error) {
	defaultCert := ""
	if tls, err := r.tls(ctx); err == nil {
		defaultCert = tls.Certificate
	}
	return r.getNode(ctx, r.db, nodeID, defaultCert)
}

func (r Repository) UpdateNode(ctx context.Context, nodeID int64, payload NodeModify) (NodeResponse, error) {
	tx, err := r.beginNodeWrite(ctx, len(payload.XrayConfig) > 0 || payload.XrayConfigMode != nil)
	if err != nil {
		return NodeResponse{}, err
	}
	defer rollbackQuiet(tx)

	current, err := r.getNode(ctx, tx, nodeID, "")
	if err != nil {
		return NodeResponse{}, err
	}
	if payload.Name != nil {
		name := strings.TrimSpace(*payload.Name)
		if name == "" {
			return NodeResponse{}, wrapInvalid("name is required")
		}
		if len([]rune(name)) > MaxNodeNameLength {
			return NodeResponse{}, wrapInvalid("name can be a maximum of %d characters", MaxNodeNameLength)
		}
		if err := r.ensureNodeNameAvailableTx(ctx, tx, name, nodeID); err != nil {
			return NodeResponse{}, err
		}
	}
	updates := []string{}
	args := []any{}
	add := func(column string, value any) {
		updates = append(updates, column+" = ?")
		args = append(args, value)
	}
	if payload.Name != nil {
		add("name", strings.TrimSpace(*payload.Name))
	}
	if payload.Note != nil {
		note := strings.TrimSpace(*payload.Note)
		if len([]rune(note)) > MaxNodeNoteLength {
			return NodeResponse{}, wrapInvalid("note can be a maximum of %d characters", MaxNodeNoteLength)
		}
		add("note", emptyStringAsNil(note))
	}
	connectionChanged := false
	markConnectionChanged := func() {
		connectionChanged = true
	}
	if payload.Address != nil {
		address := strings.TrimSpace(*payload.Address)
		if address == "" {
			return NodeResponse{}, wrapInvalid("address is required")
		}
		add("address", address)
		if address != current.Address {
			markConnectionChanged()
		}
	}
	if r.writeControlSettings != nil && !r.allowAddressless && payload.Address == nil && strings.TrimSpace(current.Address) == "" {
		return NodeResponse{}, wrapInvalid("address is required")
	}
	if payload.Port != nil {
		add("port", *payload.Port)
		if *payload.Port != current.Port {
			markConnectionChanged()
		}
	}
	if payload.ControlPort != nil {
		add("port", *payload.ControlPort)
		if *payload.ControlPort != current.Port {
			markConnectionChanged()
		}
	}
	if payload.APIPort != nil {
		add("api_port", *payload.APIPort)
		if *payload.APIPort != current.APIPort {
			markConnectionChanged()
		}
	}
	finalStatus := current.Status
	statusReconnectRequested := false
	if payload.Status != nil {
		status := strings.TrimSpace(*payload.Status)
		switch status {
		case StatusDisabled:
			if status != current.Status {
				add("status", StatusDisabled)
				add("xray_version", nil)
				add("message", nil)
				add("last_status_change", dbTimestamp(r.now().UTC()))
				finalStatus = StatusDisabled
			}
		case StatusLimited:
			if status != current.Status {
				add("status", StatusLimited)
				add("message", "Data limit reached")
				add("last_status_change", dbTimestamp(r.now().UTC()))
				finalStatus = StatusLimited
			}
		case StatusConnected, StatusConnecting, StatusError:
			if status != current.Status {
				add("status", StatusConnecting)
				add("message", nil)
				add("last_status_change", dbTimestamp(r.now().UTC()))
				finalStatus = StatusConnecting
				statusReconnectRequested = true
			}
		default:
			return NodeResponse{}, wrapInvalid("invalid node status")
		}
	}
	if payload.UsageCoefficient != nil {
		if *payload.UsageCoefficient <= 0 {
			return NodeResponse{}, wrapInvalid("usage_coefficient must be greater than zero")
		}
		add("usage_coefficient", *payload.UsageCoefficient)
	}
	if payload.GeoMode != nil {
		add("geo_mode", defaultString(*payload.GeoMode, GeoModeDefault))
	}
	xrayConfigChanged := len(payload.XrayConfig) > 0
	if xrayConfigChanged {
		add("xray_config", string(payload.XrayConfig))
		add("xray_config_mode", XrayConfigModeCustom)
		markConnectionChanged()
	} else if payload.XrayConfigMode != nil {
		currentHasStoredConfig, err := r.nodeStoredXrayConfigExistsTx(ctx, tx, nodeID)
		if err != nil {
			return NodeResponse{}, err
		}
		mode := defaultString(*payload.XrayConfigMode, XrayConfigModeDefault)
		switch mode {
		case XrayConfigModeCustom:
			if current.XrayConfigMode != XrayConfigModeCustom {
				add("xray_config_mode", XrayConfigModeCustom)
				xrayConfigChanged = currentHasStoredConfig
				markConnectionChanged()
			}
		case XrayConfigModeDefault:
			if current.XrayConfigMode != XrayConfigModeCustom || !currentHasStoredConfig {
				add("xray_config_mode", XrayConfigModeDefault)
				add("xray_config", nil)
				markConnectionChanged()
			}
		default:
			return NodeResponse{}, wrapInvalid("invalid xray_config_mode")
		}
	}
	if payload.DataLimit != nil {
		add("data_limit", nullableInt64Ptr(payload.DataLimit))
		usageTotal := current.Uplink + current.Downlink
		if current.Status == StatusLimited && (*payload.DataLimit == 0 || usageTotal < *payload.DataLimit) && payload.Status == nil {
			add("status", StatusConnecting)
			add("message", nil)
		}
	}
	if payload.HasForwardProxyUpdate() {
		_, proxyChanged, err := updateForwardProxy(current, payload, add, func(password string) {
			add(r.proxyPasswords.Column(), r.proxyPasswords.seal(nodeID, password))
		})
		if err != nil {
			return NodeResponse{}, err
		}
		if proxyChanged {
			markConnectionChanged()
		}
	}
	if connectionChanged && !statusReconnectRequested && current.Status != StatusDisabled && current.Status != StatusLimited && finalStatus != StatusDisabled && finalStatus != StatusLimited {
		add("status", StatusConnecting)
		add("message", nil)
		add("last_status_change", dbTimestamp(r.now().UTC()))
		finalStatus = StatusConnecting
	}
	if len(updates) > 0 {
		args = append(args, nodeID, StatusDeleted)
		_, err := tx.ExecContext(ctx, `UPDATE nodes SET `+strings.Join(updates, ", ")+` WHERE id = ? AND LOWER(COALESCE(status, '')) <> ?`, args...)
		if err != nil {
			if isUniqueConstraint(err) {
				return NodeResponse{}, typedError(ErrorConflict, "Node name already exists")
			}
			return NodeResponse{}, err
		}
	}
	if xrayConfigChanged && r.validateCompositeHosts != nil {
		if err := r.validateCompositeHosts(ctx, tx); err != nil {
			return NodeResponse{}, err
		}
	}
	if connectionChanged {
		if _, err := tx.ExecContext(ctx, `UPDATE node_control_transports SET install_digest=NULL, install_expiry=0
			WHERE node_id=? AND desired_direction='master_to_node' AND install_digest IS NOT NULL`, nodeID); err != nil {
			return NodeResponse{}, err
		}
	}
	if (connectionChanged || statusReconnectRequested) && finalStatus != StatusDisabled && finalStatus != StatusLimited {
		if err := r.enqueueNodeOperationTx(ctx, tx, NodeOperationSyncConfig, &nodeID, nil, map[string]any{"node_id": nodeID}, r.now().UTC()); err != nil {
			return NodeResponse{}, err
		}
	}
	if len(updates) > 0 {
		resourceKey := current.Name
		if payload.Name != nil {
			resourceKey = strings.TrimSpace(*payload.Name)
		}
		actionType, summary := nodeUpdateRecentAction(current.Status, finalStatus)
		if err := r.recordRecentActionTx(ctx, tx, actionType, resourceKey, summary); err != nil {
			return NodeResponse{}, err
		}
	}
	if r.writeControlSettings != nil {
		if err := r.writeControlSettings(ctx, tx, nodeID); err != nil {
			return NodeResponse{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return NodeResponse{}, err
	}
	node, err := r.GetNode(ctx, nodeID)
	if err != nil {
		return NodeResponse{}, err
	}
	return node, nil
}

func (r Repository) DeleteNode(ctx context.Context, nodeID int64) error {
	tx, err := xrayconfig.BeginConfigWrite(ctx, r.db, r.dialect)
	if err != nil {
		return err
	}
	defer rollbackQuiet(tx)
	node, err := r.getNode(ctx, tx, nodeID, "")
	if err != nil {
		return err
	}
	now := dbTimestamp(r.now().UTC())
	deletedName := deletedNodeName(node.Name, nodeID)
	result, err := tx.ExecContext(ctx, `UPDATE nodes
SET name = ?, status = ?, last_status_change = ?
WHERE id = ? AND LOWER(COALESCE(status, '')) <> ?`, deletedName, StatusDeleted, now, nodeID, StatusDeleted)
	if err != nil {
		return err
	}
	if err := requireActiveNodeUpdate(result); err != nil {
		return err
	}
	if node.XrayConfigMode == XrayConfigModeCustom && r.validateCompositeHosts != nil {
		if err := r.validateCompositeHosts(ctx, tx); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `UPDATE node_operations
SET status = 'failed', last_error = 'node deleted', updated_at = ?
WHERE node_id = ? AND status IN ('pending', 'retrying', 'running')`, now, nodeID); err != nil {
		return err
	}
	if err := r.recordRecentActionTx(ctx, tx, "node.delete", node.Name, "Deleted node"); err != nil {
		return err
	}
	return tx.Commit()
}

func (r Repository) ResetNodeUsage(ctx context.Context, nodeID int64) (NodeResponse, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return NodeResponse{}, err
	}
	defer rollbackQuiet(tx)
	node, err := r.getNode(ctx, tx, nodeID, "")
	if err != nil {
		return NodeResponse{}, err
	}
	for _, stmt := range []string{
		`DELETE FROM node_usages WHERE node_id = ?`,
		`DELETE FROM node_user_usages WHERE node_id = ?`,
	} {
		if _, err := tx.ExecContext(ctx, stmt, nodeID); err != nil {
			return NodeResponse{}, err
		}
	}
	if _, err := tx.ExecContext(ctx, `UPDATE nodes SET uplink = 0, downlink = 0, status = ?, message = NULL WHERE id = ? AND LOWER(COALESCE(status, '')) <> ?`, StatusConnected, nodeID, StatusDeleted); err != nil {
		return NodeResponse{}, err
	}
	if err := r.enqueueNodeOperationTx(ctx, tx, NodeOperationSyncConfig, &nodeID, nil, map[string]any{"node_id": nodeID, "usage_reset": true}, r.now().UTC()); err != nil {
		return NodeResponse{}, err
	}
	if err := r.recordRecentActionTx(ctx, tx, "node.usage_reset", node.Name, "Reset node usage"); err != nil {
		return NodeResponse{}, err
	}
	if err := tx.Commit(); err != nil {
		return NodeResponse{}, err
	}
	node, err = r.GetNode(ctx, nodeID)
	if err != nil {
		return NodeResponse{}, err
	}
	return node, nil
}

func (r Repository) RegenerateNodeCertificate(ctx context.Context, nodeID int64) (NodeResponse, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return NodeResponse{}, err
	}
	defer rollbackQuiet(tx)
	node, err := r.getNode(ctx, tx, nodeID, "")
	if err != nil {
		return NodeResponse{}, err
	}
	cn, err := GenerateUniqueCN()
	if err != nil {
		return NodeResponse{}, err
	}
	cert, key, err := GenerateCertificate(cn)
	if err != nil {
		return NodeResponse{}, err
	}
	if result, err := tx.ExecContext(ctx, `UPDATE nodes SET certificate = ?, certificate_key = ? WHERE id = ? AND LOWER(COALESCE(status, '')) <> ?`, cert, key, nodeID, StatusDeleted); err != nil {
		return NodeResponse{}, err
	} else if err := requireActiveNodeUpdate(result); err != nil {
		return NodeResponse{}, err
	}
	if err := r.recordRecentActionTx(ctx, tx, "node.certificate_regenerate", node.Name, "Regenerated node certificate"); err != nil {
		return NodeResponse{}, err
	}
	if err := tx.Commit(); err != nil {
		return NodeResponse{}, err
	}
	node, err = r.GetNode(ctx, nodeID)
	if err != nil {
		return NodeResponse{}, err
	}
	node.NodeCertificateKey = &key
	return node, nil
}

func (r Repository) recordRecentActionTx(ctx context.Context, tx *sql.Tx, actionType, resourceKey, summary string) error {
	if r.recentActionRecorder == nil {
		return nil
	}
	return r.recentActionRecorder(ctx, tx, actionType, "node", resourceKey, summary)
}

func requireActiveNodeUpdate(result sql.Result) error {
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return typedError(ErrorNotFound, "Node not found")
	}
	return nil
}

func deletedNodeName(name string, nodeID int64) string {
	suffix := fmt.Sprintf(" [deleted-%d]", nodeID)
	nameRunes := []rune(name)
	if len(nameRunes)+len([]rune(suffix)) <= MaxNodeNameLength {
		return name + suffix
	}
	return string(nameRunes[:MaxNodeNameLength-len([]rune(suffix))]) + suffix
}

func nodeUpdateRecentAction(before, after string) (string, string) {
	if before != StatusDisabled && after == StatusDisabled {
		return "node.disable", "Disabled node"
	}
	if before == StatusDisabled && after != StatusDisabled {
		return "node.enable", "Enabled node"
	}
	return "node.update", "Updated node"
}

func (r Repository) DeleteExpiredPendingCertificates(ctx context.Context) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM pending_node_certificates WHERE expires_at <= ?`, dbTimestamp(r.now().UTC()))
	return err
}

func (r Repository) createPendingCertificateTx(ctx context.Context, tx *sql.Tx, ttl time.Duration) (PendingNodeCertificate, error) {
	now := r.now().UTC()
	if _, err := tx.ExecContext(ctx, `DELETE FROM pending_node_certificates WHERE expires_at <= ?`, dbTimestamp(now)); err != nil {
		return PendingNodeCertificate{}, err
	}
	token, err := randomToken()
	if err != nil {
		return PendingNodeCertificate{}, err
	}
	cn, err := GenerateUniqueCN()
	if err != nil {
		return PendingNodeCertificate{}, err
	}
	cert, key, err := GenerateCertificate(cn)
	if err != nil {
		return PendingNodeCertificate{}, err
	}
	expiresAt := now.Add(ttl)
	res, err := tx.ExecContext(
		ctx,
		`INSERT INTO pending_node_certificates (token, certificate, certificate_key, expires_at, created_at) VALUES (?, ?, ?, ?, ?)`,
		token,
		cert,
		key,
		dbTimestamp(expiresAt),
		dbTimestamp(now),
	)
	if err != nil {
		return PendingNodeCertificate{}, err
	}
	id, _ := res.LastInsertId()
	return PendingNodeCertificate{ID: id, Token: token, Certificate: cert, CertificateKey: key, ExpiresAt: expiresAt, CreatedAt: now}, nil
}

func (r Repository) certificateForCreateTx(ctx context.Context, tx *sql.Tx, nodeID int64, payload NodeCreate) (string, string, error) {
	if payload.CertificateToken != nil && strings.TrimSpace(*payload.CertificateToken) != "" {
		pending, err := r.consumePendingCertificateTx(ctx, tx, strings.TrimSpace(*payload.CertificateToken))
		if err != nil {
			return "", "", err
		}
		return pending.Certificate, pending.CertificateKey, nil
	}
	if payload.Certificate != nil && strings.TrimSpace(*payload.Certificate) != "" && payload.CertificateKey != nil && strings.TrimSpace(*payload.CertificateKey) != "" {
		return strings.TrimSpace(*payload.Certificate), strings.TrimSpace(*payload.CertificateKey), nil
	}
	cn, err := GenerateUniqueCN()
	if err != nil {
		return "", "", err
	}
	return GenerateCertificate(cn)
}

func (r Repository) consumePendingCertificateTx(ctx context.Context, tx *sql.Tx, token string) (PendingNodeCertificate, error) {
	now := r.now().UTC()
	if _, err := tx.ExecContext(ctx, `DELETE FROM pending_node_certificates WHERE expires_at <= ?`, dbTimestamp(now)); err != nil {
		return PendingNodeCertificate{}, err
	}
	var row PendingNodeCertificate
	var expiresAt, createdAt string
	err := tx.QueryRowContext(
		ctx,
		`SELECT id, token, certificate, certificate_key, expires_at, created_at FROM pending_node_certificates WHERE token = ? LIMIT 1`,
		token,
	).Scan(&row.ID, &row.Token, &row.Certificate, &row.CertificateKey, &expiresAt, &createdAt)
	if err == sql.ErrNoRows {
		return PendingNodeCertificate{}, typedError(ErrorExpired, "certificate token expired or not found")
	}
	if err != nil {
		return PendingNodeCertificate{}, err
	}
	if parsed, err := parseDBTime(expiresAt); err == nil {
		row.ExpiresAt = parsed
		if !parsed.After(now) {
			return PendingNodeCertificate{}, typedError(ErrorExpired, "certificate token expired")
		}
	}
	if parsed, err := parseDBTime(createdAt); err == nil {
		row.CreatedAt = parsed
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM pending_node_certificates WHERE id = ?`, row.ID); err != nil {
		return PendingNodeCertificate{}, err
	}
	return row, nil
}

func (r Repository) nodeStoredXrayConfigExistsTx(ctx context.Context, tx *sql.Tx, nodeID int64) (bool, error) {
	var raw sql.NullString
	err := tx.QueryRowContext(ctx, `SELECT xray_config FROM nodes WHERE id = ? AND LOWER(COALESCE(status, '')) <> ? LIMIT 1`, nodeID, StatusDeleted).Scan(&raw)
	if err == nil {
		return raw.Valid && strings.TrimSpace(raw.String) != "", nil
	}
	if isMissingColumnError(err) {
		return false, nil
	}
	return false, err
}
func (r Repository) getNode(ctx context.Context, q queryer, nodeID int64, defaultCert string) (NodeResponse, error) {
	var row NodeResponse
	var dataLimit, proxyPort sql.NullInt64
	var note, proxyType, proxyHost, proxyUsername, proxyPassword, message, xrayVersion, cert sql.NullString
	var proxyEnabled bool
	err := q.QueryRowContext(ctx, `SELECT
	id, COALESCE(name, ''), note, address, port, api_port, usage_coefficient, data_limit,
	proxy_enabled, proxy_type, proxy_host, proxy_port,
	proxy_username, `+r.proxyPasswords.Column()+`, status, message, xray_version,
	COALESCE(geo_mode, 'default'), COALESCE(xray_config_mode, 'default'),
	COALESCE(uplink, 0), COALESCE(downlink, 0), certificate
FROM nodes WHERE id = ? AND LOWER(COALESCE(status, '')) <> ? LIMIT 1`, nodeID, StatusDeleted).Scan(
		&row.ID, &row.Name, &note, &row.Address, &row.Port, &row.APIPort, &row.UsageCoefficient, &dataLimit,
		&proxyEnabled, &proxyType, &proxyHost, &proxyPort,
		&proxyUsername, &proxyPassword, &row.Status, &message, &xrayVersion,
		&row.GeoMode, &row.XrayConfigMode, &row.Uplink, &row.Downlink, &cert,
	)
	if err == sql.ErrNoRows {
		return NodeResponse{}, typedError(ErrorNotFound, "Node not found")
	}
	if err != nil {
		return NodeResponse{}, err
	}
	if row.UsageCoefficient <= 0 {
		row.UsageCoefficient = 1
	}
	row.ControlPort = row.Port
	row.Note = stringPtrFromNull(note)
	row.DataLimit = int64PtrFromNull(dataLimit)
	row.ProxyEnabled = proxyEnabled
	row.ProxyType = stringPtrFromNull(proxyType)
	row.ProxyHost = stringPtrFromNull(proxyHost)
	row.ProxyPort = int64PtrFromNull(proxyPort)
	if proxyUsername.Valid {
		row.ProxyUsername = &proxyUsername.String
	}
	if proxyPassword.Valid {
		password, err := r.proxyPasswords.Open(nodeID, proxyPassword.String)
		if err != nil {
			return NodeResponse{}, err
		}
		row.proxyPassword = &password
		row.ProxyHasPassword = password != ""
	}
	row.Message = stringPtrFromNull(message)
	row.XrayVersion = stringPtrFromNull(xrayVersion)
	if cert.Valid && strings.TrimSpace(cert.String) != "" {
		certValue := strings.TrimSpace(cert.String)
		row.NodeCertificate = &certValue
		if strings.TrimSpace(defaultCert) != "" && strings.TrimSpace(defaultCert) == certValue {
			row.UsesDefaultCertificate = true
		} else {
			row.HasCustomCertificate = true
			if publicKey, err := ExtractPublicKeyFromCertificate(certValue); err == nil {
				row.CertificatePublicKey = &publicKey
			}
		}
	} else {
		row.UsesDefaultCertificate = true
	}
	return row, nil
}

func (r Repository) tls(ctx context.Context) (tlsRow, error) {
	var row tlsRow
	err := r.db.QueryRowContext(ctx, `SELECT certificate, private_key FROM default_certificates ORDER BY id LIMIT 1`).Scan(&row.Certificate, &row.Key)
	return row, err
}

func (r Repository) ensureNodeNameAvailableTx(ctx context.Context, tx *sql.Tx, name string, exceptID int64) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return wrapInvalid("name is required")
	}
	var existing int64
	err := tx.QueryRowContext(ctx, `SELECT id FROM nodes WHERE name = ? LIMIT 1`, name).Scan(&existing)
	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		return err
	}
	if exceptID > 0 && existing == exceptID {
		return nil
	}
	return typedError(ErrorConflict, fmt.Sprintf("Node %q already exists", name))
}

func (r Repository) enqueueNodeOperationTx(ctx context.Context, tx *sql.Tx, operationType string, nodeID *int64, userID *int64, payload any, now time.Time) error {
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	key, err := randomToken()
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(
		ctx,
		`INSERT INTO node_operations (operation_type, node_id, user_id, payload, status, attempts, idempotency_key, created_at, updated_at) VALUES (?, ?, ?, ?, 'pending', 0, ?, ?, ?)`,
		operationType,
		nullableInt64Ptr(nodeID),
		nullableInt64Ptr(userID),
		string(payloadBytes),
		key,
		dbTimestamp(now),
		dbTimestamp(now),
	)
	return err
}

type tlsRow struct {
	Certificate string
	Key         string
}

type queryer interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

func validateNodeCreate(payload NodeCreate, allowAddressless bool) error {
	name := strings.TrimSpace(payload.Name)
	if name == "" {
		return wrapInvalid("name is required")
	}
	if len([]rune(name)) > MaxNodeNameLength {
		return wrapInvalid("name can be a maximum of %d characters", MaxNodeNameLength)
	}
	if payload.Note != nil && len([]rune(strings.TrimSpace(*payload.Note))) > MaxNodeNoteLength {
		return wrapInvalid("note can be a maximum of %d characters", MaxNodeNoteLength)
	}
	if !allowAddressless && strings.TrimSpace(payload.Address) == "" {
		return wrapInvalid("address is required")
	}
	if payload.Port <= 0 {
		payload.Port = 62050
	}
	if payload.APIPort <= 0 {
		payload.APIPort = 62051
	}
	if payload.UsageCoefficient < 0 {
		return wrapInvalid("usage_coefficient must be greater than zero")
	}
	if payload.ProxyEnabled {
		kind := ""
		if payload.ProxyType != nil {
			kind = string(*payload.ProxyType)
		}
		return validateForwardProxy(forwardProxy(kind, payload.ProxyHost, payload.ProxyPort, payload.ProxyUsername, payload.ProxyPassword))
	}
	return nil
}

func randomToken() (string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	return hex.EncodeToString(raw), nil
}

func dbTimestamp(value time.Time) string {
	return value.UTC().Format("2006-01-02 15:04:05.999999")
}

func parseDBTime(value string) (time.Time, error) {
	for _, layout := range []string{
		"2006-01-02 15:04:05.999999",
		"2006-01-02 15:04:05",
		time.RFC3339Nano,
		time.RFC3339,
	} {
		if parsed, err := time.Parse(layout, value); err == nil {
			return parsed.UTC(), nil
		}
	}
	return time.Time{}, fmt.Errorf("invalid timestamp")
}

func rollbackQuiet(tx *sql.Tx) {
	if tx != nil {
		_ = tx.Rollback()
	}
}

func defaultString(value string, fallback string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return fallback
	}
	return value
}

func defaultInt(value int, fallback int) int {
	if value <= 0 {
		return fallback
	}
	return value
}

func defaultFloat(value float64, fallback float64) float64 {
	if value <= 0 {
		return fallback
	}
	return value
}

func boolInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

func nullableInt64Ptr(value *int64) any {
	if value == nil || *value == 0 {
		return nil
	}
	return *value
}

func nullableInt64PtrIf(value *int64, ok bool) any {
	if !ok {
		return nil
	}
	return nullableInt64Ptr(value)
}

func nullableStringPtr(value *string, ok bool) any {
	if !ok || value == nil {
		return nil
	}
	return emptyStringAsNil(*value)
}

func nullableProxyType(value *NodeProxyType, ok bool) any {
	if !ok || value == nil {
		return nil
	}
	return emptyStringAsNil(strings.ToLower(string(*value)))
}

func emptyStringAsNil(value string) any {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return nil
	}
	return trimmed
}

func nullableJSON(value json.RawMessage) any {
	if len(value) == 0 || strings.TrimSpace(string(value)) == "" || strings.TrimSpace(string(value)) == "null" {
		return nil
	}
	return string(value)
}

func stringPtrFromNull(value sql.NullString) *string {
	if !value.Valid {
		return nil
	}
	trimmed := strings.TrimSpace(value.String)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func stringPtrValue(value *string) string {
	if value == nil {
		return ""
	}
	return strings.TrimSpace(*value)
}

func int64PtrFromNull(value sql.NullInt64) *int64 {
	if !value.Valid {
		return nil
	}
	return &value.Int64
}

func isMissingColumnError(err error) bool {
	if err == nil {
		return false
	}
	lower := strings.ToLower(err.Error())
	return strings.Contains(lower, "no such column") || strings.Contains(lower, "unknown column")
}
func isUniqueConstraint(err error) bool {
	if err == nil {
		return false
	}
	lower := strings.ToLower(err.Error())
	return strings.Contains(lower, "unique") || strings.Contains(lower, "duplicate")
}
