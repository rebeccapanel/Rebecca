package migrations

import (
	"context"
	"database/sql"
	"encoding/json"
	"strings"

	"github.com/pressly/goose/v3"
)

func init() {
	goose.AddNamedMigrationContext("000090_rebconnect_subscription.go", up000090RebConnectSubscription, emptyDown)
}

func up000090RebConnectSubscription(ctx context.Context, tx *sql.Tx) error {
	const definition = "VARCHAR(255) NOT NULL DEFAULT 'v2ray/default.json'"
	if err := addColumn(ctx, tx, activeDialect(), "subscription_settings", "rebconnect_subscription_template", definition, definition); err != nil {
		return err
	}
	rows, err := tx.QueryContext(ctx, `SELECT id, client_routing_rules FROM subscription_settings`)
	if err != nil {
		return err
	}
	updates := map[int64]string{}
	for rows.Next() {
		var id int64
		var raw sql.NullString
		if err := rows.Scan(&id, &raw); err != nil {
			rows.Close()
			return err
		}
		if updated, ok := addRebConnectRule(raw.String); ok {
			updates[id] = updated
		}
	}
	if err := rows.Close(); err != nil {
		return err
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for id, rules := range updates {
		if _, err := tx.ExecContext(ctx, `UPDATE subscription_settings SET client_routing_rules = ? WHERE id = ?`, rules, id); err != nil {
			return err
		}
	}
	return nil
}

func addRebConnectRule(raw string) (string, bool) {
	var rules []map[string]string
	if err := json.Unmarshal([]byte(raw), &rules); err != nil || len(rules) == 0 {
		return "", false
	}
	for _, rule := range rules {
		if strings.Contains(strings.ToLower(rule["pattern"]), "rebconnect") {
			return "", false
		}
	}
	rules = append([]map[string]string{{"pattern": `(?i)^rebconnect`, "result": "rebconnect"}}, rules...)
	encoded, err := json.Marshal(rules)
	if err != nil {
		return "", false
	}
	return string(encoded), true
}
