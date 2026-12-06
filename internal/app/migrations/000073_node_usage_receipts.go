package migrations

import (
	"context"
	"database/sql"

	"github.com/pressly/goose/v3"
)

func init() {
	goose.AddNamedMigrationContext("000073_node_usage_receipts.go", up000073NodeUsageReceipts, emptyDown)
}

func up000073NodeUsageReceipts(ctx context.Context, tx *sql.Tx) error {
	if _, err := tx.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS node_usage_receipts (
		node_id BIGINT NOT NULL,
		kind VARCHAR(8) NOT NULL,
		batch_key VARCHAR(120) NOT NULL,
		sequence BIGINT NOT NULL,
		PRIMARY KEY (node_id, kind, batch_key)
	)`); err != nil {
		return err
	}
	prefix := "'legacy.' || batch_id"
	insert := "INSERT OR IGNORE"
	if activeDialect() != "sqlite" {
		prefix = "CONCAT('legacy.', batch_id)"
		insert = "INSERT IGNORE"
	}
	for _, kind := range []string{"user", "outbound"} {
		table := "node_usage_" + kind + "_queue"
		if _, err := tx.ExecContext(ctx, insert+` INTO node_usage_receipts (node_id, kind, batch_key, sequence)
			SELECT DISTINCT node_id, ?, `+prefix+`, 1 FROM `+table, kind); err != nil {
			return err
		}
	}
	return nil
}
