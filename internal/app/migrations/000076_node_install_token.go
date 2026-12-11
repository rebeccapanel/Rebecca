package migrations

import (
	"context"
	"database/sql"

	"github.com/pressly/goose/v3"
)

func init() {
	goose.AddNamedMigrationContext("000076_node_install_token.go", func(ctx context.Context, tx *sql.Tx) error {
		for _, col := range []struct{ name, definition string }{
			{"install_digest", "CHAR(64) NULL"},
			{"install_expiry", "BIGINT NOT NULL DEFAULT 0"},
			{"install_generation", "BIGINT NOT NULL DEFAULT 0"},
		} {
			if _, err := AddColumnIfMissing(ctx, tx, activeDialect(), "node_control_transports", col.name, col.definition); err != nil {
				return err
			}
		}
		return nil
	}, emptyDown)
}
