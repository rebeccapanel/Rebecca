package migrations

import (
	"context"
	"database/sql"

	"github.com/pressly/goose/v3"
)

func init() {
	goose.AddNamedMigrationContext("000082_subscription_announce.go", up000082SubscriptionAnnounce, emptyDown)
}

func up000082SubscriptionAnnounce(ctx context.Context, tx *sql.Tx) error {
	dialect := activeDialect()
	for _, item := range []struct {
		column string
		sqlite string
		mysql  string
	}{
		{"subscription_announce", "VARCHAR(128) NULL", ""},
		{"subscription_announce_url", "VARCHAR(512) NULL", ""},
	} {
		if err := addColumn(ctx, tx, dialect, "subscription_settings", item.column, item.sqlite, item.mysql); err != nil {
			return err
		}
	}
	return nil
}
