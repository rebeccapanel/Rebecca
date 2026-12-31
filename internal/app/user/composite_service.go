package user

import (
	"context"
	"database/sql"
	"fmt"
	"maps"
	"slices"

	"github.com/rebeccapanel/rebecca/internal/app/compositehost"
)

// ReplaceCompositeHostsTx validates against the final service assignment.
// Replacing groups never writes service_hosts or changes node permissions.
func ReplaceCompositeHostsTx(ctx context.Context, tx *sql.Tx, serviceID int64, groups []compositehost.Group) error {
	if len(groups) == 0 {
		return compositehost.ReplaceTx(ctx, tx, serviceID, groups, nil)
	}
	options, err := compositeOptionsTx(ctx, tx, map[int64][]compositehost.Group{serviceID: groups})
	if err != nil {
		return err
	}
	return compositehost.ReplaceTx(ctx, tx, serviceID, groups, options[serviceID])
}

// CompositeHostConflict identifies the service whose group would break.
// Host editors can have access to a host but not to every service using it.
type CompositeHostConflict struct {
	ServiceID int64
	cause     error
}

func (e *CompositeHostConflict) Error() string {
	return fmt.Sprintf("service %d: %v", e.ServiceID, e.cause)
}

func (e *CompositeHostConflict) Unwrap() error { return e.cause }

// ValidateCompositeHostsTx checks preserved groups without rewriting them.
// A nil filter rechecks all groups after a change to shared inbound settings.
// Check after all writes, since restores and reordering can temporarily remove
// even the hosts and assignments which survive the transaction.
func ValidateCompositeHostsTx(ctx context.Context, tx *sql.Tx, serviceIDs []int64) error {
	groups, err := compositehost.ListByService(ctx, tx, serviceIDs)
	if err != nil || len(groups) == 0 {
		return err
	}
	options, err := compositeOptionsTx(ctx, tx, groups)
	if err != nil {
		return err
	}
	for _, id := range slices.Sorted(maps.Keys(groups)) {
		existing := make(map[int64]struct{}, len(groups[id]))
		for _, g := range groups[id] {
			existing[*g.ID] = struct{}{}
		}
		if _, err := compositehost.Normalize(groups[id], options[id], existing); err != nil {
			return &CompositeHostConflict{ServiceID: id, cause: err}
		}
	}
	return nil
}

func compositeOptionsTx(ctx context.Context, tx *sql.Tx, groups map[int64][]compositehost.Group) (map[int64]map[int64]compositehost.HostOptions, error) {
	ids := slices.Sorted(maps.Keys(groups))
	inbounds, _, err := resolvedInboundsByTag(ctx, tx)
	if err != nil {
		return nil, err
	}
	// Only resolve selected members. A service can also contain standalone
	// protocols without an Xray outbound. Disabled hosts remain assigned.
	requested := make(map[int64]map[int64]string, len(ids))
	result := make(map[int64]map[int64]compositehost.HostOptions, len(ids))
	for id, list := range groups {
		requested[id] = make(map[int64]string)
		result[id] = make(map[int64]compositehost.HostOptions)
		for _, group := range list {
			for _, m := range group.Members {
				requested[id][m.HostID] = group.Name
			}
		}
	}

	rows, err := tx.QueryContext(ctx, `SELECT sh.service_id, h.id, h.inbound_tag, h.address, h.address_options, h.port,
		h.sni, h.sni_options, h.security, h.client_settings
		FROM service_hosts sh JOIN hosts h ON h.id = sh.host_id
		WHERE sh.service_id IN (`+placeholders(len(ids))+`)`, int64Args(ids)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var serviceID int64
		var h Host
		var addresses, snis, settings sql.NullString
		if err := rows.Scan(&serviceID, &h.ID, &h.InboundTag, &h.Address, &addresses, &h.Port, &h.SNI, &snis, &h.Security, &settings); err != nil {
			return nil, err
		}
		group, used := requested[serviceID][h.ID]
		if !used {
			continue
		}
		h.ClientSettings = jsonMap(settings.String)
		h.AddressOptions = parseHostOptionJSON(addresses)
		h.SNIOptions = parseHostOptionJSON(snis)
		options, err := CompositeHostOptions(h, inbounds[h.InboundTag])
		if err != nil {
			return nil, &CompositeHostConflict{ServiceID: serviceID, cause: fmt.Errorf("%w: group %q: %v", compositehost.ErrInvalid, group, err)}
		}
		result[serviceID][h.ID] = options
	}
	return result, rows.Err()
}
