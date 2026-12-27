package migrations

import (
	"context"
	"database/sql"

	"github.com/pressly/goose/v3"
)

func init() {
	goose.AddNamedMigrationContext("000088_drop_mux_template.go", up000088DropMuxTemplate, emptyDown)
}

func up000088DropMuxTemplate(ctx context.Context, tx *sql.Tx) error {
	if _, err := tx.ExecContext(ctx, `UPDATE subscription_settings
 SET template_defaults = JSON_REMOVE(template_defaults, '$.mux_template')
 WHERE JSON_VALID(template_defaults) AND template_defaults LIKE '%"mux_template"%'`); err != nil {
		return err
	}
	hasOverrides, err := HasColumn(ctx, tx, activeDialect(), "admins", "subscription_settings")
	if err != nil {
		return err
	}
	if hasOverrides {
		if _, err := tx.ExecContext(ctx, `UPDATE admins
 SET subscription_settings = JSON_REMOVE(subscription_settings, '$.mux_template', '$.template_defaults.mux_template')
 WHERE JSON_VALID(subscription_settings) AND subscription_settings LIKE '%"mux_template"%'`); err != nil {
			return err
		}
	}
	_, err = DropColumnIfExists(ctx, tx, activeDialect(), "subscription_settings", "mux_template")
	return err
}
