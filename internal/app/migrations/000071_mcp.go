package migrations

import (
	"context"
	"database/sql"

	"github.com/pressly/goose/v3"
)

func init() {
	goose.AddNamedMigrationContext("000071_mcp.go", up000071MCP, emptyDown)
}

func up000071MCP(ctx context.Context, tx *sql.Tx) error {
	dialect := NormalizeDialect(activeDialect())
	if err := createTable(ctx, tx, dialect, "mcp_settings", `
CREATE TABLE mcp_settings (
	id INTEGER PRIMARY KEY,
	data TEXT NOT NULL,
	updated_at INTEGER NOT NULL
)`, `
CREATE TABLE mcp_settings (
	id BIGINT NOT NULL,
	data MEDIUMTEXT NOT NULL,
	updated_at BIGINT NOT NULL,
	PRIMARY KEY (id)
)`); err != nil {
		return err
	}
	if err := createTable(ctx, tx, dialect, "mcp_memories", `
CREATE TABLE mcp_memories (
	id INTEGER PRIMARY KEY,
	title VARCHAR(160) NOT NULL,
	content TEXT NOT NULL,
	updated_at INTEGER NOT NULL
)`, `
CREATE TABLE mcp_memories (
	id BIGINT NOT NULL AUTO_INCREMENT,
	title VARCHAR(160) NOT NULL,
	content TEXT NOT NULL,
	updated_at BIGINT NOT NULL,
	PRIMARY KEY (id)
)`); err != nil {
		return err
	}
	if err := createTable(ctx, tx, dialect, "mcp_tokens", `
CREATE TABLE mcp_tokens (
	id INTEGER PRIMARY KEY,
	admin_id INTEGER NOT NULL,
	name VARCHAR(64) NOT NULL,
	token_hash VARCHAR(64) NOT NULL,
	hint VARCHAR(8) NOT NULL,
	created_at INTEGER NOT NULL,
	last_used_at INTEGER,
	expires_at INTEGER
)`, `
CREATE TABLE mcp_tokens (
	id BIGINT NOT NULL AUTO_INCREMENT,
	admin_id BIGINT NOT NULL,
	name VARCHAR(64) NOT NULL,
	token_hash VARCHAR(64) NOT NULL,
	hint VARCHAR(8) NOT NULL,
	created_at BIGINT NOT NULL,
	last_used_at BIGINT NULL,
	expires_at BIGINT NULL,
	PRIMARY KEY (id)
)`); err != nil {
		return err
	}
	return createIndex(ctx, tx, dialect, "mcp_tokens", "ux_mcp_tokens_hash", []string{"token_hash"}, true)
}
