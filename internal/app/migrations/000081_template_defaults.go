package migrations

import (
	"context"
	"database/sql"

	"github.com/pressly/goose/v3"
)

func init() {
	goose.AddNamedMigrationContext("000081_template_defaults.go", up000081TemplateDefaults, emptyDown)
}

func up000081TemplateDefaults(ctx context.Context, tx *sql.Tx) error {
	return addColumn(ctx, tx, activeDialect(), "subscription_settings", "template_defaults", "TEXT NULL", "")
}
