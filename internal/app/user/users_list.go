package user

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/rebeccapanel/rebecca/internal/app/jsonvalue"
	"github.com/rebeccapanel/rebecca/internal/app/labels"
	"github.com/rebeccapanel/rebecca/internal/app/online"
	"github.com/rebeccapanel/rebecca/internal/app/outboundsub"
	"github.com/rebeccapanel/rebecca/internal/app/searchmatch"
)

const (
	defaultUsersOrder    = "u.created_at DESC, u.id DESC"
	usersSummaryCacheTTL = 5 * time.Second
)

type usersListRow struct {
	subscriptionRevision int64
	runtimeUsername      string
	item                 UserListItem
	id                   int64
	credentialKey        string
	flow                 string
	onHoldExpireDuration *int64
	subadress            string
}

type usersFilter struct {
	where []string
	args  []any
}

type usersSummary struct {
	total           int64
	statusBreakdown map[string]int64
	usageTotal      int64
	onlineTotal     int64
}

type usersSummaryCacheEntry struct {
	value     usersSummary
	expiresAt time.Time
}

func (r Repository) UsersList(ctx context.Context, req UsersListRequest) (UsersResponse, error) {
	filter, err := r.usersFilter(req)
	if err != nil {
		return UsersResponse{}, err
	}

	summary, err := r.usersSummary(ctx, filter)
	if err != nil {
		return UsersResponse{}, err
	}
	rows, err := r.usersRows(ctx, filter, req)
	if err != nil {
		return UsersResponse{}, err
	}

	adminIDs := make([]int64, 0)
	userIDs := make([]int64, 0, len(rows))
	serviceIDs := make([]int64, 0)
	for _, row := range rows {
		userIDs = append(userIDs, row.id)
		if row.item.AdminID != nil {
			adminIDs = append(adminIDs, *row.item.AdminID)
		}
		if row.item.ServiceID != nil {
			serviceIDs = append(serviceIDs, *row.item.ServiceID)
		}
	}

	settings, err := r.subscriptionSettings(ctx)
	if err != nil {
		return UsersResponse{}, err
	}
	secret, err := r.subscriptionSecretKey(ctx)
	if err != nil {
		return UsersResponse{}, err
	}
	admins, err := r.adminLinkSettings(ctx, uniqueInt64(adminIDs))
	if err != nil {
		return UsersResponse{}, err
	}

	var proxiesByUser map[int64][]StoredProxy
	var inbounds map[string]ResolvedInbound
	var inboundOrder []string
	var hosts []Host
	var serviceOrders map[int64]map[int64]int64
	var masks map[string][]byte
	var serverIP string
	var hostPreferences map[int64]map[int64]AdminHostPreference
	if req.IncludeLinks {
		proxiesByUser, err = r.proxiesByUser(ctx, userIDs)
		if err != nil {
			return UsersResponse{}, err
		}
		inbounds, inboundOrder, err = r.ResolvedInboundsByTag(ctx)
		if err != nil {
			return UsersResponse{}, err
		}
		hosts, err = r.hosts(ctx)
		if err != nil {
			return UsersResponse{}, err
		}
		serviceOrders, err = r.serviceHostOrders(ctx, uniqueInt64(serviceIDs))
		if err != nil {
			return UsersResponse{}, err
		}
		masks, err = r.uuidMasks(ctx)
		if err != nil {
			return UsersResponse{}, err
		}
		serverIP = r.configServerIP(ctx)
		adminIDs := make([]int64, 0, len(rows))
		for _, row := range rows {
			if row.item.AdminID != nil {
				adminIDs = append(adminIDs, *row.item.AdminID)
			}
		}
		hostPreferences, err = r.AdminHostPreferences(ctx, adminIDs)
		if err != nil {
			return UsersResponse{}, err
		}
	}

	userLabels, err := labels.NewStore(r.db, r.dialect).ForIDs(ctx, labels.TypeUser, userIDs)
	if err != nil {
		return UsersResponse{}, err
	}

	items := make([]UserListItem, 0, len(rows))
	for _, row := range rows {
		item := row.item
		item.Links = []string{}
		item.Group = userLabels[row.id].Group
		item.Tags = userLabels[row.id].Tags
		if item.Tags == nil {
			item.Tags = []string{}
		}
		admin := AdminLinkSettings{}
		if item.AdminID != nil {
			admin = admins[*item.AdminID]
		}
		subscription, err := BuildSubscriptionLinks(
			SubscriptionLinkRequest{
				UserID:               item.ID,
				subscriptionRevision: row.subscriptionRevision,
				Username:             item.Username,
				CredentialKey:        row.credentialKey,
				Subadress:            row.subadress,
				AdminID:              item.AdminID,
				RequestOrigin:        req.RequestOrigin,
			},
			settings,
			admin,
			secret,
		)
		if err != nil {
			return UsersResponse{}, err
		}
		item.SubscriptionURL = subscription.Primary
		item.SubscriptionURLs = subscription.Links.Without("primary")

		if req.IncludeLinks {
			configUser := ConfigLinkUser{
				RuntimeUsername:      row.runtimeUsername,
				ID:                   row.id,
				Username:             item.Username,
				Status:               item.Status,
				UsedTraffic:          item.UsedTraffic,
				DataLimit:            item.DataLimit,
				Expire:               item.Expire,
				OnHoldExpireDuration: row.onHoldExpireDuration,
				ServiceID:            item.ServiceID,
				CredentialKey:        row.credentialKey,
				Flow:                 row.flow,
				Proxies:              proxiesByUser[row.id],
				ServiceHostOrders:    map[int64]int64{},
				ServerIP:             serverIP,
			}
			if item.ServiceID != nil {
				configUser.ServiceHostOrders = serviceOrders[*item.ServiceID]
			}
			configUser.Hosts = hosts
			if item.AdminID != nil {
				configUser.HostPreferences = hostPreferences[*item.AdminID]
			}
			if err := r.populateWGAddresses(ctx, &configUser, inbounds); err != nil {
				return UsersResponse{}, err
			}
			links, err := BuildConfigLinks(configUser, inbounds, inboundOrder, hosts, masks, false)
			if err != nil {
				return UsersResponse{}, err
			}
			item.Links = links.Links
		}
		items = append(items, item)
	}

	activeTotal, err := r.usersActiveTotal(ctx, req)
	if err != nil {
		return UsersResponse{}, err
	}
	return UsersResponse{
		Users:           items,
		LinkTemplates:   map[string][]string{},
		Total:           summary.total,
		ActiveTotal:     activeTotal,
		StatusBreakdown: summary.statusBreakdown,
		UsageTotal:      &summary.usageTotal,
		OnlineTotal:     &summary.onlineTotal,
	}, nil
}

