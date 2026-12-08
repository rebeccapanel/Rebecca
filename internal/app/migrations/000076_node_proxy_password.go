package migrations

import (
	"context"
	"database/sql"

	"github.com/pressly/goose/v3"
)

func init() {
	goose.AddNamedMigrationContext("000076_node_proxy_password.go", func(ctx context.Context, tx *sql.Tx) error {
		_, err := AddColumnIfMissing(ctx, tx, activeDialect(), "nodes", "proxy_password_sealed", "TEXT NULL")
		return err
	}, emptyDown)
}
