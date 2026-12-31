package user

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"github.com/rebeccapanel/rebecca/internal/app/freeze"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/rebeccapanel/rebecca/internal/app/compositehost"
	"github.com/rebeccapanel/rebecca/internal/app/jsonvalue"
	"github.com/rebeccapanel/rebecca/internal/app/xrayconfig"
)

type Repository struct {
	db      *sql.DB
	dialect string
	cache   *repositoryCache
}

func NewRepository(db *sql.DB, dialect string) Repository {
	return Repository{db: db, dialect: dialect, cache: &repositoryCache{}}
}

// Legacy values remain read-only for backups with conflicting service flows.
// An explicit inbound flow, including an empty one, always overrides them.
func (r Repository) serviceFlows(ctx context.Context) (map[int64]string, error) {
	return serviceFlows(ctx, r.db)
}

func serviceFlows(ctx context.Context, db inboundQuerier) (map[int64]string, error) {
	rows, err := db.QueryContext(ctx, `SELECT id, COALESCE(flow, '') FROM services`)
	if err != nil {
		message := strings.ToLower(err.Error())
		if strings.Contains(message, "no such column") || strings.Contains(message, "unknown column") || strings.Contains(message, "no such table") || strings.Contains(message, "doesn't exist") {
			return nil, nil
		}
		return nil, err
	}
	defer rows.Close()
	result := map[int64]string{}
	for rows.Next() {
		var id int64
		var flow string
		if err := rows.Scan(&id, &flow); err != nil {
			return nil, err
		}
		result[id] = strings.TrimSpace(flow)
	}
	return result, rows.Err()
}

func (r Repository) configServerIP(ctx context.Context) string {
	return configServerIP(ctx, r.db)
}

func configServerIP(ctx context.Context, db inboundQuerier) string {
	for _, query := range []string{
		`SELECT address FROM nodes WHERE TRIM(COALESCE(address, '')) != '' AND LOWER(COALESCE(status, '')) = 'connected' ORDER BY id LIMIT 1`,
		`SELECT address FROM nodes WHERE TRIM(COALESCE(address, '')) != '' AND LOWER(COALESCE(status, '')) <> 'deleted' ORDER BY id LIMIT 1`,
	} {
		var address sql.NullString
		if err := db.QueryRowContext(ctx, query).Scan(&address); err == nil && address.Valid {
			return strings.TrimSpace(address.String)
		}
	}
	return ""
}

type repositoryCache struct {
	mu                       sync.RWMutex
	fastCreateContext        MutationContext
	fastCreateContextExpires time.Time
	activeNodeIDs            []int64
	activeNodeIDsExpires     time.Time
	usersSummaryMu           sync.Mutex
	usersSummaries           map[string]usersSummaryCacheEntry
	subscriptionAccess       map[int64]subscriptionAccessCacheEntry
}

type subscriptionAccessCacheEntry struct {
	userAgent string
	expiresAt time.Time
}

func (r Repository) LinkPrerequisites(ctx context.Context, req LinkPrerequisitesRequest) (LinkPrerequisites, error) {
	userIDs := uniqueInt64(req.UserIDs)
	serviceIDs := uniqueInt64(req.ServiceIDs)
	adminIDs := uniqueInt64(req.AdminIDs)

	subscription, err := r.subscriptionSettings(ctx)
	if err != nil {
		return LinkPrerequisites{}, err
	}
	admins, err := r.adminLinkSettings(ctx, adminIDs)
	if err != nil {
		return LinkPrerequisites{}, err
	}
	inbounds, err := r.inbounds(ctx)
	if err != nil {
		return LinkPrerequisites{}, err
	}
	hosts, err := r.hosts(ctx)
	if err != nil {
		return LinkPrerequisites{}, err
	}
	serviceHostOrders, err := r.serviceHostOrders(ctx, serviceIDs)
	if err != nil {
		return LinkPrerequisites{}, err
	}
	proxiesByUser, err := r.proxiesByUser(ctx, userIDs)
	if err != nil {
		return LinkPrerequisites{}, err
	}
	nextPlansByUser, err := r.nextPlansByUser(ctx, userIDs)
	if err != nil {
		return LinkPrerequisites{}, err
	}

	return LinkPrerequisites{
		RequestOrigin:     req.RequestOrigin,
		Subscription:      subscription,
		Admins:            admins,
		Inbounds:          inbounds,
		Hosts:             hosts,
		ServiceHostOrders: serviceHostOrders,
		ProxiesByUser:     proxiesByUser,
		NextPlansByUser:   nextPlansByUser,
	}, nil
}

