package xrayconfig

import (
	"context"
	"database/sql"
)

// BeginConfigRead keeps related queries on a single snapshot without taking
// the locks used by editors. SQLite pins a snapshot at the first read.
func BeginConfigRead(ctx context.Context, db *sql.DB, dialect string) (*sql.Tx, error) {
	opts := &sql.TxOptions{ReadOnly: true}
	if dialect == "mysql" || dialect == "mariadb" {
		opts.Isolation = sql.LevelRepeatableRead
	}
	return db.BeginTx(ctx, opts)
}

// LockConfigReadTx lets independent services be edited concurrently while
// keeping their host, inbound and port definitions stable through commit.
// Lock before the first consistent read. Under InnoDB REPEATABLE READ a
// snapshot taken before waiting would still see the previous definitions.
func LockConfigReadTx(ctx context.Context, tx *sql.Tx, dialect string) error {
	return lockConfigTx(ctx, tx, dialect, "LOCK IN SHARE MODE")
}

// BeginConfigWrite takes the exclusive side of LockConfigReadTx. Changes
// to different hosts or nodes can affect the same group's outbound limit.
func BeginConfigWrite(ctx context.Context, db *sql.DB, dialect string) (*sql.Tx, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	if err := lockConfigTx(ctx, tx, dialect, "FOR UPDATE"); err != nil {
		_ = tx.Rollback()
		return nil, err
	}
	return tx, nil
}

func lockConfigTx(ctx context.Context, tx *sql.Tx, dialect, mode string) error {
	if dialect != "mysql" && dialect != "mariadb" {
		return nil
	}
	// Migration 11 seeds the master row even on installations using only
	// custom node configs. Use a host if the master has not been seeded.
	var id int64
	err := tx.QueryRowContext(ctx, "SELECT id FROM xray_config WHERE id = 1 "+mode).Scan(&id)
	if err == sql.ErrNoRows {
		err = tx.QueryRowContext(ctx, "SELECT id FROM hosts ORDER BY id LIMIT 1 "+mode).Scan(&id)
		if err == sql.ErrNoRows {
			return nil // No host can be selected yet.
		}
	}
	return err
}