func (r Repository) usersFilter(req UsersListRequest) (usersFilter, error) {
	filter := usersFilter{
		where: []string{"u.status != ?"},
		args:  []any{"deleted"},
	}

	if len(req.UserIDs) > 0 {
		filter.add("u.id IN ("+placeholders(len(req.UserIDs))+")", int64Args(req.UserIDs)...)
	}
	if len(req.Usernames) > 0 {
		filter.add("u.username IN ("+placeholders(len(req.Usernames))+")", stringArgs(req.Usernames)...)
	}
	if status := strings.TrimSpace(req.Status); status != "" {
		filter.add("u.status = ?", status)
	}
	if req.ServiceID != nil {
		filter.add("u.service_id = ?", *req.ServiceID)
	}
	if req.Admin.ID != nil && *req.Admin.ID > 0 {
		filter.add("u.admin_id = ?", *req.Admin.ID)
	} else if len(req.Owners) > 0 {
		filter.add("u.admin_id IN (SELECT id FROM admins WHERE username IN ("+placeholders(len(req.Owners))+"))", stringArgs(req.Owners)...)
	}
	if clause, args := (labels.Filter{GroupIDs: req.GroupIDs, Tags: req.Tags, MatchAll: req.TagMatchAll}).SQL(labels.TypeUser, "u.id"); clause != "" {
		filter.add(clause, args...)
	}
	if strings.TrimSpace(req.Search) != "" {
		if err := r.addUsersSearchFilter(&filter, req.Search, searchmatch.Options{
			MatchCase: req.MatchCase, MatchWholeWord: req.MatchWholeWord,
		}); err != nil {
			return filter, err
		}
	}
	addAdvancedUsersFilters(&filter, req.AdvancedFilters)
	return filter, nil
}

func (filter *usersFilter) add(clause string, args ...any) {
	filter.where = append(filter.where, clause)
	filter.args = append(filter.args, args...)
}