func (r Repository) subscriptionSettings(ctx context.Context) (SubscriptionSettings, error) {
	result := SubscriptionSettings{
		DefaultSubscriptionType:    "key",
		SubscriptionPath:           "sub",
		SubscriptionProfileTitle:   "Subscription",
		SubscriptionSupportURL:     "https://t.me/",
		SubscriptionUpdateInterval: "12",
	}

	var defaultType sql.NullString
	var panelRaw sql.NullString
	err := r.db.QueryRowContext(ctx, `SELECT default_subscription_type, '{}' FROM panel_settings ORDER BY id LIMIT 1`).Scan(&defaultType, &panelRaw)
	if err != nil && err != sql.ErrNoRows {
		return result, err
	}
	if defaultType.Valid && defaultType.String != "" {
		result.DefaultSubscriptionType = defaultType.String
	}
	if panelRaw.Valid {
		result.RawPanelSettings = json.RawMessage(panelRaw.String)
	}

	row, err := r.singleMapRow(ctx, `SELECT * FROM subscription_settings ORDER BY id LIMIT 1`)
	if err != nil {
		return result, err
	}
	if len(row) == 0 {
		return result, nil
	}

	if value := jsonvalue.String(row["subscription_url_prefix"]); value != "" {
		result.SubscriptionURLPrefix = normalizePrefix(value)
	}
	if value := jsonvalue.String(row["subscription_path"]); value != "" {
		result.SubscriptionPath = normalizePath(value)
	}
	if value := jsonvalue.String(row["subscription_profile_title"]); value != "" {
		result.SubscriptionProfileTitle = value
	}
	if value := jsonvalue.String(row["subscription_support_url"]); value != "" {
		result.SubscriptionSupportURL = ensureScheme(value)
	}
	if value := jsonvalue.String(row["subscription_update_interval"]); value != "" {
		result.SubscriptionUpdateInterval = value
	}
	result.SubscriptionAnnounce = strings.TrimSpace(jsonvalue.String(row["subscription_announce"]))
	result.SubscriptionAnnounceURL = strings.TrimSpace(jsonvalue.String(row["subscription_announce_url"]))
	result.SubscriptionPorts = normalizePorts(row["subscription_ports"])
	result.SubscriptionAliases = normalizeAliases(row["subscription_aliases"])
	result.ClientRoutingRules = normalizeClientRoutingRules(row["client_routing_rules"])
	result.SubscriptionPlaceholderEnabled = truthy(row["subscription_placeholder_enabled"])
	result.SubscriptionPlaceholderRemark = jsonvalue.FirstNonEmpty(jsonvalue.String(row["subscription_placeholder_remark"]), "disabled")
	result.SubscriptionWebPushEnabled = truthy(row["subscription_web_push_enabled"])
	result.XrayJSONFormat = jsonvalue.String(row["xray_json_format"])
	result.RawSubscriptionSettings = json.RawMessage(mustJSON(row))
	return result, nil
}

func (r Repository) servicePlaceholderPolicy(ctx context.Context, serviceID *int64) *SubscriptionPlaceholderPolicy {
	if serviceID == nil || *serviceID <= 0 {
		return nil
	}
	var raw sql.NullString
	if err := r.db.QueryRowContext(ctx, `SELECT subscription_placeholder_settings FROM services WHERE id = ?`, *serviceID).Scan(&raw); err != nil || !raw.Valid {
		return nil
	}
	if strings.TrimSpace(raw.String) == "{}" {
		return nil
	}
	var policy SubscriptionPlaceholderPolicy
	if json.Unmarshal([]byte(raw.String), &policy) != nil {
		return nil
	}
	return &policy
}

func (r Repository) singleMapRow(ctx context.Context, query string, args ...any) (map[string]any, error) {
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "no such table") ||
			strings.Contains(strings.ToLower(err.Error()), "doesn't exist") {
			return map[string]any{}, nil
		}
		return nil, err
	}
	defer rows.Close()
	if !rows.Next() {
		return map[string]any{}, rows.Err()
	}
	cols, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	values := make([]any, len(cols))
	ptrs := make([]any, len(cols))
	for i := range values {
		ptrs[i] = &values[i]
	}
	if err := rows.Scan(ptrs...); err != nil {
		return nil, err
	}
	result := make(map[string]any, len(cols))
	for i, col := range cols {
		switch value := values[i].(type) {
		case []byte:
			result[col] = string(value)
		default:
			result[col] = value
		}
	}
	return result, rows.Err()
}

