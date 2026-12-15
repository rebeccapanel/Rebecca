package migrations

import (
	"context"
	"database/sql"

	"github.com/pressly/goose/v3"
)

func init() {
	goose.AddNamedMigrationContext("000072_user_username_history.go", up000072UserUsernameHistory, emptyDown)
}

func up000072UserUsernameHistory(ctx context.Context, tx *sql.Tx) error {
	dialect := activeDialect()
	if err := addColumn(ctx, tx, dialect, "users", "runtime_username", "VARCHAR(34) NULL", "VARCHAR(34) NULL"); err != nil {
		return err
	}
	if err := addColumn(ctx, tx, dialect, "users", "username_claimed_at", "BIGINT NOT NULL DEFAULT 0", "BIGINT NOT NULL DEFAULT 0"); err != nil {
		return err
	}
	if NormalizeDialect(dialect) == "sqlite" {
		if _, err := tx.ExecContext(ctx, "CREATE INDEX IF NOT EXISTS ix_users_lower_username ON users (LOWER(username))"); err != nil {
			return err
		}
	}
	// The primary key also serializes concurrent attempts to claim a free name.
	if err := createTable(ctx, tx, dialect, "user_username_locks",
		"CREATE TABLE user_username_locks (username VARCHAR(34) PRIMARY KEY NOT NULL)",
		"CREATE TABLE user_username_locks (username VARCHAR(34) CHARACTER SET utf8mb4 COLLATE utf8mb4_bin PRIMARY KEY NOT NULL)"); err != nil {
		return err
	}
	return createTable(ctx, tx, dialect, "user_username_history", `
CREATE TABLE user_username_history (
	username VARCHAR(34) NOT NULL,
	user_id BIGINT NOT NULL,
	claimed_at BIGINT NOT NULL,
	released_at BIGINT NOT NULL,
	PRIMARY KEY (username, user_id, released_at)
)`, `
CREATE TABLE user_username_history (
	username VARCHAR(34) CHARACTER SET utf8mb4 COLLATE utf8mb4_bin NOT NULL,
	user_id BIGINT NOT NULL,
	claimed_at BIGINT NOT NULL,
	released_at BIGINT NOT NULL,
	PRIMARY KEY (username, user_id, released_at)
)`)
}