func (filter usersFilter) whereSQL() string {
	if len(filter.where) == 0 {
		return ""
	}
	return " WHERE " + strings.Join(filter.where, " AND ")
}

func usersBaseFromSQL() string {
	return ` FROM users u
LEFT JOIN admins a ON u.admin_id = a.id`
}

func usersRowsFromSQL() string {
	return usersBaseFromSQL() + `
LEFT JOIN services s ON u.service_id = s.id`
}

func usersSummaryFromSQL() string {
	return ` FROM users u
LEFT JOIN (
	SELECT user_id, SUM(used_traffic_at_reset) AS reseted_usage
	FROM user_usage_logs
	GROUP BY user_id
) rul ON rul.user_id = u.id
LEFT JOIN (
	SELECT uoi.user_id
	FROM user_online_ips uoi
	WHERE uoi.last_seen_at >= ?
		AND NOT EXISTS (SELECT 1 FROM nodes n WHERE n.id = uoi.node_id AND LOWER(COALESCE(n.status, '')) = 'deleted')
	UNION
	SELECT vus.user_id
	FROM vpn_user_sessions vus
	WHERE vus.ended_at IS NULL AND vus.last_seen_at >= ?
		AND NOT EXISTS (SELECT 1 FROM nodes n WHERE n.id = vus.node_id AND LOWER(COALESCE(n.status, '')) = 'deleted')
) online_user ON online_user.user_id = u.id`
}

func (r Repository) usersSummary(ctx context.Context, filter usersFilter) (usersSummary, error) {
	keyJSON, err := json.Marshal(struct {
		Where []string
		Args  []any
	}{filter.where, filter.args})
	if err != nil || r.cache == nil {
		return r.queryUsersSummary(ctx, filter)
	}

	// ponytail: one lock bounds expensive summary work; split it per key only if summary throughput becomes measurable.
	r.cache.usersSummaryMu.Lock()
	defer r.cache.usersSummaryMu.Unlock()
	if err := ctx.Err(); err != nil {
		return usersSummary{}, err
	}
	now := time.Now()
	if cached, ok := r.cache.usersSummaries[string(keyJSON)]; ok && now.Before(cached.expiresAt) {
		return cached.value, nil
	}
	result, err := r.queryUsersSummary(ctx, filter)
	if err != nil {
		return usersSummary{}, err
	}
	if r.cache.usersSummaries == nil {
		r.cache.usersSummaries = map[string]usersSummaryCacheEntry{}
	}
	for key, cached := range r.cache.usersSummaries {
		if !now.Before(cached.expiresAt) {
			delete(r.cache.usersSummaries, key)
		}
	}
	r.cache.usersSummaries[string(keyJSON)] = usersSummaryCacheEntry{value: result, expiresAt: time.Now().Add(usersSummaryCacheTTL)}
	return result, nil
}

func (r Repository) queryUsersSummary(ctx context.Context, filter usersFilter) (usersSummary, error) {
	cutoff := dbTime(online.Cutoff(time.Now()))
	query := `SELECT
	u.status,
	COUNT(u.id),
	COALESCE(SUM(COALESCE(u.used_traffic, 0) + COALESCE(rul.reseted_usage, 0)), 0),
	COALESCE(SUM(CASE WHEN online_user.user_id IS NOT NULL OR ` + online.LastSeenExpression + ` >= ? THEN 1 ELSE 0 END), 0)` + usersSummaryFromSQL() + filter.whereSQL() + ` GROUP BY u.status`
	args := append([]any{cutoff, cutoff, cutoff}, filter.args...)
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return usersSummary{}, err
	}
	defer rows.Close()

	result := usersSummary{statusBreakdown: map[string]int64{}}
	for rows.Next() {
		var status string
		var count, usage, onlineCount int64
		if err := rows.Scan(&status, &count, &usage, &onlineCount); err != nil {
			return usersSummary{}, err
		}
		result.statusBreakdown[status] = count
		result.total += count
		result.usageTotal += usage
		result.onlineTotal += onlineCount
	}
	return result, rows.Err()
}

