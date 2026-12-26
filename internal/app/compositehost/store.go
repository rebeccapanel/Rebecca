package compositehost

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
)

// Querier allows reads both inside the service transaction and from the pool.
type Querier interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

// Identity, order and mode belong to the relational columns, never to options.
type memberOptions struct {
	Pairs     []Pair   `json:"pairs,omitempty"`
	Addresses []string `json:"addresses,omitempty"`
	SNIs      []string `json:"snis,omitempty"`
}

// List returns an empty array when the service has no composite hosts.
func List(ctx context.Context, q Querier, serviceID int64) ([]Group, error) {
	byService, err := ListByService(ctx, q, []int64{serviceID})
	if err != nil {
		return nil, err
	}
	if groups := byService[serviceID]; groups != nil {
		return groups, nil
	}
	return []Group{}, nil
}

// ListByService reads groups and members in a single ordered snapshot. A nil
// filter includes all services, an empty slice includes none. Only services
// with groups appear in the result.
func ListByService(ctx context.Context, q Querier, serviceIDs []int64) (map[int64][]Group, error) {
	byService := make(map[int64][]Group)
	if serviceIDs != nil && len(serviceIDs) == 0 {
		return byService, nil
	}
	query := `
SELECT g.service_id, g.id, g.name, g.strategy, g.fallback_host_id, g.monitoring, g.show_members_in_xray, g.other_clients,
       m.host_id, m.mode, m.options
FROM service_composite_hosts g
LEFT JOIN service_composite_host_members m ON m.composite_id = g.id
`
	args := make([]any, len(serviceIDs))
	if len(serviceIDs) > 0 {
		query += "WHERE g.service_id IN (?" + strings.Repeat(",?", len(serviceIDs)-1) + ") "
		for i, id := range serviceIDs {
			args[i] = id
		}
	}
	query += "ORDER BY g.service_id, g.sort, g.id, m.sort, m.host_id"
	rows, err := q.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var serviceID int64
		var g Group
		var monitoring, options []byte
		var hostID sql.NullInt64
		var mode sql.NullString
		if err := rows.Scan(&serviceID, &g.ID, &g.Name, &g.Strategy, &g.FallbackHostID, &monitoring,
			&g.ShowMembersInXray, &g.OtherClients, &hostID, &mode, &options); err != nil {
			return nil, err
		}
		groups := byService[serviceID]
		if len(groups) == 0 || *groups[len(groups)-1].ID != *g.ID {
			if err := json.Unmarshal(monitoring, &g.Monitoring); err != nil {
				return nil, fmt.Errorf("composite host %d monitoring: %w", *g.ID, err)
			}
			g.Members = []Member{}
			groups = append(groups, g)
			byService[serviceID] = groups
		}
		if hostID.Valid {
			var opts memberOptions
			if err := json.Unmarshal(options, &opts); err != nil {
				return nil, fmt.Errorf("composite host %d member %d options: %w", *g.ID, hostID.Int64, err)
			}
			group := &groups[len(groups)-1]
			group.Members = append(group.Members, Member{
				HostID: hostID.Int64, Mode: mode.String,
				Pairs: opts.Pairs, Addresses: opts.Addresses, SNIs: opts.SNIs,
			})
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return byService, nil
}

// ReplaceTx validates against the service's final host assignments before
// writing. Pass an empty slice to clear groups. Roll back the transaction on error.
func ReplaceTx(ctx context.Context, tx *sql.Tx, serviceID int64, groups []Group, hosts map[int64]HostOptions) error {
	// MySQL can report zero affected rows for an unchanged UPDATE. Check
	// ownership separately before using a supplied ID to insert memberships.
	var existing map[int64]struct{}
	var err error
	if len(groups) > 0 {
		existing, err = serviceGroupIDs(ctx, tx, serviceID)
		if err != nil {
			return err
		}
	}
	groups, err = Normalize(groups, hosts, existing)
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM service_composite_host_members
WHERE composite_id IN (SELECT id FROM service_composite_hosts WHERE service_id = ?)`, serviceID); err != nil {
		return err
	}
	if len(groups) == 0 {
		_, err := tx.ExecContext(ctx, `DELETE FROM service_composite_hosts WHERE service_id = ?`, serviceID)
		return err
	}

	for i, g := range groups {
		if g.ID != nil {
			delete(existing, *g.ID)
		}
		if err := writeGroup(ctx, tx, serviceID, i, g); err != nil {
			return fmt.Errorf("composite_hosts[%d]: %w", i, err)
		}
	}
	for id := range existing {
		if _, err := tx.ExecContext(ctx, `DELETE FROM service_composite_hosts WHERE service_id = ? AND id = ?`, serviceID, id); err != nil {
			return err
		}
	}
	return nil
}

func serviceGroupIDs(ctx context.Context, tx *sql.Tx, serviceID int64) (map[int64]struct{}, error) {
	rows, err := tx.QueryContext(ctx, `SELECT id FROM service_composite_hosts WHERE service_id = ?`, serviceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ids := make(map[int64]struct{})
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids[id] = struct{}{}
	}
	return ids, rows.Err()
}

func writeGroup(ctx context.Context, tx *sql.Tx, serviceID int64, sort int, g Group) error {
	monitoring, err := json.Marshal(g.Monitoring)
	if err != nil {
		return err
	}
	var id int64
	if g.ID == nil {
		result, err := tx.ExecContext(ctx, `INSERT INTO service_composite_hosts
(service_id, name, sort, strategy, fallback_host_id, monitoring, show_members_in_xray, other_clients)
VALUES (?, ?, ?, ?, ?, ?, ?, ?)`, serviceID, g.Name, sort, g.Strategy, g.FallbackHostID, string(monitoring), g.ShowMembersInXray, g.OtherClients)
		if err != nil {
			return err
		}
		id, err = result.LastInsertId()
		if err != nil {
			return err
		}
	} else {
		id = *g.ID
		if _, err := tx.ExecContext(ctx, `UPDATE service_composite_hosts
SET name = ?, sort = ?, strategy = ?, fallback_host_id = ?, monitoring = ?, show_members_in_xray = ?, other_clients = ?
WHERE service_id = ? AND id = ?`, g.Name, sort, g.Strategy, g.FallbackHostID, string(monitoring), g.ShowMembersInXray, g.OtherClients, serviceID, id); err != nil {
			return err
		}
	}
	for i, m := range g.Members {
		options, err := json.Marshal(memberOptions{Pairs: m.Pairs, Addresses: m.Addresses, SNIs: m.SNIs})
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO service_composite_host_members
(composite_id, host_id, sort, mode, options) VALUES (?, ?, ?, ?, ?)`, id, m.HostID, i, m.Mode, string(options)); err != nil {
			return fmt.Errorf("members[%d]: %w", i, err)
		}
	}
	return nil
}
