package migrations

import (
	"context"
	"database/sql"
	"encoding/json"

	"github.com/pressly/goose/v3"
)

const (
	v2rayNGRoutingPattern       = `(?i)^v2rayng/\d+\.\d+`
	v2rayNGLegacyRoutingPattern = `(?i)^v2rayng/(1\.|2\.[0-2]\.)`
)

func init() {
	goose.AddNamedMigrationContext("000084_xray_json_format.go", up000084XrayJSONFormat, emptyDown)
}

func up000084XrayJSONFormat(ctx context.Context, tx *sql.Tx) error {
	if err := addColumn(ctx, tx, activeDialect(), "subscription_settings", "xray_json_format", "TEXT NOT NULL DEFAULT 'flat'", "VARCHAR(16) NOT NULL DEFAULT 'flat'"); err != nil {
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
		if updated, ok := addLegacyV2rayNGRule(raw.String); ok {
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

func addLegacyV2rayNGRule(raw string) (string, bool) {
	var rules []map[string]string
	if err := json.Unmarshal([]byte(raw), &rules); err != nil {
		return "", false
	}
	at := -1
	for index, rule := range rules {
		if rule["pattern"] == v2rayNGLegacyRoutingPattern {
			return "", false
		}
		if at < 0 && rule["pattern"] == v2rayNGRoutingPattern && rule["result"] == "v2ray-json" {
			at = index
		}
	}
	if at < 0 {
		return "", false
	}
	legacy := map[string]string{"pattern": v2rayNGLegacyRoutingPattern, "result": "v2ray-json-legacy"}
	rules = append(rules[:at], append([]map[string]string{legacy}, rules[at:]...)...)
	encoded, err := json.Marshal(rules)
	if err != nil {
		return "", false
	}
	return string(encoded), true
}