func (r Repository) subscriptionSecretKey(ctx context.Context) (string, error) {
	var secret sql.NullString
	err := r.db.QueryRowContext(ctx, `SELECT subscription_secret_key FROM auth_secrets ORDER BY id LIMIT 1`).Scan(&secret)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", fmt.Errorf("subscription secret key was not found")
		}
		return "", err
	}
	if !secret.Valid || strings.TrimSpace(secret.String) == "" {
		return "", fmt.Errorf("subscription secret key is empty")
	}
	return secret.String, nil
}

func (r Repository) uuidMasks(ctx context.Context) (map[string][]byte, error) {
	return map[string][]byte{}, nil
}

func (r Repository) ConfigLinkUser(ctx context.Context, userID int64) (ConfigLinkUser, error) {
	if userID <= 0 {
		return ConfigLinkUser{}, fmt.Errorf("user_id is required")
	}
	var item ConfigLinkUser
	var dataLimit, expire, holdDuration, serviceID, adminID sql.NullInt64
	var credentialKey, flow sql.NullString
	err := r.db.QueryRowContext(
		ctx,
		`SELECT id, username, COALESCE(runtime_username, username), status, COALESCE(used_traffic, 0), data_limit, expire, on_hold_expire_duration, service_id, credential_key, flow, admin_id FROM users WHERE id = ? AND status != 'deleted' LIMIT 1`,
		userID,
	).Scan(
		&item.ID,
		&item.Username,
		&item.RuntimeUsername,
		&item.Status,
		&item.UsedTraffic,
		&dataLimit,
		&expire,
		&holdDuration,
		&serviceID,
		&credentialKey,
		&flow,
		&adminID,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return ConfigLinkUser{}, fmt.Errorf("user not found")
		}
		return ConfigLinkUser{}, err
	}
	item.DataLimit = int64Ptr(dataLimit)
	frozen, err := freeze.Load(ctx, r.db)
	if err != nil {
		return ConfigLinkUser{}, err
	}
	item.Expire = frozen.UserExpire(item.ID, int64Ptr(serviceID), int64Ptr(expire), time.Now().UTC().Unix())
	item.OnHoldExpireDuration = int64Ptr(holdDuration)
	item.ServiceID = int64Ptr(serviceID)
	item.AdminID = int64Ptr(adminID)
	if credentialKey.Valid {
		item.CredentialKey = credentialKey.String
	}
	if flow.Valid {
		item.Flow = flow.String
	}
	if serviceFlows, err := r.serviceFlows(ctx); err != nil {
		return ConfigLinkUser{}, err
	} else if serviceFlows != nil && item.ServiceID != nil {
		item.Flow = serviceFlows[*item.ServiceID]
	}

	proxies, err := r.proxiesByUser(ctx, []int64{userID})
	if err != nil {
		return ConfigLinkUser{}, err
	}
	item.Proxies = proxies[userID]
	if item.ServiceID != nil {
		orders, err := r.serviceHostOrders(ctx, []int64{*item.ServiceID})
		if err != nil {
			return ConfigLinkUser{}, err
		}
		item.ServiceHostOrders = orders[*item.ServiceID]
	}
	return item, nil
}

// Read membership, visibility and route definitions from the same snapshot.
// Keep the authenticated service and credentials, but refresh the host order
// along with the assignments when loading hosts for a subscription.
func (r Repository) loadConfigLinkInputs(ctx context.Context, item *ConfigLinkUser, subscription bool) error {
	if item.Username == "" {
		return fmt.Errorf("username is required")
	}
	tx, err := xrayconfig.BeginConfigRead(ctx, r.db, r.dialect)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if subscription && item.ServiceID != nil && *item.ServiceID > 0 {
		item.compositeHosts, err = compositehost.List(ctx, tx, *item.ServiceID)
		if err != nil {
			return err
		}
	}
	return loadConfigLinkHostsTx(ctx, tx, item)
}

func loadConfigLinkHostsTx(ctx context.Context, tx *sql.Tx, item *ConfigLinkUser) error {
	if item.ServiceID != nil {
		id := *item.ServiceID
		flows, err := serviceFlows(ctx, tx)
		if err != nil {
			return err
		}
		if flow, ok := flows[id]; ok {
			item.Flow = flow
		}
		if item.ServiceHostOrders == nil || len(item.Hosts) == 0 {
			orders, err := serviceHostOrders(ctx, tx, []int64{id})
			if err != nil {
				return err
			}
			item.ServiceHostOrders = orders[id]
		}
	}
	var err error
	if len(item.XrayInboundsByTag) == 0 {
		item.XrayInboundsByTag, item.XrayInboundOrder, err = resolvedInboundsByTag(ctx, tx)
		if err != nil {
			return err
		}
	}
	if len(item.Hosts) == 0 {
		item.Hosts, err = readHosts(ctx, tx)
		if err != nil {
			return err
		}
	}
	if item.HostPreferences == nil && item.AdminID != nil {
		prefs, err := adminHostPreferences(ctx, tx, []int64{*item.AdminID})
		if err != nil {
			return err
		}
		item.HostPreferences = prefs[*item.AdminID]
	}
	if strings.TrimSpace(item.ServerIP) == "" {
		item.ServerIP = configServerIP(ctx, tx)
	}
	return nil
}

