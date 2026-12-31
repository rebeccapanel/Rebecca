package migrations

import (
	"context"
	"database/sql"

	"github.com/pressly/goose/v3"
)

func init() {
	goose.AddNamedMigrationContext("000091_freezes.go", up000091Freezes, emptyDown)
}

func up000091Freezes(ctx context.Context, tx *sql.Tx) error {
	if err := createTable(ctx, tx, activeDialect(), "freezes", `
CREATE TABLE freezes (
	id INTEGER PRIMARY KEY,
	scope VARCHAR(16) NOT NULL,
	service_id INTEGER NULL,
	mode VARCHAR(16) NOT NULL,
	started_at INTEGER NOT NULL,
	ends_at INTEGER NULL,
	ended_at INTEGER NULL,
	created_by INTEGER NULL,
	affected_users INTEGER NOT NULL DEFAULT 0,
	affected_admins INTEGER NOT NULL DEFAULT 0
)`, `
CREATE TABLE freezes (
	id BIGINT NOT NULL AUTO_INCREMENT,
	scope VARCHAR(16) NOT NULL,
	service_id BIGINT NULL,
	mode VARCHAR(16) NOT NULL,
	started_at BIGINT NOT NULL,
	ends_at BIGINT NULL,
	ended_at BIGINT NULL,
	created_by BIGINT NULL,
	affected_users BIGINT NOT NULL DEFAULT 0,
	affected_admins BIGINT NOT NULL DEFAULT 0,
	PRIMARY KEY (id)
)`); err != nil {
		return err
	}
	return createTable(ctx, tx, activeDialect(), "freeze_marks", `
CREATE TABLE freeze_marks (
	kind VARCHAR(8) NOT NULL,
	target_id INTEGER NOT NULL,
	set_at INTEGER NOT NULL,
	PRIMARY KEY (kind, target_id)
)`, `
CREATE TABLE freeze_marks (
	kind VARCHAR(8) NOT NULL,
	target_id BIGINT NOT NULL,
	set_at BIGINT NOT NULL,
	PRIMARY KEY (kind, target_id)
)`)
}
