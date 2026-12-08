package migrations

import (
	"context"
	"database/sql"

	"github.com/pressly/goose/v3"
)

func init() {
	goose.AddNamedMigrationContext("000073_subscription_revocation.go", up000073SubscriptionRevocation, emptyDown)
}

func up000073SubscriptionRevocation(ctx context.Context, tx *sql.Tx) error {
	dialect := activeDialect()
	for _, column := range []struct{ name, definition string }{
		{"credential_key", "VARCHAR(64) NULL"},
		{"subscription_token", "VARCHAR(255) NOT NULL DEFAULT ''"},
		{"subscription_revision", "BIGINT NOT NULL DEFAULT 0"},
	} {
		if err := addColumn(ctx, tx, dialect, "users", column.name, column.definition, column.definition); err != nil {
			return err
		}
	}
	if err := createTable(ctx, tx, dialect, "user_retired_subscription_keys",
		"CREATE TABLE user_retired_subscription_keys (fingerprint BLOB PRIMARY KEY NOT NULL)",
		"CREATE TABLE user_retired_subscription_keys (fingerprint BINARY(32) PRIMARY KEY NOT NULL)"); err != nil {
		return err
	}
	if NormalizeDialect(dialect) == "sqlite" {
		for _, query := range []string{
			"CREATE INDEX IF NOT EXISTS ix_users_normalized_credential_key ON users (REPLACE(LOWER(credential_key), '-', ''))",
			"CREATE INDEX IF NOT EXISTS ix_users_lower_subscription_token ON users (LOWER(subscription_token))",
		} {
			if _, err := tx.ExecContext(ctx, query); err != nil {
				return err
			}
		}
	}
	return nil
}