// Address allocation can write to the database. Finish the read transaction
// before allocating addresses or generating links.
func (r Repository) buildConfigLinks(ctx context.Context, item ConfigLinkUser, reverse bool) (ConfigLinksResponse, error) {
	masks, err := r.uuidMasks(ctx)
	if err != nil {
		return ConfigLinksResponse{}, err
	}
	if err := r.populateWGAddresses(ctx, &item, item.XrayInboundsByTag); err != nil {
		return ConfigLinksResponse{}, err
	}
	return BuildConfigLinks(item, item.XrayInboundsByTag, item.XrayInboundOrder, item.Hosts, masks, reverse)
}

func (r Repository) ResolvedInboundsByTag(ctx context.Context) (map[string]ResolvedInbound, []string, error) {
	return resolvedInboundsByTag(ctx, r.db)
}

// Both subscriptions and service validation need the same merged inbounds and
// HAProxy listener overrides. Use the caller's transaction for uncommitted edits.
type inboundQuerier interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func resolvedInboundsByTag(ctx context.Context, db inboundQuerier) (map[string]ResolvedInbound, []string, error) {
	rawConfigs, err := rawXrayConfigs(ctx, db)
	if err != nil {
		return nil, nil, err
	}
	result := map[string]ResolvedInbound{}
	order := make([]string, 0)
	for _, raw := range rawConfigs {
		inbounds := listOfMaps(raw["inbounds"])
		for _, inbound := range inbounds {
			tag := jsonvalue.String(inbound["tag"])
			protocol := jsonvalue.String(inbound["protocol"])
			if tag == "" || protocol == "" {
				continue
			}
			if !isResolvableInboundProtocol(protocol) {
				continue
			}
			resolved, err := resolveInbound(inbound)
			if err != nil {
				return nil, nil, err
			}
			if protocol == "vless" {
				routes := xrayconfig.VLESSRoutes(raw, tag)
				if existing := result[tag]; existing != nil {
					previous, _ := existing["_vlessRoutes"].([]xrayconfig.VLESSRoute)
					existing["_vlessRoutes"] = append(previous, routes...)
				} else if len(routes) > 0 {
					resolved["_vlessRoutes"] = routes
				}
			}
			if existing, exists := result[tag]; exists {
				mergeResolvedInboundMetadata(existing, resolved)
				continue
			}
			result[tag] = resolved
			order = append(order, tag)
		}
	}
	publicPorts, err := haproxyPublicPorts(ctx, db)
	if err != nil {
		return nil, nil, err
	}
	for tag, port := range publicPorts {
		if inbound, ok := result[tag]; ok {
			inbound["port"] = port
		}
	}
	return result, order, nil
}

func haproxyPublicPorts(ctx context.Context, db inboundQuerier) (map[string]int, error) {
	rows, err := db.QueryContext(ctx, `
SELECT ht.listeners
FROM haproxy_targets ht
JOIN haproxy_configs hc ON hc.id = ht.config_id
WHERE hc.enabled = 1`)
	if err != nil {
		message := strings.ToLower(err.Error())
		if strings.Contains(message, "no such table") || strings.Contains(message, "doesn't exist") {
			return map[string]int{}, nil
		}
		return nil, err
	}
	defer rows.Close()
	ports, conflicts := map[string]int{}, map[string]bool{}
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		var listeners []struct {
			ListenPort int `json:"listen_port"`
			Routes     []struct {
				Source     string `json:"source"`
				InboundTag string `json:"inbound_tag"`
			} `json:"routes"`
		}
		if err := json.Unmarshal([]byte(raw), &listeners); err != nil {
			return nil, fmt.Errorf("decode HAProxy listeners: %w", err)
		}
		for _, listener := range listeners {
			for _, route := range listener.Routes {
				tag := strings.TrimSpace(route.InboundTag)
				if route.Source != "xray" || tag == "" || conflicts[tag] {
					continue
				}
				if current, exists := ports[tag]; exists && current != listener.ListenPort {
					delete(ports, tag)
					conflicts[tag] = true
					continue
				}
				ports[tag] = listener.ListenPort
			}
		}
	}
	return ports, rows.Err()
}

