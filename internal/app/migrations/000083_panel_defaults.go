package migrations

import (
	"context"
	"database/sql"

	"github.com/pressly/goose/v3"
)

func init() {
	goose.AddNamedMigrationContext("000083_panel_defaults.go", up000083PanelDefaults, emptyDown)
}

func up000083PanelDefaults(ctx context.Context, tx *sql.Tx) error {
	return createTable(ctx, tx, activeDialect(), "panel_defaults", `
CREATE TABLE panel_defaults (
	id INTEGER NOT NULL PRIMARY KEY,
	data TEXT NOT NULL,
	updated_at VARCHAR(32) NULL
)`, `
CREATE TABLE panel_defaults (
	id INT NOT NULL PRIMARY KEY,
	data LONGTEXT NOT NULL,
	updated_at VARCHAR(32) NULL
)`)
}
