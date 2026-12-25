package migrations

import (
	"context"
	"database/sql"

	"github.com/pressly/goose/v3"
)

func init() {
	goose.AddNamedMigrationContext("000085_host_xray_json_template.go", up000085HostXrayJSONTemplate, emptyDown)
}

func up000085HostXrayJSONTemplate(ctx context.Context, tx *sql.Tx) error {
	// Early builds of the host template branch used version 84. On those
	// databases Goose skips the upstream Xray format migration.
	hasFormat, err := HasColumn(ctx, tx, activeDialect(), "subscription_settings", "xray_json_format")
	if err != nil {
		return err
	}
	if !hasFormat {
		if err := up000084XrayJSONFormat(ctx, tx); err != nil {
			return err
		}
	}
	return addColumn(ctx, tx, activeDialect(), "hosts", "xray_json_template", "TEXT NULL", "JSON NULL")
}
