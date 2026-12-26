package migrations

import (
	"context"
	"database/sql"

	"github.com/pressly/goose/v3"
)

func init() {
	goose.AddNamedMigrationContext("000087_drop_v2ray_settings_template.go", up000087DropV2RaySettingsTemplate, emptyDown)
}

func up000087DropV2RaySettingsTemplate(ctx context.Context, tx *sql.Tx) error {
	if _, err := tx.ExecContext(ctx, `UPDATE subscription_settings
 SET template_defaults = JSON_REMOVE(template_defaults, '$.v2ray_settings_template')
 WHERE JSON_VALID(template_defaults) AND template_defaults LIKE '%"v2ray_settings_template"%'`); err != nil {
		return err
	}
	hasOverrides, err := HasColumn(ctx, tx, activeDialect(), "admins", "subscription_settings")
	if err != nil {
		return err
	}
	if hasOverrides {
		if _, err := tx.ExecContext(ctx, `UPDATE admins
 SET subscription_settings = JSON_REMOVE(subscription_settings, '$.v2ray_settings_template', '$.template_defaults.v2ray_settings_template')
 WHERE JSON_VALID(subscription_settings) AND subscription_settings LIKE '%"v2ray_settings_template"%'`); err != nil {
			return err
		}
	}
	_, err = DropColumnIfExists(ctx, tx, activeDialect(), "subscription_settings", "v2ray_settings_template")
	return err
}
