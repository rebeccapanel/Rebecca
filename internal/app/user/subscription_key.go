package user

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"net/http"
	"strings"
)

// UUID credentials can be supplied with or without dashes. Imported
// subscription tokens retain their original format and ignore letter case.
func subscriptionKeyFingerprint(key string) [sha256.Size]byte {
	if normalized, ok := normalizeSubscriptionKey(key); ok {
		return sha256.Sum256([]byte(normalized))
	}
	return sha256.Sum256([]byte(strings.ToLower(strings.TrimSpace(key))))
}

func (r Repository) retireSubscriptionKeysTx(ctx context.Context, tx *sql.Tx, keys ...string) error {
	query := "INSERT INTO user_retired_subscription_keys (fingerprint) VALUES (?) ON CONFLICT(fingerprint) DO NOTHING"
	if r.dialect == "mysql" || r.dialect == "mariadb" {
		query = "INSERT INTO user_retired_subscription_keys (fingerprint) VALUES (?) ON DUPLICATE KEY UPDATE fingerprint = fingerprint"
	}
	for _, key := range keys {
		if strings.TrimSpace(key) == "" {
			continue
		}
		fingerprint := subscriptionKeyFingerprint(key)
		if _, err := tx.ExecContext(ctx, query, fingerprint[:]); err != nil {
			return err
		}
	}
	return nil
}

func (r Repository) subscriptionUserByKey(ctx context.Context, username, key string) (UserDetail, error) {
	key = strings.TrimSpace(key)
	if key == "" {
		return UserDetail{}, clientError(http.StatusNotFound, "Not Found")
	}
	fingerprint := subscriptionKeyFingerprint(key)
	normalized, validCredential := normalizeSubscriptionKey(key)
	if !validCredential {
		normalized = ""
	}
	// Include deleted accounts while checking uniqueness: an old link must
	// never become a valid link for a different account.
	rows, err := r.db.QueryContext(ctx, `
SELECT u.id FROM users u
WHERE ((? != '' AND REPLACE(LOWER(u.credential_key), '-', '') = ?) OR LOWER(u.subscription_token) = LOWER(?))
  AND NOT EXISTS (SELECT 1 FROM user_retired_subscription_keys WHERE fingerprint = ?)
LIMIT 2`, normalized, normalized, key, fingerprint[:])
	if err != nil {
		return UserDetail{}, err
	}
	ids, err := scanSubscriptionUserIDs(rows)
	if err != nil {
		return UserDetail{}, err
	}
	if len(ids) != 1 {
		return UserDetail{}, clientError(http.StatusNotFound, "Not Found")
	}
	user, err := r.subscriptionUserByID(ctx, ids[0])
	if err != nil {
		return UserDetail{}, err
	}
	// Recheck the secret after loading the account in case it rotated
	// between the owner lookup and detail read.
	storedCredential, validStored := normalizeSubscriptionKey(user.CredentialKey)
	credentialMatches := validCredential && validStored && normalized == storedCredential
	tokenMatches := strings.EqualFold(strings.TrimSpace(user.Subadress), key)
	if !credentialMatches && !tokenMatches {
		return UserDetail{}, clientError(http.StatusNotFound, "Not Found")
	}
	name := strings.ToLower(strings.TrimSpace(username))
	if name != "" && !strings.EqualFold(name, user.Username) {
		var exists int
		err := r.db.QueryRowContext(ctx, "SELECT 1 FROM user_username_history WHERE username = ? AND user_id = ? LIMIT 1", name, user.ID).Scan(&exists)
		if err == sql.ErrNoRows {
			return UserDetail{}, clientError(http.StatusNotFound, "Not Found")
		}
		if err != nil {
			return UserDetail{}, err
		}
	}
	return user, nil
}
