package user

import (
	"context"
	"strings"
	"time"

	"github.com/rebeccapanel/rebecca/internal/app/online"
)

// UserOnlineCount counts the user's currently active endpoints from the
// real tracking tables: distinct client IPs seen by Xray
// (user_online_ips) plus active VPN sessions (vpn_user_sessions), both
// inside the shared online.ActiveWindow. A VPN session whose client IP
// already appears in the Xray set is not double counted. Missing
// tracking tables (older backups) simply contribute zero.
func (r Repository) UserOnlineCount(ctx context.Context, userID int64) (int64, error) {
	if userID <= 0 || r.db == nil {
		return 0, nil
	}
	cutoff := online.Cutoff(time.Now())
	keys := map[string]struct{}{}

	rows, err := r.db.QueryContext(ctx, `
SELECT DISTINCT uoi.ip
FROM user_online_ips uoi
LEFT JOIN nodes n ON n.id = uoi.node_id
WHERE uoi.user_id = ? AND uoi.last_seen_at >= ?
  AND TRIM(COALESCE(uoi.ip, '')) <> ''
  AND (n.id IS NULL OR LOWER(COALESCE(n.status, '')) <> 'deleted')`,
		userID, r.subscriptionTimeArg(cutoff))
	if err == nil {
		for rows.Next() {
			var ip string
			if err := rows.Scan(&ip); err != nil {
				rows.Close()
				return 0, err
			}
			if ip = strings.TrimSpace(ip); ip != "" {
				keys["ip:"+ip] = struct{}{}
			}
		}
		if err := rows.Close(); err != nil {
			return 0, err
		}
	} else if !isMissingTableError(err) {
		return 0, err
	}

	// client_ip exists from migration 000037; older session tables may
	// not have it, so fall back to assigned_ip/session_id identity.
	for _, clientExpr := range []string{"COALESCE(vus.client_ip, '')", "''"} {
		rows, err := r.db.QueryContext(ctx, `
SELECT vus.session_id, COALESCE(vus.assigned_ip, ''), `+clientExpr+`
FROM vpn_user_sessions vus
LEFT JOIN nodes n ON n.id = vus.node_id
WHERE vus.user_id = ? AND vus.ended_at IS NULL AND vus.last_seen_at >= ?
  AND (n.id IS NULL OR LOWER(COALESCE(n.status, '')) <> 'deleted')`,
			userID, r.subscriptionTimeArg(cutoff))
		if err != nil {
			if isMissingTableError(err) {
				return int64(len(keys)), nil
			}
			if isMissingColumnError(err) {
				continue
			}
			return 0, err
		}
		for rows.Next() {
			var sessionID, assignedIP, clientIP string
			if err := rows.Scan(&sessionID, &assignedIP, &clientIP); err != nil {
				rows.Close()
				return 0, err
			}
			clientIP = strings.TrimSpace(clientIP)
			if clientIP != "" {
				if _, seen := keys["ip:"+clientIP]; seen {
					continue
				}
				keys["ip:"+clientIP] = struct{}{}
				continue
			}
			identity := strings.TrimSpace(sessionID)
			if identity == "" {
				identity = strings.TrimSpace(assignedIP)
			}
			if identity != "" {
				keys["session:"+identity] = struct{}{}
			}
		}
		if err := rows.Close(); err != nil {
			return 0, err
		}
		break
	}
	return int64(len(keys)), nil
}

func (r Repository) subscriptionTimeArg(value time.Time) any {
	if r.dialect == "sqlite" {
		return value.UTC().Format("2006-01-02 15:04:05.000000")
	}
	return value.UTC()
}

func isMissingTableError(err error) bool {
	message := strings.ToLower(err.Error())
	return strings.Contains(message, "no such table") ||
		strings.Contains(message, "doesn't exist") ||
		strings.Contains(message, "does not exist")
}

func isMissingColumnError(err error) bool {
	message := strings.ToLower(err.Error())
	return strings.Contains(message, "no such column") ||
		strings.Contains(message, "unknown column")
}

func redactPlaceholderUser(user UserDetail, remark string) UserDetail {
	user.configUser = nil
	user.Links = []string{subscriptionPlaceholderLink(remark, "v2ray")}
	user.Proxies = map[string]map[string]any{}
	user.Credentials = nil
	user.CredentialKey = ""
	user.KeySubscriptionURL = ""
	user.LinkData = nil
	user.Inbounds = map[string][]string{}
	user.ExcludedInbounds = map[string][]string{}
	return user
}
