package migrations

import (
	"context"
	"database/sql"

	"github.com/pressly/goose/v3"
)

func init() {
	goose.AddNamedMigrationContext("000085_service_composite_hosts.go", up000085ServiceCompositeHosts, emptyDown)
}

func up000085ServiceCompositeHosts(ctx context.Context, tx *sql.Tx) error {
	dialect := activeDialect()
	// Service edits and snapshot restores temporarily delete service_hosts
	// and hosts. Only services and composites own these rows.
	if err := createTable(ctx, tx, dialect, "service_composite_hosts", `
CREATE TABLE service_composite_hosts (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	service_id INTEGER NOT NULL,
	name VARCHAR(256) NOT NULL,
	sort INTEGER NOT NULL DEFAULT 0,
	strategy VARCHAR(16) NOT NULL,
	fallback_host_id INTEGER NULL,
	monitoring TEXT NOT NULL,
	show_members_in_xray INTEGER NOT NULL DEFAULT 0,
	other_clients VARCHAR(16) NOT NULL DEFAULT 'expand',
	FOREIGN KEY(service_id) REFERENCES services(id) ON DELETE CASCADE
)`, `
CREATE TABLE service_composite_hosts (
	id BIGINT NOT NULL AUTO_INCREMENT,
	service_id INTEGER NOT NULL,
	name VARCHAR(256) NOT NULL,
	sort INTEGER NOT NULL DEFAULT 0,
	strategy VARCHAR(16) NOT NULL,
	fallback_host_id INTEGER NULL,
	monitoring LONGTEXT NOT NULL,
	show_members_in_xray BOOLEAN NOT NULL DEFAULT 0,
	other_clients VARCHAR(16) NOT NULL DEFAULT 'expand',
	PRIMARY KEY (id),
	FOREIGN KEY(service_id) REFERENCES services(id) ON DELETE CASCADE
)`); err != nil {
		return err
	}
	if err := createTable(ctx, tx, dialect, "service_composite_host_members", `
CREATE TABLE service_composite_host_members (
	composite_id INTEGER NOT NULL,
	host_id INTEGER NOT NULL,
	sort INTEGER NOT NULL DEFAULT 0,
	mode VARCHAR(16) NOT NULL,
	options TEXT NOT NULL,
	PRIMARY KEY (composite_id, host_id),
	FOREIGN KEY(composite_id) REFERENCES service_composite_hosts(id) ON DELETE CASCADE
)`, `
CREATE TABLE service_composite_host_members (
	composite_id BIGINT NOT NULL,
	host_id INTEGER NOT NULL,
	sort INTEGER NOT NULL DEFAULT 0,
	mode VARCHAR(16) NOT NULL,
	options LONGTEXT NOT NULL,
	PRIMARY KEY (composite_id, host_id),
	FOREIGN KEY(composite_id) REFERENCES service_composite_hosts(id) ON DELETE CASCADE
)`); err != nil {
		return err
	}
	if err := createIndex(ctx, tx, dialect, "service_composite_hosts", "ix_service_composite_hosts_service_sort_id", []string{"service_id", "sort", "id"}, false); err != nil {
		return err
	}
	if err := createIndex(ctx, tx, dialect, "service_composite_host_members", "ix_service_composite_host_members_sort", []string{"composite_id", "sort", "host_id"}, false); err != nil {
		return err
	}
	return createIndex(ctx, tx, dialect, "service_composite_host_members", "ix_service_composite_host_members_host", []string{"host_id", "composite_id"}, false)
}
