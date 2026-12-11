package nodecontroller

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"strings"

	"github.com/google/uuid"
)

// Each v2 spool emits one outstanding batch per kind. Its cursor can therefore
// deduplicate retries with one row per process namespace and usage kind.
func (r Repository) claimUsageBatch(ctx context.Context, tx *sql.Tx, nodeID int64, kind, batchID string) (bool, error) {
	if len(batchID) > 96 {
		return false, errors.New("usage batch identifier is too long")
	}
	key := "legacy." + batchID
	var sequence int64 = 1
	if parts := strings.Split(batchID, "."); len(parts) == 3 && parts[0] == "v2" {
		namespace, uuidErr := uuid.Parse(parts[1])
		ordinal, sequenceErr := strconv.ParseInt(parts[2], 10, 64)
		if uuidErr != nil || sequenceErr != nil || ordinal <= 0 {
			return false, errors.New("invalid versioned usage batch identifier")
		}
		key, sequence = "v2."+namespace.String(), ordinal
		var legacy int
		err := tx.QueryRowContext(ctx, `SELECT 1 FROM node_usage_receipts
			WHERE node_id=? AND kind=? AND batch_key=?`, nodeID, kind, "legacy."+batchID).Scan(&legacy)
		if err == nil {
			return false, nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return false, err
		}
	}
	insert := `INSERT INTO node_usage_receipts (node_id, kind, batch_key, sequence) VALUES (?, ?, ?, 0)`
	if r.dialect == "sqlite" {
		insert += " ON CONFLICT (node_id, kind, batch_key) DO NOTHING"
	} else {
		insert += " ON DUPLICATE KEY UPDATE batch_key = batch_key"
	}
	if _, err := tx.ExecContext(ctx, insert, nodeID, kind, key); err != nil {
		return false, err
	}
	res, err := tx.ExecContext(ctx, `UPDATE node_usage_receipts SET sequence=?
		WHERE node_id=? AND kind=? AND batch_key=? AND sequence < ?`, sequence, nodeID, kind, key, sequence)
	if err != nil {
		return false, err
	}
	count, err := res.RowsAffected()
	return count == 1, err
}