func (r Repository) usersRows(ctx context.Context, filter usersFilter, req UsersListRequest) ([]usersListRow, error) {
	cutoff := dbTime(online.Cutoff(time.Now()))
	serviceFlows, err := r.serviceFlows(ctx)
	if err != nil {
		return nil, err
	}
	runtimeUsername := "u.username"
	if req.IncludeLinks {
		runtimeUsername = "COALESCE(u.runtime_username, u.username)"
	}
	query := `SELECT
	u.id,
	u.username,
	` + runtimeUsername + `,
	u.status,
	COALESCE(u.used_traffic, 0),
	COALESCE(u.used_traffic, 0) + COALESCE((
		SELECT SUM(uul.used_traffic_at_reset)
		FROM user_usage_logs uul
		WHERE uul.user_id = u.id
	), 0),
	u.created_at,
	u.expire,
	u.data_limit,
	u.data_limit_reset_strategy,
	CASE WHEN ` + online.UserPredicate + ` THEN CURRENT_TIMESTAMP ELSE ` + online.LastSeenExpression + ` END,
	CASE WHEN ` + online.UserPredicate + ` THEN 1 ELSE 0 END,
	u.service_id,
	s.name,
	u.admin_id,
	a.username,
	u.credential_key,
	u.subscription_token,
	u.subscription_revision,
	u.flow,
	u.on_hold_expire_duration` + usersRowsFromSQL() + filter.whereSQL() + " ORDER BY "
	args := append([]any{cutoff, cutoff, cutoff, cutoff, cutoff, cutoff}, filter.args...)
	if strings.HasPrefix(strings.ToLower(strings.TrimSpace(req.Search)), "vless://") {
		ids, _ := extractConfigIdentifiers(req.Search)
		for id := range ids {
			query += "CASE WHEN u.credential_key=? OR EXISTS (SELECT 1 FROM user_credentials p WHERE p.user_id=u.id AND p.type='vless' AND LOWER(p.settings) LIKE ?) THEN 0 ELSE 1 END, "
			args = append(args, strings.ReplaceAll(id, "-", ""), "%"+id+"%")
		}
	}
	query += usersOrderSQL(req.Sort)
	if req.Offset != nil {
		limit := int64(9223372036854775807)
		if req.Limit != nil {
			limit = *req.Limit
		}
		query += " LIMIT ? OFFSET ?"
		args = append(args, limit, *req.Offset)
	} else if req.Limit != nil {
		query += " LIMIT ?"
		args = append(args, *req.Limit)
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]usersListRow, 0)
	for rows.Next() {
		var row usersListRow
		var createdAt any
		var onlineAt any
		var isOnline int
		var expire, dataLimit, serviceID, adminID, holdDuration sql.NullInt64
		var serviceName, adminUsername, credentialKey, subadress, flow, resetStrategy sql.NullString
		if err := rows.Scan(
			&row.id,
			&row.item.Username,
			&row.runtimeUsername,
			&row.item.Status,
			&row.item.UsedTraffic,
			&row.item.LifetimeUsedTraffic,
			&createdAt,
			&expire,
			&dataLimit,
			&resetStrategy,
			&onlineAt,
			&isOnline,
			&serviceID,
			&serviceName,
			&adminID,
			&adminUsername,
			&credentialKey,
			&subadress,
			&row.subscriptionRevision,
			&flow,
			&holdDuration,
		); err != nil {
			return nil, err
		}
		row.item.ID = row.id
		row.item.CreatedAt = dbTimeString(createdAt)
		row.item.Expire = int64Ptr(expire)
		row.item.DataLimit = int64Ptr(dataLimit)
		if resetStrategy.Valid {
			row.item.DataLimitResetStrategy = resetStrategy.String
		}
		if online := dbTimeString(onlineAt); online != "" {
			row.item.OnlineAt = &online
		}
		row.item.IsOnline = isOnline != 0
		row.item.ServiceID = int64Ptr(serviceID)
		row.item.ServiceName = stringPtr(serviceName)
		row.item.AdminID = int64Ptr(adminID)
		row.item.AdminUsername = stringPtr(adminUsername)
		row.credentialKey = nullStringValue(credentialKey)
		row.subadress = nullStringValue(subadress)
		row.flow = nullStringValue(flow)
		if serviceFlows != nil && serviceID.Valid {
			if serviceFlow, ok := serviceFlows[serviceID.Int64]; ok {
				row.flow = serviceFlow
			}
		}
		row.onHoldExpireDuration = int64Ptr(holdDuration)
		result = append(result, row)
	}
	return result, rows.Err()
}

