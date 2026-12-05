package migrations

import (
	"context"
	"database/sql"

	"github.com/pressly/goose/v3"
)

func init() {
	goose.AddNamedMigrationContext("000072_node_control_transport.go", up000072NodeControlTransport, emptyDown)
}

func up000072NodeControlTransport(ctx context.Context, tx *sql.Tx) error {
	_, err := tx.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS node_control_transports (
		node_id BIGINT NOT NULL PRIMARY KEY,
		desired_direction VARCHAR(20) NOT NULL,
		desired_generation BIGINT NOT NULL,
		active_direction VARCHAR(20) NOT NULL,
		active_generation BIGINT NOT NULL,
		activating_generation BIGINT NOT NULL DEFAULT 0,
		profile TEXT NOT NULL,
		certificate_fingerprint CHAR(64) NULL UNIQUE,
		identity_revoked INTEGER NOT NULL DEFAULT 0,
		last_error VARCHAR(255) NOT NULL DEFAULT ''
	)`)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS node_revoked_control_identities (
		certificate_fingerprint CHAR(64) NOT NULL PRIMARY KEY
	)`)
	return err
}
