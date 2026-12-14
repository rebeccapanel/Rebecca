package migrations

import (
	"context"
	"database/sql"

	"github.com/pressly/goose/v3"
)

func init() {
	goose.AddNamedMigrationContext("000079_node_control_settings.go", up000079NodeControlSettings, emptyDown)
}

func up000079NodeControlSettings(ctx context.Context, tx *sql.Tx) error {
	return addColumn(ctx, tx, activeDialect(), "settings", "node_control_settings", "TEXT NULL", "MEDIUMTEXT NULL")
}