func (r Repository) OnlineUsers(ctx context.Context, req UsersListRequest) ([]UserTarget, error) {
	filter, err := r.usersFilter(req)
	if err != nil {
		return nil, err
	}
	cutoff := dbTime(online.Cutoff(time.Now()))
	filter.add(online.UserPredicate, cutoff, cutoff, cutoff)
	rows, err := r.db.QueryContext(ctx, `SELECT u.id, u.username`+usersBaseFromSQL()+filter.whereSQL()+` ORDER BY u.username`, filter.args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]UserTarget, 0)
	for rows.Next() {
		var user UserTarget
		if err := rows.Scan(&user.ID, &user.Username); err != nil {
			return nil, err
		}
		result = append(result, user)
	}
	return result, rows.Err()
}

// numericUserIDSearch reports whether a search term is a database user ID,
// optionally written with a leading '#'.
func numericUserIDSearch(search string) (int64, bool) {
	value := strings.TrimPrefix(strings.TrimSpace(search), "#")
	if value == "" {
		return 0, false
	}
	userID, err := strconv.ParseInt(value, 10, 64)
	if err != nil || userID <= 0 {
		return 0, false
	}
	return userID, true
}

func usersOrderSQL(sortOptions []SortOption) string {
	columns := map[string]string{
		"username":              "u.username",
		"used_traffic":          "u.used_traffic",
		"data_limit":            "u.data_limit",
		"expire":                "u.expire",
		"created_at":            "u.created_at",
		"id":                    "u.id",
		"status":                "u.status",
		"service":               "s.name",
		"admin":                 "a.username",
		"lifetime_used_traffic": "(COALESCE(u.used_traffic, 0) + COALESCE((SELECT SUM(uul.used_traffic_at_reset) FROM user_usage_logs uul WHERE uul.user_id = u.id), 0))",
		"remaining_traffic":     "(CASE WHEN COALESCE(u.data_limit, 0) <= 0 THEN 9223372036854775807 WHEN COALESCE(u.data_limit, 0) - COALESCE(u.used_traffic, 0) < 0 THEN 0 ELSE COALESCE(u.data_limit, 0) - COALESCE(u.used_traffic, 0) END)",
		"online":                "(SELECT up.online_at FROM user_presence up WHERE up.user_id = u.id)",
		"last_connection":       "(SELECT up.online_at FROM user_presence up WHERE up.user_id = u.id)",
	}
	if len(sortOptions) == 0 {
		return defaultUsersOrder
	}
	parts := make([]string, 0, len(sortOptions))
	for _, option := range sortOptions {
		column, ok := columns[strings.TrimSpace(option.Field)]
		if !ok {
			continue
		}
		direction := "ASC"
		if strings.EqualFold(option.Direction, "desc") {
			direction = "DESC"
		}
		parts = append(parts, column+" "+direction)
	}
	if len(parts) == 0 {
		return defaultUsersOrder
	}
	return strings.Join(parts, ", ")
}

func (r Repository) usersActiveTotal(ctx context.Context, req UsersListRequest) (*int64, error) {
	if req.Admin.ID == nil || *req.Admin.ID <= 0 {
		return nil, nil
	}
	var total int64
	err := r.db.QueryRowContext(
		ctx,
		`SELECT COUNT(id) FROM users WHERE status = ? AND admin_id = ?`,
		"active",
		*req.Admin.ID,
	).Scan(&total)
	if err != nil {
		return nil, err
	}
	return &total, nil
}