func rawXrayConfigs(ctx context.Context, db inboundQuerier) ([]map[string]any, error) {
	result := make([]map[string]any, 0, 2)
	var master any
	err := db.QueryRowContext(ctx, `SELECT data FROM xray_config WHERE id = 1 LIMIT 1`).Scan(&master)
	if err != nil && err != sql.ErrNoRows {
		return nil, err
	}
	if err == nil {
		if parsed := jsonMap(master); len(parsed) > 0 {
			result = append(result, parsed)
		}
	}

	rows, err := db.QueryContext(ctx, `SELECT xray_config FROM nodes WHERE LOWER(COALESCE(status, '')) <> 'deleted' AND xray_config_mode = 'custom' AND xray_config IS NOT NULL ORDER BY id`)
	if err != nil {
		return result, nil
	}
	defer rows.Close()
	for rows.Next() {
		var raw any
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		if parsed := jsonMap(raw); len(parsed) > 0 {
			result = append(result, parsed)
		}
	}
	return result, rows.Err()
}

func (r Repository) adminLinkSettings(ctx context.Context, adminIDs []int64) (map[int64]AdminLinkSettings, error) {
	result := make(map[int64]AdminLinkSettings, len(adminIDs))
	if len(adminIDs) == 0 {
		return result, nil
	}

	query := fmt.Sprintf(
		`SELECT id, subscription_domain, subscription_settings FROM admins WHERE id IN (%s)`,
		placeholders(len(adminIDs)),
	)
	rows, err := r.db.QueryContext(ctx, query, int64Args(adminIDs)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var id int64
		var domain sql.NullString
		var settings sql.NullString
		if err := rows.Scan(&id, &domain, &settings); err != nil {
			return nil, err
		}
		item := AdminLinkSettings{AdminID: id}
		if domain.Valid && domain.String != "" {
			value := domain.String
			item.SubscriptionDomain = &value
		}
		if settings.Valid && settings.String != "" {
			item.SubscriptionSettings = json.RawMessage(settings.String)
		}
		result[id] = item
	}
	return result, rows.Err()
}

