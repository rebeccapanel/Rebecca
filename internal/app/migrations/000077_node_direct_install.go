package migrations

import (
	"context"
	"database/sql"

	"github.com/pressly/goose/v3"
)

func init() {
	goose.AddNamedMigrationContext("000077_node_direct_install.go", func(ctx context.Context, tx *sql.Tx) error {
		_, err := AddColumnIfMissing(ctx, tx, activeDialect(), "node_control_transports", "direct_install_pending", "INTEGER NOT NULL DEFAULT 0")
		return err
	}, emptyDown)
}