func addAdvancedUsersFilters(filter *usersFilter, filters []string) {
	normalized := map[string]struct{}{}
	for _, item := range filters {
		item = strings.ToLower(strings.TrimSpace(item))
		if item != "" {
			normalized[item] = struct{}{}
		}
	}
	if len(normalized) == 0 {
		return
	}
	now := time.Now().UTC()
	if _, ok := normalized["online"]; ok {
		cutoff := dbTime(online.Cutoff(now))
		filter.add(online.UserPredicate, cutoff, cutoff, cutoff)
	}
	if _, ok := normalized["offline"]; ok {
		cutoff := dbTime(online.Cutoff(now))
		filter.add("NOT "+online.UserPredicate, cutoff, cutoff, cutoff)
	}
	if _, ok := normalized["finished"]; ok {
		filter.add("u.status IN (?, ?)", "limited", "expired")
	}
	if _, ok := normalized["limit"]; ok {
		filter.add("u.data_limit IS NOT NULL")
		filter.add("u.data_limit > 0")
	}
	if _, ok := normalized["unlimited"]; ok {
		filter.add("(u.data_limit IS NULL OR u.data_limit = 0)")
	}
	if _, ok := normalized["sub_not_updated"]; ok {
		filter.add("((SELECT usa.updated_at FROM user_subscription_access usa WHERE usa.user_id = u.id) IS NULL OR (SELECT usa.updated_at FROM user_subscription_access usa WHERE usa.user_id = u.id) < ?)", now.Add(-24*time.Hour))
	}
	if _, ok := normalized["sub_never_updated"]; ok {
		filter.add("(SELECT usa.updated_at FROM user_subscription_access usa WHERE usa.user_id = u.id) IS NULL")
	}
	statuses := make([]string, 0, 4)
	for key, status := range map[string]string{"expired": "expired", "limited": "limited", "disabled": "disabled", "on_hold": "on_hold"} {
		if _, ok := normalized[key]; ok {
			statuses = append(statuses, status)
		}
	}
	sort.Strings(statuses)
	if len(statuses) > 0 {
		filter.add("u.status IN ("+placeholders(len(statuses))+")", stringArgs(statuses)...)
	}
}

func (r Repository) addUsersSearchFilter(filter *usersFilter, search string, options searchmatch.Options) error {
	search = strings.TrimSpace(search)
	if search == "" {
		return nil
	}
	searchClause, args := searchmatch.SQLAny(r.dialect, []string{
		"u.username", "u.subscription_token", "u.note", "u.credential_key",
		"u.telegram_id", "u.contact_number",
	}, search, options)
	clauses := []string{searchClause}
	if userID, ok := numericUserIDSearch(search); ok {
		clauses = append(clauses, "u.id = ?")
		args = append(args, userID)
	}

	keyCandidates, uuidCandidates := deriveSearchTokens(search, nil)
	configUUIDs, configPasswords := extractConfigIdentifiers(search)
	for value := range configUUIDs {
		uuidCandidates[value] = struct{}{}
	}
	passwordCandidates := configPasswords
	username, extractedKey := r.extractSubscriptionIdentifiers(search)
	if username != "" {
		clauses = append(clauses, "LOWER(u.username) = LOWER(?)")
		args = append(args, username)
	}
	if extractedKey != "" {
		cleaned := strings.ToLower(strings.ReplaceAll(extractedKey, "-", ""))
		if cleaned != "" {
			keyCandidates[cleaned] = struct{}{}
		}
		keyCandidates[extractedKey] = struct{}{}
		keyCandidates[strings.ToLower(extractedKey)] = struct{}{}
	}

	masks, err := r.uuidMasks(context.Background())
	if err == nil {
		for candidate := range uuidCandidates {
			for _, protocol := range []string{"vmess", "vless"} {
				if key, keyErr := uuidToKey(candidate, masks[protocol]); keyErr == nil {
					keyCandidates[key] = struct{}{}
				}
			}
		}
	}

	// VLESS route IDs replace the third UUID group after masking. Keep
	// this fuzzy match scoped to VLESS links and return all ambiguous hits.
	if err == nil && strings.HasPrefix(strings.ToLower(strings.TrimSpace(search)), "vless://") {
		for id := range configUUIDs {
			key, e := uuidToKey(id, masks["vless"])
			if e != nil || len(key) != 32 {
				continue
			}
			clauses = append(clauses, "EXISTS (SELECT 1 FROM user_credentials p WHERE p.user_id=u.id AND p.type='vless' AND (u.credential_key LIKE ? OR LOWER(p.settings) LIKE ?))")
			args = append(args, key[:12]+"____"+key[16:], "%"+id[:14]+"____"+id[18:]+"%")
		}
	}
	if len(keyCandidates) > 0 {
		values := mapKeys(keyCandidates)
		clauses = append(clauses, "u.credential_key IN ("+placeholders(len(values))+")")
		args = append(args, stringArgs(values)...)
	}
	if len(uuidCandidates) > 0 {
		values := mapKeys(uuidCandidates)
		proxyClauses := make([]string, 0, len(values))
		for range values {
			proxyClauses = append(proxyClauses, "p.settings LIKE ?")
		}
		clauses = append(clauses, "EXISTS (SELECT 1 FROM user_credentials p WHERE p.user_id = u.id AND ("+strings.Join(proxyClauses, " OR ")+"))")
		for _, value := range values {
			args = append(args, "%"+value+"%")
		}
	}
	if len(passwordCandidates) > 0 {
		values := mapKeys(passwordCandidates)
		proxyClauses := make([]string, 0, len(values))
		for range values {
			proxyClauses = append(proxyClauses, "p.settings LIKE ?")
		}
		clauses = append(clauses, "EXISTS (SELECT 1 FROM user_credentials p WHERE p.user_id = u.id AND ("+strings.Join(proxyClauses, " OR ")+"))")
		for _, value := range values {
			args = append(args, "%"+value+"%")
		}
	}

	filter.add("("+strings.Join(clauses, " OR ")+")", args...)
	return nil
}

