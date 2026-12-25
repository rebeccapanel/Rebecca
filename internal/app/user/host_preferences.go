package user

import (
	"context"
	"fmt"

	adminapp "github.com/rebeccapanel/rebecca/internal/app/admin"
)

type AdminHostPreference struct {
	Remark  string
	Sort    int64
	Enabled bool
}

func (r Repository) AdminHostPreferences(ctx context.Context, adminIDs []int64) (map[int64]map[int64]AdminHostPreference, error) {
	return adminHostPreferences(ctx, r.db, adminIDs)
}

func adminHostPreferences(ctx context.Context, db inboundQuerier, adminIDs []int64) (map[int64]map[int64]AdminHostPreference, error) {
	result := map[int64]map[int64]AdminHostPreference{}
	adminIDs = uniqueInt64(adminIDs)
	if len(adminIDs) == 0 {
		return result, nil
	}
	rows, err := db.QueryContext(ctx, fmt.Sprintf(`SELECT p.admin_id, COALESCE(a.role, 'standard'), a.permissions,
		p.host_id, COALESCE(p.remark, ''), p.sort, p.enabled
		FROM admin_host_preferences p JOIN admins a ON a.id = p.admin_id
		WHERE p.admin_id IN (%s)`, placeholders(len(adminIDs))), int64Args(adminIDs)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	allowed := map[int64]bool{}
	for rows.Next() {
		var adminID, hostID int64
		var role string
		var rawPermissions any
		var pref AdminHostPreference
		if err := rows.Scan(&adminID, &role, &rawPermissions, &hostID, &pref.Remark, &pref.Sort, &pref.Enabled); err != nil {
			return nil, err
		}
		ok, seen := allowed[adminID]
		if !seen {
			parsedRole, roleErr := adminapp.ParseRole(role)
			perms, permErr := adminapp.BuildPermissions(parsedRole, adminapp.JSONText(rawPermissions))
			ok = roleErr == nil && permErr == nil && adminapp.Admin{Role: parsedRole, Permissions: perms}.CanUseMyHosts()
			allowed[adminID] = ok
		}
		if !ok {
			continue
		}
		if result[adminID] == nil {
			result[adminID] = map[int64]AdminHostPreference{}
		}
		result[adminID][hostID] = pref
	}
	return result, rows.Err()
}

func applyHostPreferences(hosts []Host, orders map[int64]int64, prefs map[int64]AdminHostPreference) ([]Host, map[int64]int64) {
	personalized := append([]Host(nil), hosts...)
	merged := make(map[int64]int64, len(orders)+len(prefs))
	for hostID, sort := range orders {
		merged[hostID] = sort + 1<<40
	}
	for i := range personalized {
		pref, ok := prefs[personalized[i].ID]
		if !ok {
			continue
		}
		if pref.Remark != "" {
			personalized[i].Remark = pref.Remark
		}
		if !pref.Enabled {
			personalized[i].IsDisabled = true
		}
		merged[personalized[i].ID] = pref.Sort
	}
	return personalized, merged
}

func (r Repository) personalizeConfigHosts(ctx context.Context, item *ConfigLinkUser, hosts []Host) []Host {
	if item == nil || item.AdminID == nil {
		return hosts
	}
	if item.HostPreferences == nil {
		prefs, err := r.AdminHostPreferences(ctx, []int64{*item.AdminID})
		if err != nil {
			return hosts
		}
		item.HostPreferences = prefs[*item.AdminID]
	}
	if len(item.HostPreferences) == 0 {
		return hosts
	}
	hosts, item.ServiceHostOrders = applyHostPreferences(hosts, item.ServiceHostOrders, item.HostPreferences)
	item.Hosts = hosts
	return hosts
}
