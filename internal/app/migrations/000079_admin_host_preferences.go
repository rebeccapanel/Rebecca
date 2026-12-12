package migrations

import (
	"context"
	"database/sql"

	"github.com/pressly/goose/v3"
)

func init() {
	goose.AddNamedMigrationContext("000079_admin_host_preferences.go", up000079AdminHostPreferences, emptyDown)
}

func up000079AdminHostPreferences(ctx context.Context, tx *sql.Tx) error {
	return createTable(ctx, tx, activeDialect(), "admin_host_preferences", `
CREATE TABLE admin_host_preferences (
	admin_id INTEGER NOT NULL,
	host_id INTEGER NOT NULL,
	remark VARCHAR(256) NULL,
	sort INTEGER NOT NULL DEFAULT 0,
	enabled BOOLEAN NOT NULL DEFAULT 1,
	PRIMARY KEY (admin_id, host_id),
	FOREIGN KEY(admin_id) REFERENCES admins(id) ON DELETE CASCADE,
	FOREIGN KEY(host_id) REFERENCES hosts(id) ON DELETE CASCADE
)`, "")
}