func deriveSearchTokens(value string, masks map[string][]byte) (map[string]struct{}, map[string]struct{}) {
	normalized := strings.ToLower(strings.TrimSpace(value))
	keys := map[string]struct{}{}
	uuids := map[string]struct{}{}
	if normalized == "" {
		return keys, uuids
	}
	cleaned := strings.ReplaceAll(normalized, "-", "")
	if len(cleaned) == 32 && isHexString(cleaned) {
		keys[cleaned] = struct{}{}
		uuids[formatUUIDHexString(cleaned)] = struct{}{}
	}
	if uuid, ok := normalizeUUIDHex(cleaned); ok {
		uuids[uuid] = struct{}{}
	}
	if masks != nil {
		for uuid := range uuids {
			for _, protocol := range []string{"vmess", "vless"} {
				if key, err := uuidToKey(uuid, masks[protocol]); err == nil {
					keys[key] = struct{}{}
				}
			}
		}
	}
	return keys, uuids
}

func extractConfigIdentifiers(value string) (map[string]struct{}, map[string]struct{}) {
	uuids := map[string]struct{}{}
	passwords := map[string]struct{}{}
	raw := strings.TrimSpace(value)
	if raw == "" {
		return uuids, passwords
	}
	lower := strings.ToLower(raw)
	if strings.HasPrefix(lower, "vmess://") {
		payload := strings.Split(strings.TrimPrefix(raw, raw[:8]), "#")[0]
		if decoded, err := decodeBase64Flexible(payload); err == nil {
			var data map[string]any
			if json.Unmarshal([]byte(decoded), &data) == nil {
				if id, ok := sanitizeUUID(jsonvalue.FirstNonEmpty(data["id"], data["uuid"])); ok {
					uuids[id] = struct{}{}
				}
			}
		}
		return uuids, passwords
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		return uuids, passwords
	}
	userInfo := outboundsub.DecodedURLUserInfo(parsed.User)
	if lowerHasScheme(lower, "ss") {
		if userInfo != "" && !strings.Contains(userInfo, ":") {
			if decoded, err := decodeBase64Flexible(userInfo); err == nil {
				userInfo = strings.Split(decoded, "@")[0]
			}
		}
		if parts := strings.SplitN(userInfo, ":", 2); len(parts) == 2 && parts[1] != "" {
			passwords[parts[1]] = struct{}{}
		}
		return uuids, passwords
	}
	if lowerHasScheme(lower, "vless") {
		// Shadowrocket encodes encryption:uuid@host:port as the entire authority.
		if userInfo == "" {
			if decoded, err := base64.RawURLEncoding.DecodeString(parsed.Host); err == nil {
				credentials, _, _ := strings.Cut(string(decoded), "@")
				_, userInfo, _ = strings.Cut(credentials, ":")
			}
		}
		if id, ok := sanitizeUUID(userInfo); ok {
			uuids[id] = struct{}{}
		}
		return uuids, passwords
	}
	if lowerHasScheme(lower, "trojan") && userInfo != "" {
		passwords[userInfo] = struct{}{}
	}
	return uuids, passwords
}