func (r Repository) inbounds(ctx context.Context) ([]Inbound, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, tag FROM inbounds ORDER BY tag`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]Inbound, 0)
	for rows.Next() {
		var item Inbound
		if err := rows.Scan(&item.ID, &item.Tag); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (r Repository) hosts(ctx context.Context) ([]Host, error) {
	return readHosts(ctx, r.db)
}

func readHosts(ctx context.Context, db inboundQuerier) ([]Host, error) {
	rows, err := db.QueryContext(ctx, `SELECT id, inbound_tag, remark, address,
		COALESCE(dns_primary, ''), COALESCE(dns_secondary, ''),
		address_options, COALESCE(address_selection_mode, ''), address_ttl_seconds,
		port, path, sni, sni_options, COALESCE(sni_selection_mode, ''), sni_ttl_seconds,
		host, host_options, COALESCE(host_selection_mode, ''), host_ttl_seconds,
		security, alpn, fingerprint, COALESCE(verify_peer_cert_by_name, ''), COALESCE(pinned_peer_cert_sha256, ''), COALESCE(host_encryption, ''), allowinsecure, is_disabled, mux_enable,
		fragment_setting, noise_setting, finalmask, random_user_agent, use_sni_as_host, client_settings
		FROM hosts ORDER BY inbound_tag, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]Host, 0)
	for rows.Next() {
		var item Host
		var port, addressTTL, sniTTL, hostTTL sql.NullInt64
		var path, sni, hostName sql.NullString
		var addressOptions, sniOptions, hostOptions sql.NullString
		var allowInsecure sql.NullBool
		var disabled, mux, randomUA, useSNI sql.NullBool
		var fragment, noise, finalMask sql.NullString
		var clientSettings sql.NullString
		if err := rows.Scan(
			&item.ID,
			&item.InboundTag,
			&item.Remark,
			&item.Address,
			&item.DNSPrimary,
			&item.DNSSecondary,
			&addressOptions,
			&item.AddressMode,
			&addressTTL,
			&port,
			&path,
			&sni,
			&sniOptions,
			&item.SNIMode,
			&sniTTL,
			&hostName,
			&hostOptions,
			&item.HostMode,
			&item.HostTTL,
			&item.Security,
			&item.ALPN,
			&item.Fingerprint,
			&item.VerifyPeerCertByName,
			&item.PinnedPeerCertSHA256,
			&item.HostEncryption,
			&allowInsecure,
			&disabled,
			&mux,
			&fragment,
			&noise,
			&finalMask,
			&randomUA,
			&useSNI,
			&clientSettings,
		); err != nil {
			return nil, err
		}
		item.Port = int64Ptr(port)
		if clientSettings.Valid {
			item.ClientSettings = jsonMap(clientSettings.String)
		}
		item.AddressOptions = parseHostOptionJSON(addressOptions)
		item.AddressMode = normalizeHostSelectionMode(item.AddressMode)
		item.AddressTTL = int64Ptr(addressTTL)
		item.Path = stringPtr(path)
		item.SNI = stringPtr(sni)
		item.SNIOptions = parseHostOptionJSON(sniOptions)
		item.SNIMode = normalizeHostSelectionMode(item.SNIMode)
		item.SNITTL = int64Ptr(sniTTL)
		item.Host = stringPtr(hostName)
		item.HostOptions = parseHostOptionJSON(hostOptions)
		item.HostMode = normalizeHostSelectionMode(item.HostMode)
		item.HostTTL = int64Ptr(hostTTL)
		item.AllowInsecure = boolPtr(allowInsecure)
		item.IsDisabled = nullBool(disabled)
		item.MuxEnable = nullBool(mux)
		item.FragmentSetting = stringPtr(fragment)
		item.NoiseSetting = stringPtr(noise)
		if finalMask.Valid {
			item.FinalMask = jsonMap(finalMask.String)
		}
		item.RandomUserAgent = nullBool(randomUA)
		item.UseSNIAsHost = nullBool(useSNI)
		result = append(result, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := attachHostServices(ctx, db, result); err != nil {
		return nil, err
	}
	return result, nil
}

// Fetch large templates only after service selection, host preferences and link
// filtering. A host with multiple ports can produce several links in any order.
func (r Repository) attachHostXrayTemplates(ctx context.Context, links ConfigLinksResponse) error {
	ids := make([]int64, 0, len(links.Metadata))
	positions := make(map[int64][]int)
	for i, meta := range links.Metadata {
		if i >= len(links.Links) || meta.hostID <= 0 || meta.XrayJSONTemplate != "" {
			continue
		}
		if scheme, supported := supportedSubscriptionScheme(links.Links[i], nil); !supported && scheme != "masque" {
			continue
		}
		if _, seen := positions[meta.hostID]; !seen {
			ids = append(ids, meta.hostID)
		}
		positions[meta.hostID] = append(positions[meta.hostID], i)
	}
	if len(ids) == 0 {
		return nil
	}
	query := fmt.Sprintf(
		`SELECT id, xray_json_template FROM hosts WHERE id IN (%s) AND xray_json_template IS NOT NULL`,
		placeholders(len(ids)),
	)
	rows, err := r.db.QueryContext(ctx, query, int64Args(ids)...)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var raw string
		if err := rows.Scan(&id, &raw); err != nil {
			return err
		}
		if raw == "" {
			return fmt.Errorf("host %d has an empty xray_json_template", id)
		}
		for _, i := range positions[id] {
			links.Metadata[i].XrayJSONTemplate = raw
		}
	}
	return rows.Err()
}

func parseHostOptionJSON(value sql.NullString) []string {
	if !value.Valid || strings.TrimSpace(value.String) == "" {
		return nil
	}
	var raw []string
	if err := json.Unmarshal([]byte(value.String), &raw); err != nil {
		return nil
	}
	return normalizeHostOptionList(raw)
}

func attachHostServices(ctx context.Context, db inboundQuerier, hosts []Host) error {
	if len(hosts) == 0 {
		return nil
	}
	ids := make([]int64, 0, len(hosts))
	index := make(map[int64]int, len(hosts))
	for i := range hosts {
		ids = append(ids, hosts[i].ID)
		index[hosts[i].ID] = i
	}
	query := fmt.Sprintf(
		`SELECT host_id, service_id FROM service_hosts WHERE host_id IN (%s) ORDER BY host_id, service_id`,
		placeholders(len(ids)),
	)
	rows, err := db.QueryContext(ctx, query, int64Args(ids)...)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var hostID, serviceID int64
		if err := rows.Scan(&hostID, &serviceID); err != nil {
			return err
		}
		if i, ok := index[hostID]; ok {
			hosts[i].ServiceIDs = append(hosts[i].ServiceIDs, serviceID)
		}
	}
	return rows.Err()
}

