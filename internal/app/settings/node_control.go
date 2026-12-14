package settings

import (
	"context"
	"database/sql"
	"encoding/json"
)

type NodeControlInput struct {
	Enabled     bool   `json:"enabled"`
	Mode        string `json:"mode"`
	PrimaryHost string `json:"primary_host"`
	CustomHost  string `json:"custom_host"`
	PublicPort  int    `json:"public_port"`
	ListenPort  int    `json:"listen_port"`
	BindHost    string `json:"bind_host"`
	Certificate string `json:"certificate"`
	Revision    uint64 `json:"revision"`
}

// NodeControlSettings stores the resolved route and the trust already installed
// on agents. Automatic detection is only used when choosing a new route.
type NodeControlSettings struct {
	NodeControlInput
	Endpoint       string `json:"endpoint"`
	CertificateID  string `json:"certificate_id"`
	TrustPEM       string `json:"trust_pem"`
	StateKeyDigest string `json:"state_key_digest"`
}

func (r Repository) NodeControlSettings(ctx context.Context) (NodeControlSettings, error) {
	var raw sql.NullString
	var settings NodeControlSettings
	err := r.db.QueryRowContext(ctx, `SELECT node_control_settings FROM settings WHERE id=1`).Scan(&raw)
	if err != nil {
		return settings, err
	}
	if raw.Valid {
		err = json.Unmarshal([]byte(raw.String), &settings)
	}
	return settings, err
}

func (r Repository) SaveNodeControlSettings(ctx context.Context, cfg NodeControlSettings) error {
	raw, err := json.Marshal(cfg)
	if err != nil {
		return err
	}
	_, err = r.db.ExecContext(ctx, `UPDATE settings SET node_control_settings=? WHERE id=1`, string(raw))
	return err
}
