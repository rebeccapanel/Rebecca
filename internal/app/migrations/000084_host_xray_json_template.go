package migrations

import (
	"context"
	"database/sql"

	"github.com/pressly/goose/v3"
)

func init() {
	goose.AddNamedMigrationContext("000084_host_xray_json_template.go", up000084HostXrayJSONTemplate, emptyDown)
}

func up000084HostXrayJSONTemplate(ctx context.Context, tx *sql.Tx) error {
	return addColumn(ctx, tx, activeDialect(), "hosts", "xray_json_template", "JSON NULL", "TEXT NULL")
}