func (r Repository) serviceHostOrders(ctx context.Context, serviceIDs []int64) (map[int64]map[int64]int64, error) {
	return serviceHostOrders(ctx, r.db, serviceIDs)
}

func serviceHostOrders(ctx context.Context, db inboundQuerier, serviceIDs []int64) (map[int64]map[int64]int64, error) {
	result := make(map[int64]map[int64]int64, len(serviceIDs))
	if len(serviceIDs) == 0 {
		return result, nil
	}

	query := fmt.Sprintf(
		`SELECT service_id, host_id, sort FROM service_hosts WHERE service_id IN (%s) ORDER BY service_id, sort, host_id`,
		placeholders(len(serviceIDs)),
	)
	rows, err := db.QueryContext(ctx, query, int64Args(serviceIDs)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var serviceID, hostID, sort int64
		if err := rows.Scan(&serviceID, &hostID, &sort); err != nil {
			return nil, err
		}
		if result[serviceID] == nil {
			result[serviceID] = map[int64]int64{}
		}
		result[serviceID][hostID] = sort
	}
	return result, rows.Err()
}

func (r Repository) proxiesByUser(ctx context.Context, userIDs []int64) (map[int64][]StoredProxy, error) {
	result := make(map[int64][]StoredProxy, len(userIDs))
	if len(userIDs) == 0 {
		return result, nil
	}

	query := fmt.Sprintf(
		`SELECT id, user_id, type, settings FROM user_credentials WHERE user_id IN (%s) ORDER BY user_id, id`,
		placeholders(len(userIDs)),
	)
	rows, err := r.db.QueryContext(ctx, query, int64Args(userIDs)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var item StoredProxy
		var settings any
		if err := rows.Scan(&item.ID, &item.UserID, &item.Type, &settings); err != nil {
			return nil, err
		}
		item.Settings = jsonMap(settings)
		result[item.UserID] = append(result[item.UserID], item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return result, nil
}

func (r Repository) nextPlansByUser(ctx context.Context, userIDs []int64) (map[int64][]NextPlan, error) {
	result := make(map[int64][]NextPlan, len(userIDs))
	if len(userIDs) == 0 {
		return result, nil
	}

	query := fmt.Sprintf(
		`SELECT id, user_id, position, data_limit, expire, add_remaining_traffic, fire_on_either, increase_data_limit, start_on_first_connect, trigger_on FROM next_plans WHERE user_id IN (%s) ORDER BY user_id, position, id`,
		placeholders(len(userIDs)),
	)
	rows, err := r.db.QueryContext(ctx, query, int64Args(userIDs)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var item NextPlan
		var expire sql.NullInt64
		var addRemaining, fireEither, increaseLimit, startFirst sql.NullBool
		if err := rows.Scan(
			&item.ID,
			&item.UserID,
			&item.Position,
			&item.DataLimit,
			&expire,
			&addRemaining,
			&fireEither,
			&increaseLimit,
			&startFirst,
			&item.TriggerOn,
		); err != nil {
			return nil, err
		}
		item.Expire = int64Ptr(expire)
		item.AddRemainingTraffic = nullBool(addRemaining)
		item.FireOnEither = nullBool(fireEither)
		item.IncreaseDataLimit = nullBool(increaseLimit)
		item.StartOnFirstConnect = nullBool(startFirst)
		result[item.UserID] = append(result[item.UserID], item)
	}
	return result, rows.Err()
}

func placeholders(count int) string {
	if count <= 0 {
		return ""
	}
	return strings.TrimRight(strings.Repeat("?,", count), ",")
}

func int64Args(values []int64) []any {
	args := make([]any, len(values))
	for i, value := range values {
		args[i] = value
	}
	return args
}

func uniqueInt64(values []int64) []int64 {
	if len(values) == 0 {
		return nil
	}
	seen := make(map[int64]struct{}, len(values))
	result := make([]int64, 0, len(values))
	for _, value := range values {
		if value <= 0 {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	return result
}

func jsonMap(value any) map[string]any {
	var raw []byte
	switch typed := value.(type) {
	case nil:
		return map[string]any{}
	case []byte:
		raw = typed
	case string:
		raw = []byte(typed)
	default:
		raw = []byte(fmt.Sprint(typed))
	}
	if len(raw) == 0 {
		return map[string]any{}
	}
	var result map[string]any
	if err := json.Unmarshal(raw, &result); err != nil {
		return map[string]any{}
	}
	if result == nil {
		return map[string]any{}
	}
	return result
}

func int64Ptr(value sql.NullInt64) *int64 {
	if !value.Valid {
		return nil
	}
	result := value.Int64
	return &result
}

func stringPtr(value sql.NullString) *string {
	if !value.Valid {
		return nil
	}
	result := value.String
	return &result
}

func boolPtr(value sql.NullBool) *bool {
	if !value.Valid {
		return nil
	}
	result := value.Bool
	return &result
}

func nullBool(value sql.NullBool) bool {
	return value.Valid && value.Bool
}

func normalizePrefix(prefix string) string {
	cleaned := strings.TrimSpace(prefix)
	return strings.TrimRight(cleaned, "/")
}

func ensureScheme(value string) string {
	if value == "" {
		return ""
	}
	if strings.HasPrefix(value, "http://") || strings.HasPrefix(value, "https://") {
		return value
	}
	return "https://" + value
}

func normalizePath(value string) string {
	cleaned := strings.Trim(strings.TrimSpace(value), "/")
	if cleaned == "" {
		return "sub"
	}
	return cleaned
}

func normalizePorts(raw any) []int {
	if raw == nil {
		return nil
	}
	var values []any
	switch typed := raw.(type) {
	case []any:
		values = typed
	case []int:
		result := make([]int, 0, len(typed))
		seen := map[int]struct{}{}
		for _, port := range typed {
			if port >= 1 && port <= 65535 {
				if _, ok := seen[port]; !ok {
					seen[port] = struct{}{}
					result = append(result, port)
				}
			}
		}
		return result
	case string:
		text := strings.TrimSpace(typed)
		if text == "" {
			return nil
		}
		if err := json.Unmarshal([]byte(text), &values); err != nil {
			for _, part := range strings.Split(text, ",") {
				values = append(values, strings.TrimSpace(part))
			}
		}
	default:
		values = []any{typed}
	}

	result := make([]int, 0, len(values))
	seen := map[int]struct{}{}
	for _, value := range values {
		port, ok := coercePort(value)
		if !ok {
			continue
		}
		if _, exists := seen[port]; exists {
			continue
		}
		seen[port] = struct{}{}
		result = append(result, port)
	}
	return result
}

func normalizeAliases(raw any) []string {
	var values []any
	switch typed := raw.(type) {
	case nil:
		return nil
	case []any:
		values = typed
	case []string:
		values = make([]any, 0, len(typed))
		for _, value := range typed {
			values = append(values, value)
		}
	case string:
		text := strings.TrimSpace(typed)
		if text == "" {
			return nil
		}
		if err := json.Unmarshal([]byte(text), &values); err != nil {
			values = []any{text}
		}
	default:
		values = []any{typed}
	}
	result := make([]string, 0, len(values))
	seen := map[string]struct{}{}
	for _, value := range values {
		alias := strings.TrimSpace(jsonvalue.String(value))
		if alias == "" {
			continue
		}
		if _, ok := seen[alias]; ok {
			continue
		}
		seen[alias] = struct{}{}
		result = append(result, alias)
	}
	return result
}

func normalizeClientRoutingRules(raw any) []ClientRoutingRule {
	if raw == nil {
		return []ClientRoutingRule{}
	}
	text := ""
	switch typed := raw.(type) {
	case string:
		text = typed
	case []byte:
		text = string(typed)
	default:
		text = fmt.Sprint(raw)
	}
	text = strings.TrimSpace(text)
	if text == "" {
		return []ClientRoutingRule{}
	}
	var rules []ClientRoutingRule
	if err := json.Unmarshal([]byte(text), &rules); err == nil {
		if rules == nil {
			return []ClientRoutingRule{}
		}
		return rules
	}
	return []ClientRoutingRule{}
}

func mustJSON(value any) []byte {
	if value == nil {
		return []byte(`{}`)
	}
	raw, err := json.Marshal(value)
	if err != nil || len(raw) == 0 {
		return []byte(`{}`)
	}
	return raw
}

func coercePort(value any) (int, bool) {
	switch typed := value.(type) {
	case int:
		if typed >= 1 && typed <= 65535 {
			return typed, true
		}
	case int64:
		if typed >= 1 && typed <= 65535 {
			return int(typed), true
		}
	case float64:
		port := int(typed)
		if float64(port) == typed && port >= 1 && port <= 65535 {
			return port, true
		}
	case json.Number:
		port, err := strconv.Atoi(typed.String())
		if err == nil && port >= 1 && port <= 65535 {
			return port, true
		}
	case string:
		port, err := strconv.Atoi(strings.TrimSpace(typed))
		if err == nil && port >= 1 && port <= 65535 {
			return port, true
		}
	}
	return 0, false
}
