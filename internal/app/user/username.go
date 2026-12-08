package user

import (
	"context"
	"database/sql"
	"net/http"
	"strings"
	"time"
)

// UserTarget uses a stable ID for new operations, or a name for legacy callers.
type UserTarget struct {
	ID       int64
	Username string
}

type usernameQuerier interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

const reassignedUsername = "Username has been reassigned. Use the user ID."

// Legacy targets can use an old name until a different account claims it.
// Deleted accounts still count as former owners, even after their name is reused.
func legacyUserID(ctx context.Context, db usernameQuerier, username string) (int64, error) {
	ids, err := legacyUserIDs(ctx, db, []string{username})
	if err != nil {
		return 0, err
	}
	return ids[0], nil
}

func legacyUserIDs(ctx context.Context, db usernameQuerier, usernames []string) ([]int64, error) {
	if len(usernames) == 0 {
		return nil, nil
	}
	names := make([]string, len(usernames))
	for i, username := range usernames {
		names[i] = strings.ToLower(strings.TrimSpace(username))
	}
	marks := placeholders(len(names))
	args := append(stringArgs(names), stringArgs(names)...)
	rows, err := db.QueryContext(ctx, `
SELECT LOWER(u.username), u.id, u.status FROM users u WHERE LOWER(u.username) IN (`+marks+`)
UNION ALL
SELECT h.username, h.user_id, COALESCE(u.status, 'deleted') FROM user_username_history h
LEFT JOIN users u ON u.id = h.user_id WHERE h.username IN (`+marks+`)`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	owners := make(map[string]int64, len(names))
	active := make(map[string]int64, len(names))
	for rows.Next() {
		var name, status string
		var id int64
		if err := rows.Scan(&name, &id, &status); err != nil {
			return nil, err
		}
		if owner := owners[name]; owner != 0 && owner != id {
			return nil, clientError(http.StatusConflict, reassignedUsername)
		}
		owners[name] = id
		if status != string(UserStatusDeleted) {
			active[name] = id
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	// Include zero for missing names so an explicit filter never becomes all users.
	ids := make([]int64, 0, len(names))
	for _, name := range names {
		ids = append(ids, active[name])
	}
	return ids, nil
}

func (r Repository) beginUsernameMutation(ctx context.Context) (*sql.Tx, error) {
	var options *sql.TxOptions
	if r.dialect == "mysql" || r.dialect == "mariadb" {
		// After acquiring a name lock, availability must see the latest
		// committed owner without locking every user scanned by LOWER().
		options = &sql.TxOptions{Isolation: sql.LevelReadCommitted}
	}
	return r.db.BeginTx(ctx, options)
}

func (r Repository) lockUsernameTx(ctx context.Context, tx *sql.Tx, username string) error {
	statement := "INSERT INTO user_username_locks (username) VALUES (?) ON CONFLICT(username) DO NOTHING"
	if r.dialect == "mysql" || r.dialect == "mariadb" {
		statement = "INSERT INTO user_username_locks (username) VALUES (?) ON DUPLICATE KEY UPDATE username = username"
	}
	_, err := tx.ExecContext(ctx, statement, strings.ToLower(username))
	return err
}

func (r Repository) rememberUsernameTx(ctx context.Context, tx *sql.Tx, existing existingUserRow, username string) error {
	if err := r.ensureUsernameAvailableTx(ctx, tx, username, existing.ID); err != nil {
		return err
	}
	if strings.EqualFold(existing.Username, username) {
		_, err := tx.ExecContext(ctx, `
UPDATE users SET runtime_username = COALESCE(runtime_username, ?), username = ? WHERE id = ?`,
			existing.Username, username, existing.ID)
		return err
	}
	claimedAt := time.Now().UnixNano()
	_, err := tx.ExecContext(ctx, `
INSERT INTO user_username_history (username, user_id, claimed_at, released_at)
SELECT ?, id, username_claimed_at, ? FROM users WHERE id = ?`,
		strings.ToLower(existing.Username), claimedAt, existing.ID)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `
UPDATE users SET runtime_username = COALESCE(runtime_username, ?), username = ?, username_claimed_at = ? WHERE id = ?`,
		existing.Username, username, claimedAt, existing.ID)
	return err
}

// Legacy token formats round their issuance time to seconds in either
// direction. Match every plausible owner and reject ambiguous assignments.
func (r Repository) subscriptionUserIDAt(ctx context.Context, username string, issuedAt time.Time) (int64, error) {
	name := strings.ToLower(strings.TrimSpace(username))
	rows, err := r.db.QueryContext(ctx, `
SELECT u.id, u.username_claimed_at, 0, u.created_at, u.last_status_change, u.status
FROM users u WHERE LOWER(u.username) = ?
UNION ALL
SELECT h.user_id, h.claimed_at, h.released_at, u.created_at, NULL, COALESCE(u.status, 'deleted')
FROM user_username_history h LEFT JOIN users u ON u.id = h.user_id
WHERE h.username = ? AND h.released_at > ?`, name, name, issuedAt.Add(-time.Second).UnixNano())
	if err != nil {
		return 0, err
	}
	defer rows.Close()

	earliest := issuedAt.Add(-time.Second).UnixNano()
	latest := issuedAt.Add(time.Second).UnixNano()
	var owner int64
	for rows.Next() {
		var id, claimedAt, releasedAt int64
		var createdAt, statusChangedAt any
		var status string
		if err := rows.Scan(&id, &claimedAt, &releasedAt, &createdAt, &statusChangedAt, &status); err != nil {
			return 0, err
		}
		if created, ok := parseDBTime(dbTimeString(createdAt)); ok && claimedAt == 0 {
			claimedAt = created.UnixNano()
		}
		if releasedAt == 0 && status == string(UserStatusDeleted) {
			if deleted, ok := parseDBTime(dbTimeString(statusChangedAt)); ok {
				releasedAt = deleted.Add(time.Second).UnixNano()
			}
		}
		if claimedAt >= latest || (releasedAt != 0 && releasedAt <= earliest) {
			continue
		}
		if owner != 0 && owner != id {
			return 0, clientError(http.StatusNotFound, "Not Found")
		}
		owner = id
	}
	if err := rows.Err(); err != nil {
		return 0, err
	}
	if owner == 0 {
		return 0, clientError(http.StatusNotFound, "Not Found")
	}
	return owner, nil
}