func (r Repository) extractSubscriptionIdentifiers(value string) (string, string) {
	raw := strings.TrimSpace(value)
	if raw == "" {
		return "", ""
	}
	if username := r.subscriptionUsernameFromToken(raw); username != "" {
		return username, ""
	}
	candidatePath := raw
	if strings.Contains(raw, "://") {
		if parsed, err := url.Parse(raw); err == nil {
			candidatePath = parsed.Path
		}
	}
	candidatePath = strings.Split(strings.Split(candidatePath, "?")[0], "#")[0]
	parts := make([]string, 0)
	for _, part := range strings.Split(candidatePath, "/") {
		if part != "" {
			parts = append(parts, part)
		}
	}
	if len(parts) == 0 {
		return "", ""
	}
	subPath := "sub"
	if settings, err := r.subscriptionSettings(context.Background()); err == nil {
		subPath = normalizePath(settings.SubscriptionPath)
	}
	for i, part := range parts {
		if strings.EqualFold(part, subPath) {
			after := parts[i+1:]
			if len(after) >= 2 {
				username, _ := url.PathUnescape(after[0])
				return username, after[1]
			}
			if len(after) == 1 {
				if isCredentialKey(after[0]) {
					return "", after[0]
				}
				if username := r.subscriptionUsernameFromToken(after[0]); username != "" {
					return username, ""
				}
			}
		}
	}
	return "", ""
}

func (r Repository) subscriptionUsernameFromToken(token string) string {
	if len(token) < 15 || strings.HasPrefix(token, "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.") {
		return ""
	}
	secret, err := r.subscriptionSecretKey(context.Background())
	if err != nil {
		return ""
	}
	body := token[:len(token)-10]
	signature := token[len(token)-10:]
	if !subscriptionTokenSignatureMatches(body, signature, secret) {
		return ""
	}
	decoded, err := base64.RawURLEncoding.DecodeString(body)
	if err != nil {
		return ""
	}
	parts := strings.Split(string(decoded), ",")
	if len(parts) == 0 {
		return ""
	}
	return parts[0]
}

func uuidToKey(uuidValue string, mask []byte) (string, error) {
	cleaned := strings.ReplaceAll(strings.TrimSpace(uuidValue), "-", "")
	bytes, err := hexToBytes(cleaned)
	if err != nil {
		return "", err
	}
	if len(mask) > 0 {
		if len(mask) != len(bytes) {
			return "", fmt.Errorf("uuid mask must be 16 bytes")
		}
		for i := range bytes {
			bytes[i] = bytes[i] ^ mask[i]
		}
	}
	return fmt.Sprintf("%x", bytes), nil
}

func stringArgs(values []string) []any {
	args := make([]any, len(values))
	for i, value := range values {
		args[i] = value
	}
	return args
}

func mapKeys(values map[string]struct{}) []string {
	result := make([]string, 0, len(values))
	for value := range values {
		result = append(result, value)
	}
	sort.Strings(result)
	return result
}

func dbTimeString(value any) string {
	switch typed := value.(type) {
	case nil:
		return ""
	case time.Time:
		return typed.UTC().Format(time.RFC3339Nano)
	case []byte:
		return string(typed)
	case string:
		return typed
	default:
		return fmt.Sprint(typed)
	}
}

func nullStringValue(value sql.NullString) string {
	if !value.Valid {
		return ""
	}
	return value.String
}

func isHexString(value string) bool {
	if value == "" {
		return false
	}
	for _, ch := range value {
		if !((ch >= '0' && ch <= '9') || (ch >= 'a' && ch <= 'f') || (ch >= 'A' && ch <= 'F')) {
			return false
		}
	}
	return true
}

func formatUUIDHexString(value string) string {
	cleaned := strings.ToLower(strings.ReplaceAll(value, "-", ""))
	if len(cleaned) != 32 {
		return value
	}
	return cleaned[:8] + "-" + cleaned[8:12] + "-" + cleaned[12:16] + "-" + cleaned[16:20] + "-" + cleaned[20:]
}

func isCredentialKey(value string) bool {
	cleaned := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(value), "-", ""))
	return len(cleaned) == 32 && isHexString(cleaned)
}

func decodeBase64Flexible(value string) (string, error) {
	cleaned := strings.TrimSpace(value)
	if missing := len(cleaned) % 4; missing != 0 {
		cleaned += strings.Repeat("=", 4-missing)
	}
	decoded, err := base64.StdEncoding.DecodeString(cleaned)
	if err != nil {
		decoded, err = base64.URLEncoding.DecodeString(cleaned)
	}
	if err != nil {
		return "", err
	}
	return string(decoded), nil
}

func lowerHasScheme(value string, scheme string) bool {
	return strings.HasPrefix(value, scheme+"://")
}
