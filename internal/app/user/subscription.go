package user

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/flosch/pongo2/v6"
	"github.com/rebeccapanel/rebecca/internal/app/jsonvalue"
	outboundsubapp "github.com/rebeccapanel/rebecca/internal/app/outboundsub"
	settingsapp "github.com/rebeccapanel/rebecca/internal/app/settings"
	"github.com/rebeccapanel/rebecca/internal/app/usage"
	"github.com/rebeccapanel/rebecca/internal/app/xrayconfig"
)

const subscriptionDialectShadowrocket = "shadowrocket"

type SubscriptionClientConfig struct {
	Format      string
	Media       string
	Base64      bool
	Reverse     bool
	TemplateKey string
	AutoCurrent bool
	Dialect     string
	JSONFormat  string
	FlatJSON    bool

	warningSettings SubscriptionSettings
}

const maxMKCPMTU int64 = 1<<32 - 1

type SubscriptionRenderRequest struct {
	Identifier       string
	Username         string
	Key              string
	ClientType       string
	PushAction       string
	InboundTag       string
	HostTag          string
	UserAgent        string
	Accept           string
	URL              string
	Start            string
	End              string
	ReadOnly         bool
	WebPushPublicKey string
	Usage            usage.Service
}

type SubscriptionHTTPResponse struct {
	Status    int
	MediaType string
	Headers   map[string]string
	Body      []byte
	JSON      any
}

type subscriptionTokenPayload struct {
	UserID    int64
	Username  string
	Revision  *int64
	CreatedAt time.Time
}

var subscriptionClientConfigs = map[string]SubscriptionClientConfig{
	"clash-meta": {Format: "clash-meta", Media: "text/yaml"},
	"sing-box":   {Format: "sing-box", Media: "application/json", TemplateKey: "singbox_subscription_template"},
	"clash":      {Format: "clash", Media: "text/yaml"},
	"v2ray":      {Format: "v2ray", Media: "text/plain", Base64: true},
	"outline":    {Format: "outline", Media: "application/json"},
	"v2ray-json": {Format: "v2ray-json", Media: "application/json", TemplateKey: "v2ray_subscription_template"},
	"xray-json":  {Format: "xray-json", Media: "application/json", TemplateKey: "v2ray_subscription_template"},
	"v2ray-json-flat": {
		Format: "v2ray-json", Media: "application/json", TemplateKey: "v2ray_subscription_template", JSONFormat: xrayJSONFormatFlat,
	},
	"v2ray-json-legacy": {
		Format: "v2ray-json", Media: "application/json", TemplateKey: "v2ray_subscription_template", JSONFormat: xrayJSONFormatLegacy,
	},
	"happ":         {Format: "v2ray-json", Media: "application/json", TemplateKey: "happ_subscription_template"},
	"v2raytun":     {Format: "v2ray", Media: "text/plain", Base64: true},
	"throne":       {Format: "v2ray", Media: "text/plain", Base64: true},
	"shadowrocket": {Format: "v2ray", Media: "text/plain", Base64: true, Dialect: subscriptionDialectShadowrocket},
	"karing":       {Format: "v2ray", Media: "text/plain", Base64: true},
	"hiddify":      {Format: "v2ray", Media: "text/plain", Base64: true},
	"clash-mi":     {Format: "clash-meta", Media: "text/yaml"},
	"incy":         {Format: "v2ray-json", Media: "application/json", TemplateKey: "incy_subscription_template"},
	"passwall":     {Format: "v2ray", Media: "text/plain", Base64: true},
	"nekobox":      {Format: "v2ray", Media: "text/plain", Base64: true},
	"openvpn":      {Format: "openvpn", Media: "application/x-openvpn-profile"},
	"wireguard":    {Format: "wireguard", Media: "application/x-wireguard-profile"},
	"amneziawg":    {Format: "amneziawg", Media: "application/x-wireguard-profile"},
}

const (
	xrayJSONFormatFlat   = "flat"
	xrayJSONFormatLegacy = "legacy"
)

func NormalizeSubscriptionClientType(value string) (string, bool) {
	value = strings.ToLower(strings.TrimSpace(value))
	value = strings.ReplaceAll(value, "_", "-")
	switch value {
	case "json":
		value = "v2ray-json"
	case "clashmeta", "clash.meta", "mihomo", "clash-mihomo":
		value = "clash-meta"
	case "clashmi":
		value = "clash-mi"
	case "singbox", "sing":
		value = "sing-box"
	case "hiddify-next", "hiddifynext", "hiddifynextx":
		value = "hiddify"
	case "v2ray-tun", "v2ray-tunnel", "v2raytun-plus":
		value = "v2raytun"
	case "thron", "throne-vpn", "thronevpn":
		value = "throne"
	case "nekobox-plus", "nekoboxplus", "nekobox+":
		value = "nekobox"
	case "passwall2":
		value = "passwall"
	case "wg":
		value = "wireguard"
	case "awg", "amnezia-wg":
		value = "amneziawg"
	}
	_, ok := subscriptionClientConfigs[value]
	return value, ok
}

func (s Service) RenderSubscription(ctx context.Context, req SubscriptionRenderRequest) (SubscriptionHTTPResponse, error) {
	user, err := s.resolveSubscriptionUser(ctx, req)
	if err != nil {
		return SubscriptionHTTPResponse{}, err
	}
	settings := s.effectiveSettings(ctx, user.AdminID, user.ServiceID)
	placeholderRemark := subscriptionPlaceholderRemark(user, settings)
	if wantsSubscriptionHTML(req) && req.ClientType == "" {
		html, err := s.renderSubscriptionHTML(ctx, user, req, settings)
		if err != nil {
			return SubscriptionHTTPResponse{}, err
		}
		return SubscriptionHTTPResponse{
			Status:    200,
			MediaType: "text/html; charset=utf-8",
			Body:      []byte(html),
		}, nil
	}
	if !req.ReadOnly {
		_ = s.repo.updateSubscriptionAccess(ctx, user.ID, req.UserAgent)
	}
	if req.ClientType == "openvpn" {
		if placeholderRemark != "" {
			return subscriptionPlaceholderProfile(user, req, settings, placeholderRemark, "application/x-openvpn-profile", ".ovpn"), nil
		}
		return s.generateOVProfile(ctx, user, req)
	}
	if req.ClientType == "wireguard" {
		if placeholderRemark != "" {
			return subscriptionPlaceholderProfile(user, req, settings, placeholderRemark, "application/x-wireguard-profile", ".conf"), nil
		}
		return s.generateWGProfile(ctx, user, req)
	}
	if req.ClientType == "amneziawg" {
		if placeholderRemark != "" {
			return subscriptionPlaceholderProfile(user, req, settings, placeholderRemark, "application/x-wireguard-profile", ".conf"), nil
		}
		return s.generateAWGProfile(ctx, user, req)
	}
	clientType := req.ClientType
	if clientType == "" {
		clientType = selectSubscriptionClientType(req.UserAgent, settings)
	}
	if clientType == "blocked" {
		return SubscriptionHTTPResponse{
			MediaType: "text/plain",
			Body:      []byte(""),
		}, nil
	}
	config, ok := subscriptionClientConfigs[clientType]
	if !ok {
		return SubscriptionHTTPResponse{}, clientError(404, "Unsupported client type")
	}
	config.AutoCurrent = req.ClientType == "" && config.Format == "v2ray-json"
	config.warningSettings = settings
	config.FlatJSON = jsonvalue.FirstNonEmpty(config.JSONFormat, settings.XrayJSONFormat) != xrayJSONFormatLegacy
	body, err := s.generateSubscriptionConfig(ctx, user, config, placeholderRemark)
	if err != nil {
		return SubscriptionHTTPResponse{}, err
	}
	return SubscriptionHTTPResponse{
		Status:    200,
		MediaType: config.Media,
		Headers:   subscriptionHeaders(user, req, settings),
		Body:      []byte(body),
	}, nil
}

func WantsSubscriptionHTML(req SubscriptionRenderRequest) bool {
	return wantsSubscriptionHTML(req)
}

func wantsSubscriptionHTML(req SubscriptionRenderRequest) bool {
	if strings.TrimSpace(req.ClientType) != "" {
		return false
	}
	accept := strings.ToLower(req.Accept)
	return strings.Contains(accept, "text/html") || strings.Contains(accept, "application/xhtml+xml")
}

func (s Service) SubscriptionInfo(ctx context.Context, req SubscriptionRenderRequest) (map[string]any, error) {
	user, err := s.resolveSubscriptionUser(ctx, req)
	if err != nil {
		return nil, err
	}
	settings := s.effectiveSettings(ctx, user.AdminID, user.ServiceID)
	if count, err := s.repo.UserOnlineCount(ctx, user.ID); err == nil {
		user.OnlineCount = count
	}
	if remark := subscriptionPlaceholderRemark(user, settings); remark != "" {
		user = redactPlaceholderUser(user, remark)
	} else {
		links, err := s.ConfigLinks(ctx, ConfigLinksRequest{UserID: user.ID, User: user.configUser, target: targetOrdinary})
		if err != nil {
			return nil, err
		}
		user.Links = links.Links
	}
	announce, announceURL := subscriptionAnnounce(user, settings, req.URL)
	vpnInfo, err := s.subscriptionVPNInfo(ctx, user, req.URL, settings)
	if err != nil {
		return nil, err
	}
	info := map[string]any{
		"user":         user,
		"announce":     announce,
		"announce_url": announceURL,
	}
	for key, value := range vpnInfo {
		info[key] = value
	}
	return info, nil
}

func (s Service) subscriptionVPNInfo(ctx context.Context, user UserDetail, subscriptionURL string, settings SubscriptionSettings) (map[string]any, error) {
	if subscriptionPlaceholderRemark(user, settings) != "" {
		return emptySubscriptionVPNInfo(), nil
	}
	ovProfiles, err := s.OVDownloadProfiles(ctx, user, subscriptionURL)
	if err != nil {
		return nil, err
	}
	ovLinks := make([]string, 0, len(ovProfiles))
	for _, profile := range ovProfiles {
		if strings.TrimSpace(profile.DownloadURL) != "" {
			ovLinks = append(ovLinks, profile.DownloadURL)
		}
	}
	wgProfiles, err := s.WGDownloadProfiles(ctx, user, subscriptionURL)
	if err != nil {
		return nil, err
	}
	wgDownloads := make([]string, 0, len(wgProfiles))
	wgLinks := make([]string, 0, len(wgProfiles))
	for _, profile := range wgProfiles {
		if strings.TrimSpace(profile.DownloadURL) != "" {
			wgDownloads = append(wgDownloads, profile.DownloadURL)
		}
		if strings.TrimSpace(profile.Link) != "" {
			wgLinks = append(wgLinks, profile.Link)
		}
	}
	awgProfiles, err := s.AWGDownloadProfiles(ctx, user, subscriptionURL)
	if err != nil {
		return nil, err
	}
	awgDownloads := make([]string, 0, len(awgProfiles))
	for _, profile := range awgProfiles {
		if strings.TrimSpace(profile.DownloadURL) != "" {
			awgDownloads = append(awgDownloads, profile.DownloadURL)
		}
	}
	l2tpItems, err := s.L2TPInfos(ctx, user, subscriptionURL)
	if err != nil {
		return nil, err
	}
	pptpItems, err := s.PPTPInfos(ctx, user, subscriptionURL)
	if err != nil {
		return nil, err
	}
	ikev2Items, err := s.IKEv2Infos(ctx, user, subscriptionURL)
	if err != nil {
		return nil, err
	}
	anyConnectItems, err := s.AnyConnectInfos(ctx, user, subscriptionURL)
	if err != nil {
		return nil, err
	}
	sstpItems, err := s.SSTPInfos(ctx, user, subscriptionURL)
	if err != nil {
		return nil, err
	}
	greItems, err := s.GREInfos(ctx, user, subscriptionURL)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"openvpn": map[string]any{
			"downloads": ovLinks,
			"profiles":  ovProfiles,
		},
		"wireguard": map[string]any{
			"downloads": wgDownloads,
			"links":     wgLinks,
			"profiles":  wgProfiles,
		},
		"amneziawg":  map[string]any{"downloads": awgDownloads, "profiles": awgProfiles},
		"l2tp":       l2tpItems,
		"pptp":       pptpItems,
		"ikev2":      ikev2Items,
		"anyconnect": anyConnectItems,
		"sstp":       sstpItems,
		"gre":        greItems,
	}, nil
}

func (s Service) SubscriptionUsage(ctx context.Context, req SubscriptionRenderRequest) (map[string]any, error) {
	user, err := s.resolveSubscriptionUser(ctx, req)
	if err != nil {
		return nil, err
	}
	start, end, err := subscriptionUsageRange(req.Start, req.End)
	if err != nil {
		return nil, clientError(400, "Invalid date range or format")
	}
	daily, err := req.Usage.UserUsageTimeseries(ctx, usage.UsageRequest{
		UserID:      user.ID,
		Start:       start.Format(time.RFC3339Nano),
		End:         end.Format(time.RFC3339Nano),
		Granularity: "day",
	})
	if err != nil {
		return nil, err
	}
	hourly := []map[string]any{}
	if sameUTCDate(start, end) {
		rows, err := req.Usage.UserUsageTimeseries(ctx, usage.UsageRequest{
			UserID:      user.ID,
			Start:       start.Format(time.RFC3339Nano),
			End:         end.Format(time.RFC3339Nano),
			Granularity: "hour",
		})
		if err != nil {
			return nil, err
		}
		for _, row := range rows {
			hourly = append(hourly, map[string]any{"timestamp": row.Timestamp, "used_traffic": row.UsedTraffic})
		}
	}
	nodes, err := req.Usage.UserUsageByNodes(ctx, usage.UsageRequest{
		UserID: user.ID,
		Start:  start.Format(time.RFC3339Nano),
		End:    end.Format(time.RFC3339Nano),
	})
	if err != nil {
		return nil, err
	}
	usages := make([]map[string]any, 0, len(daily))
	for _, row := range daily {
		date := row.Timestamp
		if len(date) >= 10 {
			date = date[:10]
		}
		usages = append(usages, map[string]any{"date": date, "used_traffic": row.UsedTraffic})
	}
	return map[string]any{
		"username":      user.Username,
		"start":         start.Format(time.RFC3339Nano),
		"end":           end.Format(time.RFC3339Nano),
		"usages":        usages,
		"hourly_usages": hourly,
		"node_usages":   nodes,
	}, nil
}

func (s Service) ResolveSubscriptionAlias(ctx context.Context, path string, query url.Values) (SubscriptionRenderRequest, bool, error) {
	settings, err := s.repo.subscriptionSettings(ctx)
	if err != nil {
		return SubscriptionRenderRequest{}, false, err
	}
	if req, ok := resolvePrefixedSubscriptionPath(path, "/sub/"); ok {
		return req, true, nil
	}
	if configured := "/" + normalizePath(settings.SubscriptionPath) + "/"; configured != "/sub/" {
		if req, ok := resolvePrefixedSubscriptionPath(path, configured); ok {
			return req, true, nil
		}
	}
	if clean := strings.TrimRight(path, "/"); clean == "/api/v1/client/subscribe" {
		identifier := jsonvalue.FirstNonEmpty(query.Get("token"), query.Get("key"), query.Get("identifier"))
		if identifier == "" {
			return SubscriptionRenderRequest{}, true, clientError(400, "Provide token, key, or identifier")
		}
		return SubscriptionRenderRequest{Identifier: identifier}, true, nil
	}
	if strings.HasPrefix(path, "/api/v1/client/subscribe/") {
		identifier := strings.Trim(strings.TrimPrefix(path, "/api/v1/client/subscribe/"), "/")
		if identifier != "" {
			return SubscriptionRenderRequest{Identifier: identifier}, true, nil
		}
	}
	for _, alias := range settings.SubscriptionAliases {
		if identifier := matchSubscriptionQueryAlias(alias, path, query); identifier != "" {
			return SubscriptionRenderRequest{Identifier: identifier}, true, nil
		}
		if identifier := matchSubscriptionPathAlias(alias, path); identifier != "" {
			return SubscriptionRenderRequest{Identifier: identifier}, true, nil
		}
	}
	return SubscriptionRenderRequest{}, false, nil
}

func (s Service) ResolveSubscriptionUser(ctx context.Context, req SubscriptionRenderRequest) (UserDetail, SubscriptionSettings, error) {
	user, err := s.resolveSubscriptionUser(ctx, req)
	if err != nil {
		return UserDetail{}, SubscriptionSettings{}, err
	}
	return user, s.effectiveSettings(ctx, user.AdminID, user.ServiceID), nil
}

func (s Service) resolveSubscriptionUser(ctx context.Context, req SubscriptionRenderRequest) (UserDetail, error) {
	if req.Username != "" || req.Key != "" {
		if strings.TrimSpace(req.Username) == "" {
			return UserDetail{}, clientError(404, "Not Found")
		}
		return s.repo.subscriptionUserByKey(ctx, req.Username, req.Key)
	}
	secret, err := s.repo.subscriptionSecretKey(ctx)
	if err != nil {
		return UserDetail{}, err
	}
	for _, candidate := range candidateIdentifiers(req.Identifier) {
		if payload, ok := parseSubscriptionToken(candidate, secret); ok {
			return s.subscriptionTokenUser(ctx, payload)
		}
		user, err := s.repo.subscriptionUserByKey(ctx, "", candidate)
		if err == nil {
			return user, nil
		}
		var mutationErr MutationError
		if !errors.As(err, &mutationErr) || mutationErr.Status != 404 {
			return UserDetail{}, err
		}
	}
	return UserDetail{}, clientError(404, "Not Found")
}

func (s Service) subscriptionTokenUser(ctx context.Context, payload subscriptionTokenPayload) (UserDetail, error) {
	var err error
	id := payload.UserID
	if id == 0 {
		username, err := s.repo.legacyTokenUsername(ctx, payload.Username)
		if err != nil {
			return UserDetail{}, err
		}
		id, err = s.repo.subscriptionUserIDAt(ctx, username, payload.CreatedAt)
		if err != nil {
			return UserDetail{}, err
		}
	}
	user, err := s.repo.subscriptionUserByID(ctx, id)
	if err != nil {
		return UserDetail{}, err
	}
	created, ok := parseDBTime(user.CreatedAt)
	if !ok || created.After(payload.CreatedAt) {
		return UserDetail{}, clientError(404, "Not Found")
	}
	if payload.Revision != nil {
		if *payload.Revision != user.subscriptionRevision {
			return UserDetail{}, clientError(404, "Not Found")
		}
		return user, nil
	}
	// Legacy issuers used second precision and could round up. Reject links
	// near a recorded revocation rather than extend their authority.
	revoked, hasRevoked, err := s.repo.subscriptionRevokedAt(ctx, user.ID)
	if err != nil {
		return UserDetail{}, err
	}
	if hasRevoked && !payload.CreatedAt.After(revoked.Add(time.Second)) {
		return UserDetail{}, clientError(404, "Not Found")
	}
	return user, nil
}

func (s Service) effectiveSettings(ctx context.Context, adminID, serviceID *int64) SubscriptionSettings {
	settings, err := s.repo.subscriptionSettings(ctx)
	if err != nil {
		return SubscriptionSettings{SubscriptionProfileTitle: "Subscription", SubscriptionSupportURL: "https://t.me/", SubscriptionUpdateInterval: "12", SubscriptionPath: "sub"}
	}
	admin := AdminLinkSettings{}
	if adminID != nil && *adminID > 0 {
		admins, err := s.repo.adminLinkSettings(ctx, []int64{*adminID})
		if err == nil {
			admin = admins[*adminID]
		}
	}
	return applyServicePlaceholderPolicy(effectiveSubscriptionSettings(settings, admin), s.repo.servicePlaceholderPolicy(ctx, serviceID), admin.SubscriptionSettings, serviceID)
}

func (s Service) generateSubscriptionConfig(ctx context.Context, user UserDetail, config SubscriptionClientConfig, placeholderRemark string) (string, error) {
	target := targetOrdinary
	if config.Format == "v2ray-json" || config.Format == "xray-json" {
		target = targetXray
	}
	connectable := ConfigLinksResponse{}
	if placeholderRemark != "" {
		connectable = ConfigLinksResponse{Links: []string{subscriptionPlaceholderLink(placeholderRemark, config.Format)}, Metadata: []ConfigLinkMetadata{{}}}
	} else {
		links, err := s.ConfigLinks(ctx, ConfigLinksRequest{UserID: user.ID, User: user.configUser, Reverse: config.Reverse, target: target})
		if err != nil {
			return "", err
		}
		connectable = links.forClient(target == targetXray)
		for _, remark := range subscriptionWarningRemarks(user, config.warningSettings, time.Now()) {
			for len(connectable.Metadata) < len(connectable.Links) {
				connectable.Metadata = append(connectable.Metadata, ConfigLinkMetadata{})
			}
			connectable.Links = append(connectable.Links, subscriptionPlaceholderLink(remark, config.Format))
			connectable.Metadata = append(connectable.Metadata, ConfigLinkMetadata{})
		}
	}
	raw := connectable.Links
	switch config.Format {
	case "v2ray":
		if config.Dialect == subscriptionDialectShadowrocket {
			for i, link := range raw {
				raw[i] = shadowrocketShareLink(link)
			}
		}
		content := strings.Join(raw, "\n")
		if config.Base64 {
			return base64.StdEncoding.EncodeToString([]byte(content)), nil
		}
		return content, nil
	case "outline":
		if configLinksHaveUnrepresentedFinalMask(connectable, "ss") {
			return "", fmt.Errorf("Outline cannot represent Xray FinalMask; use xray-json output")
		}
		servers := make([]string, 0, len(raw))
		for i, link := range raw {
			parsed, parseErr := parseSubscriptionShareURL(link)
			scheme, knownScheme := supportedSubscriptionScheme(link, parsed)
			if parseErr != nil && knownScheme {
				return "", subscriptionLinkConversionError("Outline", i, scheme, parseErr)
			}
			if parseErr == nil && parsed.Scheme == "ss" && shadowsocksHasNativeStreamSettings(parsed) {
				return "", fmt.Errorf("Outline cannot represent Shadowsocks Xray transport or TLS; use raw or xray-json output")
			}
			if strings.HasPrefix(strings.ToLower(strings.TrimSpace(link)), "ss://") {
				servers = append(servers, link)
			}
		}
		return marshalPretty(map[string]any{"servers": servers})
	case "v2ray-json", "xray-json":
		body, err := s.xraySubscription(ctx, user.AdminID, config, connectable)
		if err != nil || !config.FlatJSON {
			return body, err
		}
		return flattenXrayJSONSubscription(body)
	case "sing-box":
		if configLinksHaveUnrepresentedFinalMask(connectable, "") {
			return "", fmt.Errorf("sing-box cannot safely represent Xray FinalMask; use xray-json output")
		}
		templateKey := jsonvalue.FirstNonEmpty(config.TemplateKey, "singbox_subscription_template")
		return renderSingBoxSubscription(
			withGeckoPacketSizes(raw, connectable.Metadata),
			s.subscriptionTemplateContent(ctx, templateKey, user.AdminID),
			s.subscriptionTemplateContent(ctx, "singbox_settings_template", user.AdminID),
			connectable.hasGroups,
		)
	case "clash", "clash-meta":
		if configLinksHaveUnrepresentedFinalMask(connectable, "") {
			return "", fmt.Errorf("Mihomo cannot safely represent Xray FinalMask; use xray-json output")
		}
		return renderClashSubscription(jsonvalue.FirstNonEmpty(placeholderRemark, user.Username), withGeckoPacketSizes(raw, connectable.Metadata), config.Format == "clash-meta", connectable.hasGroups)
	default:
		return "", clientError(404, "Unsupported client type")
	}
}

func subscriptionPlaceholderRemark(user UserDetail, settings SubscriptionSettings) string {
	if policy := settings.SubscriptionPlaceholderPolicy; policy != nil {
		if !policy.Enabled {
			return ""
		}
		var remark string
		switch strings.ToLower(strings.TrimSpace(user.Status)) {
		case "expired":
			remark = jsonvalue.FirstNonEmpty(strings.TrimSpace(policy.ExpiredRemark), "Subscription expired")
		case "limited":
			remark = jsonvalue.FirstNonEmpty(strings.TrimSpace(policy.LimitedRemark), "Traffic limit reached")
		case "disabled":
			remark = jsonvalue.FirstNonEmpty(strings.TrimSpace(policy.DisabledRemark), "Subscription disabled")
		default:
			return ""
		}
		return formatSubscriptionPlaceholderRemark(user, remark)
	}
	if !settings.SubscriptionPlaceholderEnabled {
		return ""
	}
	switch strings.ToLower(strings.TrimSpace(user.Status)) {
	case "expired", "limited", "disabled":
	default:
		return ""
	}
	remark := jsonvalue.FirstNonEmpty(strings.TrimSpace(settings.SubscriptionPlaceholderRemark), "disabled")
	return formatSubscriptionPlaceholderRemark(user, remark)
}

func subscriptionWarningRemarks(user UserDetail, settings SubscriptionSettings, now time.Time) []string {
	policy := settings.SubscriptionPlaceholderPolicy
	if policy == nil || policy.Warnings == nil || !strings.EqualFold(strings.TrimSpace(user.Status), "active") {
		return nil
	}
	warnings := policy.Warnings
	remarks := []string{}
	if warnings.UsagePercent > 0 && user.DataLimit != nil && *user.DataLimit > 0 &&
		float64(user.UsedTraffic)*100 >= float64(*user.DataLimit)*float64(warnings.UsagePercent) {
		remarks = append(remarks, formatSubscriptionPlaceholderRemark(user, jsonvalue.FirstNonEmpty(warnings.UsageRemark, "{DATA_LEFT} of traffic left")))
	}
	if warnings.ExpiryDays > 0 && user.Expire != nil && *user.Expire > 0 {
		left := *user.Expire - now.Unix()
		if left > 0 && left <= int64(warnings.ExpiryDays)*24*60*60 {
			remarks = append(remarks, formatSubscriptionPlaceholderRemark(user, jsonvalue.FirstNonEmpty(warnings.ExpiryRemark, "{DAYS_LEFT} days left")))
		}
	}
	return remarks
}

func formatSubscriptionPlaceholderRemark(user UserDetail, remark string) string {
	return applyFormat(remark, configFormatVariables(ConfigLinkUser{
		ID:                   user.ID,
		Username:             user.Username,
		Status:               user.Status,
		UsedTraffic:          user.UsedTraffic,
		DataLimit:            user.DataLimit,
		Expire:               user.Expire,
		OnHoldExpireDuration: user.OnHoldExpireDuration,
	}))
}

func subscriptionPlaceholderLink(remark string, format string) string {
	if format == "outline" {
		credentials := base64.RawURLEncoding.EncodeToString([]byte("aes-128-gcm:disabled"))
		return "ss://" + credentials + "@127.0.0.1:1#" + url.PathEscape(remark)
	}
	payload, _ := json.Marshal(map[string]any{
		"add": "127.0.0.1", "aid": "0", "host": "", "id": "00000000-0000-0000-0000-000000000000",
		"net": "tcp", "path": "", "port": "1", "ps": remark, "scy": "auto", "tls": "", "type": "none", "v": "2",
	})
	return "vmess://" + base64.StdEncoding.EncodeToString(payload)
}

func subscriptionPlaceholderProfile(user UserDetail, req SubscriptionRenderRequest, settings SubscriptionSettings, remark string, mediaType string, extension string) SubscriptionHTTPResponse {
	headers := subscriptionHeaders(user, req, settings)
	headers["content-disposition"] = `attachment; filename="` + user.Username + extension + `"`
	return SubscriptionHTTPResponse{Status: 200, MediaType: mediaType, Headers: headers, Body: []byte("# " + remark + "\n")}
}

func emptySubscriptionVPNInfo() map[string]any {
	return map[string]any{
		"openvpn":   map[string]any{"downloads": []string{}, "profiles": []OVProfile{}},
		"wireguard": map[string]any{"downloads": []string{}, "links": []string{}, "profiles": []WGProfile{}},
		"amneziawg": map[string]any{"downloads": []string{}, "profiles": []WGProfile{}},
		"l2tp":      []L2TPInfo{}, "pptp": []PPTPInfo{}, "ikev2": []RemoteAccessInfo{}, "anyconnect": []RemoteAccessInfo{}, "sstp": []RemoteAccessInfo{}, "gre": []RemoteAccessInfo{},
	}
}

func connectableSubscriptionLinks(links []string) []string {
	return connectableConfigLinks(ConfigLinksResponse{Links: links}).Links
}

func connectableConfigLink(link string) bool {
	parsed, err := parseSubscriptionShareURL(link)
	return err != nil || !strings.EqualFold(parsed.Hostname(), "x")
}

func connectableConfigLinks(response ConfigLinksResponse) ConfigLinksResponse {
	filtered := ConfigLinksResponse{
		Links:      make([]string, 0, len(response.Links)),
		Metadata:   make([]ConfigLinkMetadata, 0, len(response.Links)),
		hasGroups:  response.hasGroups,
		composites: response.composites,
	}
	for i, link := range response.Links {
		if !connectableConfigLink(link) {
			continue
		}
		filtered.Links = append(filtered.Links, link)
		if i < len(response.Metadata) {
			filtered.Metadata = append(filtered.Metadata, response.Metadata[i])
		} else {
			filtered.Metadata = append(filtered.Metadata, ConfigLinkMetadata{})
		}
	}
	return filtered
}

func configLinksRequireCurrentFinalMask(response ConfigLinksResponse) bool {
	requiresCurrent := func(metadata ConfigLinkMetadata) bool {
		return len(metadata.FinalMask) > 0 && xrayJSONStableFinalMaskValueCompatibilityError(metadata.FinalMask) != nil
	}
	for _, metadata := range response.Metadata {
		if requiresCurrent(metadata) {
			return true
		}
	}
	for _, profile := range response.composites {
		for _, route := range profile.routes {
			if requiresCurrent(route.metadata) {
				return true
			}
		}
	}
	return false
}

func configLinksHaveUnrepresentedFinalMask(response ConfigLinksResponse, scheme string) bool {
	for i, metadata := range response.Metadata {
		if len(metadata.FinalMask) == 0 || i >= len(response.Links) {
			continue
		}
		link := response.Links[i]
		parsed, _ := parseSubscriptionShareURL(link)
		matchesScheme := scheme == "" || (parsed != nil && strings.EqualFold(parsed.Scheme, scheme))
		if matchesScheme && !hysteriaFinalMaskIsNative(link, metadata.FinalMask) {
			return true
		}
	}
	return false
}

func geckoPacketRange(value string) (int, int, bool) {
	low, high, ranged := strings.Cut(strings.TrimSpace(value), "-")
	if !ranged {
		high = low
	}
	minimum, minErr := strconv.Atoi(strings.TrimSpace(low))
	maximum, maxErr := strconv.Atoi(strings.TrimSpace(high))
	if minErr != nil || maxErr != nil || minimum <= 0 || minimum > maximum || maximum > 2048 {
		return 0, 0, false
	}
	return minimum, maximum, true
}

func withGeckoPacketSizes(links []string, metadata []ConfigLinkMetadata) []string {
	result := append([]string(nil), links...)
	for i, link := range result {
		if i >= len(metadata) || !strings.Contains(link, "obfs=gecko") {
			continue
		}
		for _, mask := range listOfMaps(metadata[i].FinalMask["udp"]) {
			minimum, maximum, valid := geckoPacketRange(jsonvalue.String(mapValue(mask["settings"])["packetSize"]))
			if !valid || !strings.EqualFold(jsonvalue.String(mask["type"]), "salamander") {
				continue
			}
			base, fragment, _ := strings.Cut(link, "#")
			result[i] = fmt.Sprintf("%s&obfs-min-packet-size=%d&obfs-max-packet-size=%d#%s", base, minimum, maximum, fragment)
		}
	}
	return result
}

func geckoPacketSizes(query url.Values) (int, int) {
	minimum, maximum, valid := geckoPacketRange(query.Get("obfs-min-packet-size") + "-" + query.Get("obfs-max-packet-size"))
	if !valid {
		return 512, 1200
	}
	return minimum, maximum
}

func hysteriaFinalMaskIsNative(link string, finalMask map[string]any) bool {
	lower := strings.ToLower(strings.TrimSpace(link))
	if !strings.HasPrefix(lower, "hysteria2://") && !strings.HasPrefix(lower, "hy2://") {
		return false
	}
	for key, raw := range finalMask {
		switch key {
		case "tcp":
			masks, ok := raw.([]any)
			if !ok || len(masks) > 0 {
				return false
			}
		case "udp":
			masks, ok := raw.([]any)
			if !ok || len(masks) > 1 {
				return false
			}
			if len(masks) == 0 {
				continue
			}
			mask, ok := masks[0].(map[string]any)
			if !ok || len(mask) > 2 || !strings.EqualFold(jsonvalue.String(mask["type"]), "salamander") {
				return false
			}
			settings, ok := mask["settings"].(map[string]any)
			if !ok || strings.TrimSpace(jsonvalue.String(settings["password"])) == "" {
				return false
			}
			for setting, value := range settings {
				if setting == "packetSize" && jsonvalue.String(value) != "" {
					if _, _, valid := geckoPacketRange(jsonvalue.String(value)); !valid {
						return false
					}
				}
				if setting != "password" && setting != "packetSize" {
					return false
				}
			}
		case "quicParams":
			quic, ok := raw.(map[string]any)
			if !ok || len(quic) > 2 {
				return false
			}
			if len(quic) == 0 {
				continue
			}
			for setting, value := range quic {
				switch setting {
				case "debug":
					debug, ok := value.(bool)
					if !ok || debug {
						return false
					}
				case "udpHop":
					hop, ok := value.(map[string]any)
					if !ok || len(hop) > 2 {
						return false
					}
					if len(hop) == 0 {
						continue
					}
					if strings.TrimSpace(jsonvalue.String(hop["ports"])) == "" {
						return false
					}
					for hopSetting, hopValue := range hop {
						if hopSetting != "ports" && (hopSetting != "interval" || (jsonvalue.String(hopValue) != "" && jsonvalue.String(hopValue) != "30")) {
							return false
						}
					}
				default:
					return false
				}
			}
		default:
			return false
		}
	}
	return len(finalMask) > 0
}

func (s Service) subscriptionTemplateContent(ctx context.Context, templateKey string, adminID *int64) string {
	if s.templates == nil {
		return ""
	}
	templateContent, err := s.templates.ReadTemplateContent(ctx, templateKey, adminID)
	if err != nil {
		return ""
	}
	return templateContent.Content
}

func (r Repository) subscriptionUserByID(ctx context.Context, id int64) (UserDetail, error) {
	if id <= 0 {
		return UserDetail{}, clientError(404, "Not Found")
	}
	user, err := r.userGet(ctx, UserGetRequest{
		UserID: id,
		Admin:  AdminContext{Username: "__subscription__", Role: "sudo", CanViewTraffic: true, CanSortTraffic: true},
	}, false)
	if err != nil {
		var mutationErr MutationError
		if errors.As(err, &mutationErr) && mutationErr.Status == 404 {
			return UserDetail{}, clientError(404, "Not Found")
		}
		return UserDetail{}, err
	}
	return user, nil
}

func (r Repository) legacyTokenUsername(ctx context.Context, tokenUsername string) (string, error) {
	var exact string
	err := r.db.QueryRowContext(ctx, `SELECT username FROM users WHERE username = ? AND status != 'deleted' LIMIT 1`, tokenUsername).Scan(&exact)
	if err == nil {
		return exact, nil
	}
	if err != sql.ErrNoRows {
		return "", err
	}
	var aliased string
	err = r.db.QueryRowContext(ctx, `SELECT username FROM users WHERE subscription_token = ? AND status != 'deleted' ORDER BY id LIMIT 1`, tokenUsername).Scan(&aliased)
	if err == nil {
		return aliased, nil
	}
	if err != sql.ErrNoRows {
		return "", err
	}
	return tokenUsername, nil
}

func scanSubscriptionUserIDs(rows *sql.Rows) ([]int64, error) {
	defer rows.Close()
	ids := []int64{}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return ids, nil
}

func (r Repository) subscriptionRevokedAt(ctx context.Context, userID int64) (time.Time, bool, error) {
	var value any
	err := r.db.QueryRowContext(ctx, `SELECT sub_revoked_at FROM users WHERE id = ? LIMIT 1`, userID).Scan(&value)
	if err != nil {
		if err == sql.ErrNoRows {
			return time.Time{}, false, nil
		}
		return time.Time{}, false, err
	}
	parsed, ok := parseDBTime(value)
	return parsed, ok, nil
}

func (r Repository) updateSubscriptionAccess(ctx context.Context, userID int64, userAgent string) error {
	now := time.Now().UTC()
	userAgent = strings.TrimSpace(userAgent)
	if value := []rune(userAgent); len(value) > 512 {
		userAgent = string(value[:512])
	}
	r.cache.mu.Lock()
	if cached, ok := r.cache.subscriptionAccess[userID]; ok && cached.userAgent == userAgent && now.Before(cached.expiresAt) {
		r.cache.mu.Unlock()
		return nil
	}
	r.cache.mu.Unlock()
	result, err := r.db.ExecContext(ctx, `UPDATE user_subscription_access
SET updated_at = ?, user_agent = ?
WHERE user_id = ? AND (updated_at < ? OR COALESCE(user_agent, '') <> ?)`,
		dbTime(now), userAgent, userID, dbTime(now.Add(-time.Minute)), userAgent)
	if err != nil {
		return err
	}
	if affected, err := result.RowsAffected(); err == nil && affected > 0 {
		r.rememberSubscriptionAccess(userID, userAgent, now)
		return nil
	}
	query := `INSERT IGNORE INTO user_subscription_access (user_id, updated_at, user_agent) VALUES (?, ?, ?)`
	if r.dialect == "sqlite" {
		query = `INSERT INTO user_subscription_access (user_id, updated_at, user_agent) VALUES (?, ?, ?) ON CONFLICT(user_id) DO NOTHING`
	}
	_, err = r.db.ExecContext(ctx, query, userID, dbTime(now), userAgent)
	if err == nil {
		r.rememberSubscriptionAccess(userID, userAgent, now)
	}
	return err
}

func (r Repository) rememberSubscriptionAccess(userID int64, userAgent string, now time.Time) {
	r.cache.mu.Lock()
	defer r.cache.mu.Unlock()
	if r.cache.subscriptionAccess == nil {
		r.cache.subscriptionAccess = map[int64]subscriptionAccessCacheEntry{}
	}
	r.cache.subscriptionAccess[userID] = subscriptionAccessCacheEntry{userAgent: userAgent, expiresAt: now.Add(time.Minute)}
}

func parseSubscriptionToken(token string, secret string) (subscriptionTokenPayload, bool) {
	token = strings.TrimSpace(token)
	if len(token) < 15 || strings.TrimSpace(secret) == "" {
		return subscriptionTokenPayload{}, false
	}
	if strings.HasPrefix(token, "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.") {
		return parseSubscriptionJWT(token, secret)
	}
	body, signature, signed := strings.Cut(token, ".")
	if signed {
		mac := hmac.New(sha256.New, []byte(secret))
		_, _ = mac.Write([]byte(body))
		expected := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
		if !hmac.Equal([]byte(expected), []byte(signature)) {
			return subscriptionTokenPayload{}, false
		}
	} else {
		body, signature = token[:len(token)-10], token[len(token)-10:]
		if !subscriptionTokenSignatureMatches(body, signature, secret) {
			return subscriptionTokenPayload{}, false
		}
	}
	encoding := base64.RawURLEncoding
	if !signed && strings.HasSuffix(body, "=") {
		encoding = base64.URLEncoding
	}
	decoded, err := encoding.DecodeString(body)
	if err != nil {
		return subscriptionTokenPayload{}, false
	}
	parts := strings.Split(string(decoded), ",")
	if signed && len(parts) == 4 && parts[0] == "v4" {
		userID, idErr := strconv.ParseInt(parts[1], 10, 64)
		issuedAt, timeErr := strconv.ParseInt(parts[2], 10, 64)
		revision, revisionErr := strconv.ParseInt(parts[3], 10, 64)
		if idErr != nil || userID <= 0 || timeErr != nil || issuedAt <= 0 || revisionErr != nil || revision < 0 {
			return subscriptionTokenPayload{}, false
		}
		return subscriptionTokenPayload{UserID: userID, CreatedAt: time.Unix(issuedAt, 0).UTC(), Revision: &revision}, true
	}
	if len(parts) == 3 && (parts[0] == "v3" || parts[0] == "v2") {
		userID, idErr := strconv.ParseInt(parts[1], 10, 64)
		issuedAt, timeErr := strconv.ParseInt(parts[2], 10, 64)
		if idErr != nil || userID <= 0 || timeErr != nil || issuedAt <= 0 {
			return subscriptionTokenPayload{}, false
		}
		return subscriptionTokenPayload{UserID: userID, CreatedAt: time.Unix(issuedAt, 0).UTC()}, true
	}
	if len(parts) != 2 {
		return subscriptionTokenPayload{}, false
	}
	createdUnix, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil {
		return subscriptionTokenPayload{}, false
	}
	return subscriptionTokenPayload{Username: parts[0], CreatedAt: time.Unix(createdUnix, 0).UTC()}, true
}

func parseSubscriptionJWT(token string, secret string) (subscriptionTokenPayload, bool) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return subscriptionTokenPayload{}, false
	}
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(parts[0] + "." + parts[1]))
	expected := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	if !hmac.Equal([]byte(expected), []byte(parts[2])) {
		return subscriptionTokenPayload{}, false
	}
	payloadRaw, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return subscriptionTokenPayload{}, false
	}
	var payload map[string]any
	if err := json.Unmarshal(payloadRaw, &payload); err != nil {
		return subscriptionTokenPayload{}, false
	}
	if jsonvalue.String(payload["access"]) != "subscription" {
		return subscriptionTokenPayload{}, false
	}
	username := jsonvalue.String(payload["sub"])
	iat := int64Value(payload["iat"])
	if username == "" || iat <= 0 {
		return subscriptionTokenPayload{}, false
	}
	if exp := int64Value(payload["exp"]); exp > 0 && time.Now().UTC().After(time.Unix(exp, 0).UTC()) {
		return subscriptionTokenPayload{}, false
	}
	return subscriptionTokenPayload{Username: username, CreatedAt: time.Unix(iat, 0).UTC()}, true
}

func candidateIdentifiers(identifier string) []string {
	raw := strings.TrimSpace(identifier)
	if raw == "" {
		return nil
	}
	result := []string{raw}
	for _, sep := range []string{"+", ":", "|", " "} {
		if strings.Contains(raw, sep) {
			tail := strings.TrimSpace(raw[strings.LastIndex(raw, sep)+len(sep):])
			if tail != "" && !containsString(result, tail) {
				result = append(result, tail)
			}
		}
	}
	return result
}

func resolvePrefixedSubscriptionPath(path string, prefix string) (SubscriptionRenderRequest, bool) {
	if !strings.HasPrefix(path, prefix) {
		return SubscriptionRenderRequest{}, false
	}
	tail := strings.Trim(strings.TrimPrefix(path, prefix), "/")
	if tail == "" {
		return SubscriptionRenderRequest{}, false
	}
	segments := strings.Split(tail, "/")
	if len(segments) == 1 {
		return SubscriptionRenderRequest{Identifier: segments[0]}, true
	}
	if len(segments) == 2 {
		if client, ok := NormalizeSubscriptionClientType(segments[1]); ok {
			return SubscriptionRenderRequest{Identifier: segments[0], ClientType: client}, true
		}
		if segments[1] == "info" || segments[1] == "usage" {
			return SubscriptionRenderRequest{Identifier: segments[0], ClientType: segments[1]}, true
		}
		return SubscriptionRenderRequest{Username: segments[0], Key: segments[1]}, true
	}
	if len(segments) == 3 {
		if segments[1] == "push" && isSubscriptionPushAction(segments[2]) {
			return SubscriptionRenderRequest{
				Identifier: segments[0],
				ClientType: "push",
				PushAction: segments[2],
			}, true
		}
		if segments[1] == "ov" {
			return SubscriptionRenderRequest{
				Identifier: segments[0],
				ClientType: "openvpn",
				HostTag:    strings.TrimSuffix(segments[2], ".ovpn"),
			}, true
		}
		if segments[1] == "wg" || segments[1] == "wireguard" {
			return SubscriptionRenderRequest{
				Identifier: segments[0],
				ClientType: "wireguard",
				HostTag:    strings.TrimSuffix(segments[2], ".conf"),
			}, true
		}
		if segments[1] == "awg" || segments[1] == "amneziawg" {
			return SubscriptionRenderRequest{Identifier: segments[0], ClientType: "amneziawg", HostTag: strings.TrimSuffix(segments[2], ".conf")}, true
		}
		if segments[2] == "info" || segments[2] == "usage" {
			return SubscriptionRenderRequest{Username: segments[0], Key: segments[1], ClientType: segments[2]}, true
		}
		if client, ok := NormalizeSubscriptionClientType(segments[2]); ok {
			return SubscriptionRenderRequest{Username: segments[0], Key: segments[1], ClientType: client}, true
		}
	}
	if len(segments) == 4 && segments[2] == "push" && isSubscriptionPushAction(segments[3]) {
		return SubscriptionRenderRequest{
			Username:   segments[0],
			Key:        segments[1],
			ClientType: "push",
			PushAction: segments[3],
		}, true
	}
	if len(segments) == 4 && segments[2] == "ov" {
		return SubscriptionRenderRequest{
			Username:   segments[0],
			Key:        segments[1],
			ClientType: "openvpn",
			HostTag:    strings.TrimSuffix(segments[3], ".ovpn"),
		}, true
	}
	if len(segments) == 4 && (segments[2] == "wg" || segments[2] == "wireguard") {
		return SubscriptionRenderRequest{
			Username:   segments[0],
			Key:        segments[1],
			ClientType: "wireguard",
			HostTag:    strings.TrimSuffix(segments[3], ".conf"),
		}, true
	}
	if len(segments) == 4 && (segments[2] == "awg" || segments[2] == "amneziawg") {
		return SubscriptionRenderRequest{Username: segments[0], Key: segments[1], ClientType: "amneziawg", HostTag: strings.TrimSuffix(segments[3], ".conf")}, true
	}
	return SubscriptionRenderRequest{}, false
}

func isSubscriptionPushAction(action string) bool {
	switch action {
	case "config", "status", "subscribe", "unsubscribe", "preferences", "test", "sw.js", "manifest.webmanifest":
		return true
	default:
		return false
	}
}

func matchSubscriptionPathAlias(alias string, path string) string {
	parsed, err := url.Parse(alias)
	if err != nil {
		return ""
	}
	aliasPath := strings.TrimSpace(parsed.Path)
	if aliasPath == "" {
		return ""
	}
	if strings.Contains(aliasPath, "{") {
		pattern := regexp.QuoteMeta(aliasPath)
		for _, placeholder := range []string{"\\{identifier\\}", "\\{token\\}", "\\{key\\}"} {
			pattern = strings.ReplaceAll(pattern, placeholder, "([^/]+)")
		}
		re := regexp.MustCompile("^" + pattern + "/?$")
		match := re.FindStringSubmatch(path)
		if len(match) > 1 {
			return match[1]
		}
		return ""
	}
	prefix := aliasPath
	if !strings.HasSuffix(prefix, "/") {
		prefix += "/"
	}
	if !strings.HasPrefix(path, prefix) {
		return ""
	}
	tail := strings.Trim(strings.TrimPrefix(path, prefix), "/")
	if tail == "" {
		return ""
	}
	return strings.Split(tail, "/")[0]
}

func matchSubscriptionQueryAlias(alias string, path string, query url.Values) string {
	parsed, err := url.Parse(alias)
	if err != nil || parsed.RawQuery == "" || strings.TrimRight(path, "/") != strings.TrimRight(parsed.Path, "/") {
		return ""
	}
	template := parsed.Query()
	for key, values := range template {
		expected := ""
		if len(values) > 0 {
			expected = values[0]
		}
		actual := query.Get(key)
		if expected == "{identifier}" || expected == "{token}" || expected == "{key}" || expected == "" {
			if actual != "" {
				return actual
			}
			return ""
		}
		if actual != expected {
			return ""
		}
	}
	return jsonvalue.FirstNonEmpty(query.Get("token"), query.Get("key"), query.Get("identifier"))
}

func selectSubscriptionClientType(userAgent string, settings SubscriptionSettings) string {
	ua := strings.TrimSpace(userAgent)
	for _, rule := range settings.ClientRoutingRules {
		if rule.Pattern == "" {
			continue
		}

		re, err := regexp.Compile(rule.Pattern)
		if err != nil {
			continue
		}

		if re.MatchString(ua) {
			return rule.Result
		}
	}
	return "v2ray"
}

func subscriptionHeaders(user UserDetail, req SubscriptionRenderRequest, settings SubscriptionSettings) map[string]string {
	headers := map[string]string{
		"content-disposition":     `attachment; filename="` + user.Username + `"`,
		"profile-web-page-url":    req.URL,
		"support-url":             strings.TrimSpace(settings.SubscriptionSupportURL),
		"profile-title":           "base64:" + base64.StdEncoding.EncodeToString([]byte(jsonvalue.FirstNonEmpty(settings.SubscriptionProfileTitle, "Subscription"))),
		"profile-update-interval": jsonvalue.FirstNonEmpty(settings.SubscriptionUpdateInterval, "12"),
		"subscription-userinfo":   fmt.Sprintf("upload=0; download=%d; total=%d; expire=%d", user.UsedTraffic, int64OrZero(user.DataLimit), int64OrZero(user.Expire)),
	}
	variables := configFormatVariables(ConfigLinkUser{
		ID:                   user.ID,
		Username:             user.Username,
		Status:               user.Status,
		UsedTraffic:          user.UsedTraffic,
		DataLimit:            user.DataLimit,
		Expire:               user.Expire,
		OnHoldExpireDuration: user.OnHoldExpireDuration,
	})
	variables["url"] = req.URL
	if announce := strings.TrimSpace(applyFormat(settings.SubscriptionAnnounce, variables)); announce != "" {
		headers["announce"] = "base64:" + base64.StdEncoding.EncodeToString([]byte(announce))
	}
	if announceURL := strings.TrimSpace(applyFormat(settings.SubscriptionAnnounceURL, variables)); announceURL != "" {
		headers["announce-url"] = announceURL
	}
	return headers
}

// subscriptionAnnounce renders the panel announcement (with the same
// variables as the announce/announce-url subscription headers) for the
// subscription page and /info. It is shown to every user, including
// placeholder recipients, matching the header behavior.
func subscriptionAnnounce(user UserDetail, settings SubscriptionSettings, subscriptionURL string) (string, string) {
	variables := configFormatVariables(ConfigLinkUser{
		ID:                   user.ID,
		Username:             user.Username,
		Status:               user.Status,
		UsedTraffic:          user.UsedTraffic,
		DataLimit:            user.DataLimit,
		Expire:               user.Expire,
		OnHoldExpireDuration: user.OnHoldExpireDuration,
	})
	variables["url"] = subscriptionURL
	return strings.TrimSpace(applyFormat(settings.SubscriptionAnnounce, variables)),
		strings.TrimSpace(applyFormat(settings.SubscriptionAnnounceURL, variables))
}

func (s Service) renderSubscriptionHTML(ctx context.Context, user UserDetail, req SubscriptionRenderRequest, settings SubscriptionSettings) (string, error) {
	placeholderRemark := subscriptionPlaceholderRemark(user, settings)
	rawLinks := []string{}
	if placeholderRemark != "" {
		rawLinks = append(rawLinks, subscriptionPlaceholderLink(placeholderRemark, "v2ray"))
	} else {
		links, err := s.ConfigLinks(ctx, ConfigLinksRequest{UserID: user.ID, User: user.configUser, target: targetOrdinary})
		if err != nil {
			return "", err
		}
		rawLinks = append(rawLinks, links.Links...)
		for _, remark := range subscriptionWarningRemarks(user, settings, time.Now()) {
			rawLinks = append(rawLinks, subscriptionPlaceholderLink(remark, "v2ray"))
		}
	}
	path := req.URL
	if parsed, err := url.Parse(req.URL); err == nil {
		path = strings.TrimRight(parsed.Path, "/")
	}
	vpnInfo, err := s.subscriptionVPNInfo(ctx, user, req.URL, settings)
	if err != nil {
		return "", err
	}
	vpnInfo["placeholder"] = placeholderRemark != ""
	if count, err := s.repo.UserOnlineCount(ctx, user.ID); err == nil {
		user.OnlineCount = count
	}
	vpnInfo["online_count"] = user.OnlineCount
	announce, announceURL := subscriptionAnnounce(user, settings, req.URL)
	vpnInfo["announce"] = announce
	vpnInfo["announce_url"] = announceURL
	if key := strings.TrimSpace(req.WebPushPublicKey); key != "" {
		vpnInfo["web_push_public_key"] = key
		vpnInfo["web_push_base_url"] = path + "/push"
	}
	if openvpn, ok := vpnInfo["openvpn"].(map[string]any); ok {
		if downloadLinks, ok := openvpn["downloads"].([]string); ok {
			rawLinks = append(rawLinks, downloadLinks...)
		}
	}
	if wireguard, ok := vpnInfo["wireguard"].(map[string]any); ok {
		if wgLinks, ok := wireguard["links"].([]string); ok {
			rawLinks = append(rawLinks, wgLinks...)
		}
		if downloadLinks, ok := wireguard["downloads"].([]string); ok {
			rawLinks = append(rawLinks, downloadLinks...)
		}
	}
	if amneziawg, ok := vpnInfo["amneziawg"].(map[string]any); ok {
		if downloadLinks, ok := amneziawg["downloads"].([]string); ok {
			rawLinks = append(rawLinks, downloadLinks...)
		}
	}
	content := fallbackSubscriptionPageTemplate
	if s.templates != nil {
		templateContent, err := s.templates.ReadTemplateContent(ctx, "subscription_page_template", user.AdminID)
		if err != nil {
			return "", err
		}
		if strings.TrimSpace(templateContent.Content) != "" {
			content = templateContent.Content
		}
	}
	return renderSubscriptionPageTemplate(content, user, rawLinks, path+"/usage", strings.TrimSpace(settings.SubscriptionSupportURL), strings.TrimSpace(settings.SubscriptionProfileTitle), req.Identifier, vpnInfo)
}

func renderClashLikeYAML(username string, links []string, meta bool) (string, error) {
	return renderClashSubscription(username, links, meta, false)
}

func renderClashSubscription(username string, links []string, meta, grouped bool) (string, error) {
	var b strings.Builder
	proxyNames := make([]string, 0, len(links))
	b.WriteString("proxies:\n")
	for i, link := range links {
		parsed, parseErr := parseSubscriptionShareURL(link)
		scheme, knownScheme := supportedSubscriptionScheme(link, parsed)
		if parseErr != nil && knownScheme {
			return "", subscriptionLinkConversionError("Mihomo", i, scheme, parseErr)
		}
		if parseErr == nil && (parsed.Scheme == "hysteria2" || parsed.Scheme == "hy2") {
			query := parsed.Query()
			if query.Get("fp") != "" {
				return "", fmt.Errorf("Mihomo Hysteria 2 does not support the Xray fp extension; omit fp or use raw or xray-json output")
			}
		}
		if err := mihomoTLSCompatibilityError(link, parsed); err != nil {
			return "", err
		}
		if parseErr == nil && shareLinkHasFinalMask(link, parsed) {
			return "", fmt.Errorf("Mihomo cannot safely represent Xray FinalMask; use raw or xray-json output")
		}
		if extra, isXHTTP := shareLinkXHTTPExtra(link, parsed); isXHTTP {
			if parsed == nil || !strings.EqualFold(parsed.Scheme, "vless") {
				protocol := "unknown"
				if parsed != nil && parsed.Scheme != "" {
					protocol = parsed.Scheme
				}
				return "", fmt.Errorf("Mihomo supports XHTTP only for VLESS; %s XHTTP cannot be represented safely", protocol)
			}
			if _, err := mihomoXHTTPDownloadSettings(extra["downloadSettings"]); err != nil {
				return "", err
			}
		}
		name := fmt.Sprintf("%s-%d", username, i+1)
		proxy, ok := clashProxyFromShareLink(name, link)
		if !ok {
			if knownScheme {
				return "", subscriptionLinkConversionError("Mihomo", i, scheme, nil)
			}
			continue
		}
		proxyNames = append(proxyNames, name)
		writeClashProxy(&b, proxy)
	}
	if grouped && len(proxyNames) == 0 {
		// Avoid an empty url-test group or an implicit direct route.
		return "proxies: []\nproxy-groups: []\nrules:\n  - MATCH,REJECT\n", nil
	}
	b.WriteString("proxy-groups:\n  - name: ")
	b.WriteString(yamlQuote("♻️ Automatic"))
	b.WriteString("\n    type: url-test\n    url: http://www.gstatic.com/generate_204\n    interval: 300\n")
	b.WriteString("    proxies:\n")
	for _, name := range proxyNames {
		b.WriteString("      - ")
		b.WriteString(yamlQuote(name))
		b.WriteString("\n")
	}
	b.WriteString("  - name: ")
	b.WriteString(yamlQuote(username))
	if meta {
		b.WriteString("\n    type: select\n")
	} else {
		b.WriteString("\n    type: url-test\n    url: http://www.gstatic.com/generate_204\n    interval: 300\n")
	}
	b.WriteString("    proxies:\n      - ")
	b.WriteString(yamlQuote("♻️ Automatic"))
	b.WriteString("\n")
	for _, name := range proxyNames {
		b.WriteString("      - ")
		b.WriteString(yamlQuote(name))
		b.WriteString("\n")
	}
	b.WriteString("rules:\n  - ")
	b.WriteString(yamlQuote("MATCH," + username))
	b.WriteString("\n")
	return b.String(), nil
}

func renderSingBoxJSON(links []string) (string, error) {
	return renderSingBoxJSONWithTemplate(links, `{"outbounds":[]}`, "")
}

func renderSingBoxJSONWithTemplate(links []string, templateContent string, settingsContent string) (string, error) {
	return renderSingBoxSubscription(links, templateContent, settingsContent, false)
}

func renderSingBoxSubscription(links []string, templateContent string, settingsContent string, grouped bool) (string, error) {
	config, err := singBoxSubscriptionTemplate(templateContent)
	if err != nil {
		return "", err
	}
	settings, err := singBoxSettingsTemplate(settingsContent)
	if err != nil {
		return "", err
	}
	templateOutbounds, err := singBoxTemplateOutbounds(config)
	if err != nil {
		return "", err
	}
	migrateLegacySingBoxTemplate(config)
	templateOutbounds, err = singBoxTemplateOutbounds(config)
	if err != nil {
		return "", err
	}
	usedTags := make(map[string]struct{})
	for _, raw := range templateOutbounds {
		if outbound, ok := raw.(map[string]any); ok {
			if tag := strings.TrimSpace(jsonvalue.String(outbound["tag"])); tag != "" {
				usedTags[tag] = struct{}{}
			}
		}
	}

	proxies := make([]map[string]any, 0, len(links))
	tags := make([]string, 0, len(links))
	for i, link := range links {
		parsed, parseErr := parseSubscriptionShareURL(link)
		scheme, knownScheme := supportedSubscriptionScheme(link, parsed)
		if parseErr != nil && knownScheme {
			return "", subscriptionLinkConversionError("sing-box", i, scheme, parseErr)
		}
		if parseErr == nil && parsed.Scheme == "vless" {
			encryption := strings.TrimSpace(parsed.Query().Get("encryption"))
			if encryption != "" && encryption != "none" {
				return "", fmt.Errorf("sing-box does not support VLESS encryption values other than none; use raw, Xray JSON, or Mihomo output")
			}
		}
		if err := singBoxTLSCompatibilityError(link, parsed); err != nil {
			return "", err
		}
		if parseErr == nil && shareLinkHasFinalMask(link, parsed) {
			return "", fmt.Errorf("sing-box cannot safely represent Xray FinalMask; use raw or xray-json output")
		}
		if _, isXHTTP := shareLinkXHTTPExtra(link, parsed); isXHTTP {
			return "", fmt.Errorf("sing-box does not support XHTTP transport; use raw, Xray JSON, or Mihomo output")
		}
		// sing-box has no equivalent for Xray RAW/TCP HTTP header
		// obfuscation. Mapping it to the V2Ray HTTP transport produces a valid
		// looking configuration that cannot connect, so omit only those links.
		if parseErr == nil && singBoxUsesRawHTTPHeaderObfuscation(link, parsed) {
			continue
		}
		if !knownScheme {
			continue
		}
		tag := uniqueSingBoxTag(singBoxShareLinkName(link, parsed), i+1, usedTags)
		outbound, ok := singBoxOutboundFromShareLink(link, tag)
		if !ok {
			if knownScheme {
				return "", subscriptionLinkConversionError("sing-box", i, scheme, nil)
			}
			continue
		}
		applySingBoxTransportSettings(outbound, settings)
		proxies = append(proxies, outbound)
		tags = append(tags, tag)
	}
	if grouped && len(tags) == 0 {
		// The normal template references a proxy selector from DNS and routing.
		// No eligible proxies remain to populate it.
		return marshalPretty(map[string]any{
			"outbounds": []any{},
			"route": map[string]any{"rules": []any{
				map[string]any{"network": []string{"tcp", "udp"}, "action": "reject"},
			}},
		})
	}
	templateOutbounds = configureSingBoxGroups(templateOutbounds, tags)
	for _, proxy := range proxies {
		templateOutbounds = append(templateOutbounds, proxy)
	}
	config["outbounds"] = templateOutbounds
	return marshalPretty(config)
}

func singBoxSubscriptionTemplate(content string) (map[string]any, error) {
	if strings.TrimSpace(content) == "" {
		content = fallbackSingBoxSubscriptionTemplate
	}
	config := map[string]any{}
	if err := json.Unmarshal([]byte(content), &config); err != nil {
		return nil, fmt.Errorf("invalid sing-box subscription template: %w", err)
	}
	return config, nil
}

func migrateLegacySingBoxTemplate(config map[string]any) {
	dns, _ := config["dns"].(map[string]any)
	defaultDomainResolver := ""
	if dns != nil {
		servers := jsonvalue.ListAny(dns["servers"])
		for _, raw := range servers {
			server, ok := raw.(map[string]any)
			if !ok || strings.TrimSpace(jsonvalue.String(server["type"])) != "" {
				continue
			}
			migrateLegacySingBoxDNSServer(server)
			if defaultDomainResolver == "" && strings.EqualFold(jsonvalue.String(server["type"]), "local") {
				defaultDomainResolver = strings.TrimSpace(jsonvalue.String(server["tag"]))
			}
		}
		dnsRules := make([]any, 0, len(jsonvalue.ListAny(dns["rules"])))
		for _, raw := range jsonvalue.ListAny(dns["rules"]) {
			rule, ok := raw.(map[string]any)
			if ok && strings.EqualFold(jsonvalue.String(rule["outbound"]), "any") {
				if resolver := strings.TrimSpace(jsonvalue.String(rule["server"])); resolver != "" {
					defaultDomainResolver = resolver
					continue
				}
			}
			dnsRules = append(dnsRules, raw)
		}
		dns["rules"] = dnsRules
	}

	dnsOutbounds := map[string]struct{}{}
	outbounds := make([]any, 0, len(jsonvalue.ListAny(config["outbounds"])))
	for _, raw := range jsonvalue.ListAny(config["outbounds"]) {
		outbound, ok := raw.(map[string]any)
		if ok && strings.EqualFold(jsonvalue.String(outbound["type"]), "dns") {
			if tag := strings.TrimSpace(jsonvalue.String(outbound["tag"])); tag != "" {
				dnsOutbounds[tag] = struct{}{}
			}
			continue
		}
		outbounds = append(outbounds, raw)
	}
	config["outbounds"] = outbounds

	route, _ := config["route"].(map[string]any)
	if route == nil {
		route = map[string]any{}
		config["route"] = route
	}
	if strings.TrimSpace(jsonvalue.String(route["default_domain_resolver"])) == "" && defaultDomainResolver != "" {
		route["default_domain_resolver"] = defaultDomainResolver
	}
	actions := make([]any, 0)
	for _, raw := range jsonvalue.ListAny(config["inbounds"]) {
		inbound, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		match := map[string]any{}
		if tag := strings.TrimSpace(jsonvalue.String(inbound["tag"])); tag != "" {
			match["inbound"] = tag
		}
		if strategy := strings.TrimSpace(jsonvalue.String(inbound["domain_strategy"])); strategy != "" {
			action := cloneJSONMap(match)
			action["action"] = "resolve"
			action["strategy"] = strategy
			actions = append(actions, action)
		}
		delete(inbound, "domain_strategy")
		if truthy(inbound["sniff"]) {
			action := cloneJSONMap(match)
			action["action"] = "sniff"
			if truthy(inbound["sniff_override_destination"]) {
				action["override_destination"] = true
			}
			if timeout := strings.TrimSpace(jsonvalue.String(inbound["sniff_timeout"])); timeout != "" {
				action["timeout"] = timeout
			}
			actions = append(actions, action)
		}
		delete(inbound, "sniff")
		delete(inbound, "sniff_override_destination")
		delete(inbound, "sniff_timeout")
	}

	rules := jsonvalue.ListAny(route["rules"])
	for _, raw := range rules {
		rule, ok := raw.(map[string]any)
		if !ok || strings.TrimSpace(jsonvalue.String(rule["action"])) != "" {
			continue
		}
		outbound := strings.TrimSpace(jsonvalue.String(rule["outbound"]))
		_, targetsLegacyDNS := dnsOutbounds[outbound]
		if targetsLegacyDNS || (strings.EqualFold(jsonvalue.String(rule["protocol"]), "dns") && outbound == "") {
			delete(rule, "outbound")
			rule["action"] = "hijack-dns"
			continue
		}
		if outbound != "" {
			rule["action"] = "route"
		}
	}
	route["rules"] = append(actions, rules...)
}

func migrateLegacySingBoxDNSServer(server map[string]any) {
	address := strings.TrimSpace(jsonvalue.String(server["address"]))
	if address == "" {
		return
	}
	if resolver := server["address_resolver"]; resolver != nil {
		server["domain_resolver"] = resolver
		delete(server, "address_resolver")
	}
	if strategy := server["address_strategy"]; strategy != nil {
		server["domain_strategy"] = strategy
		delete(server, "address_strategy")
	}
	delete(server, "address")
	if strings.EqualFold(address, "local") {
		server["type"] = "local"
		return
	}
	if !strings.Contains(address, "://") {
		server["type"] = "udp"
		server["server"] = address
		return
	}
	parsed, err := url.Parse(address)
	if err != nil {
		server["address"] = address
		return
	}
	scheme := strings.ToLower(parsed.Scheme)
	if scheme == "dhcp" {
		server["type"] = "dhcp"
		if name := strings.TrimSpace(parsed.Host); name != "" && !strings.EqualFold(name, "auto") {
			server["interface"] = name
		}
		return
	}
	supported := map[string]string{"tcp": "tcp", "udp": "udp", "tls": "tls", "https": "https", "quic": "quic", "h3": "h3"}
	serverType, ok := supported[scheme]
	if !ok || parsed.Hostname() == "" {
		server["address"] = address
		return
	}
	server["type"] = serverType
	server["server"] = parsed.Hostname()
	if port, err := strconv.Atoi(parsed.Port()); err == nil && port > 0 {
		server["server_port"] = port
	}
	if (serverType == "https" || serverType == "h3") && parsed.EscapedPath() != "" && parsed.EscapedPath() != "/" {
		server["path"] = parsed.EscapedPath()
	}
}

func singBoxSettingsTemplate(content string) (map[string]any, error) {
	if strings.TrimSpace(content) == "" {
		return map[string]any{}, nil
	}
	settings := map[string]any{}
	if err := json.Unmarshal([]byte(content), &settings); err != nil {
		return nil, fmt.Errorf("invalid sing-box settings template: %w", err)
	}
	return settings, nil
}

func singBoxTemplateOutbounds(config map[string]any) ([]any, error) {
	raw, exists := config["outbounds"]
	if !exists || raw == nil {
		return []any{}, nil
	}
	outbounds, ok := raw.([]any)
	if !ok {
		return nil, fmt.Errorf("invalid sing-box subscription template: outbounds must be an array")
	}
	return outbounds, nil
}

func singBoxShareLinkName(link string, parsed *url.URL) string {
	if parsed != nil && parsed.Scheme != "vmess" {
		return strings.TrimSpace(parsed.Fragment)
	}
	if !strings.HasPrefix(strings.ToLower(strings.TrimSpace(link)), "vmess://") {
		return ""
	}
	decoded, err := decodeFlexibleBase64(strings.TrimPrefix(strings.TrimSpace(link), "vmess://"))
	if err != nil {
		return ""
	}
	payload := map[string]any{}
	if json.Unmarshal(decoded, &payload) != nil {
		return ""
	}
	return strings.TrimSpace(jsonvalue.String(payload["ps"]))
}

func uniqueSingBoxTag(name string, index int, used map[string]struct{}) string {
	base := strings.TrimSpace(name)
	if base == "" {
		base = fmt.Sprintf("proxy-%d", index)
	}
	if _, exists := used[base]; !exists {
		used[base] = struct{}{}
		return base
	}
	for suffix := 2; ; suffix++ {
		candidate := fmt.Sprintf("%s (%d)", base, suffix)
		if _, exists := used[candidate]; !exists {
			used[candidate] = struct{}{}
			return candidate
		}
	}
}

func configureSingBoxGroups(outbounds []any, proxyTags []string) []any {
	urlTestTags := make([]string, 0, len(outbounds))
	hasSelector := false
	for _, raw := range outbounds {
		outbound, ok := raw.(map[string]any)
		if !ok || jsonvalue.String(outbound["type"]) != "urltest" {
			continue
		}
		outbound["outbounds"] = append([]string(nil), proxyTags...)
		if tag := strings.TrimSpace(jsonvalue.String(outbound["tag"])); tag != "" {
			urlTestTags = append(urlTestTags, tag)
		}
	}
	selectorTags := append(urlTestTags, proxyTags...)
	for _, raw := range outbounds {
		outbound, ok := raw.(map[string]any)
		if !ok || jsonvalue.String(outbound["type"]) != "selector" || jsonvalue.String(outbound["tag"]) != "proxy" {
			continue
		}
		outbound["outbounds"] = append([]string(nil), selectorTags...)
		hasSelector = true
	}
	if !hasSelector && len(proxyTags) > 0 {
		selector := map[string]any{"type": "selector", "tag": "proxy", "outbounds": selectorTags}
		outbounds = append([]any{selector}, outbounds...)
	}
	return outbounds
}

func applySingBoxTransportSettings(outbound map[string]any, settings map[string]any) {
	transport, ok := outbound["transport"].(map[string]any)
	if !ok {
		return
	}
	settingsKey := map[string]string{
		"grpc":        "grpcSettings",
		"http":        "httpSettings",
		"ws":          "wsSettings",
		"httpupgrade": "httpupgradeSettings",
	}[jsonvalue.String(transport["type"])]
	defaults, ok := settings[settingsKey].(map[string]any)
	if !ok {
		return
	}
	outbound["transport"] = mergeSingBoxObjects(defaults, transport)
}

func mergeSingBoxObjects(base map[string]any, override map[string]any) map[string]any {
	merged := make(map[string]any)
	for key, value := range base {
		if nested, ok := value.(map[string]any); ok {
			merged[key] = mergeSingBoxObjects(nested, map[string]any{})
		} else {
			merged[key] = value
		}
	}
	for key, value := range override {
		baseNested, baseOK := merged[key].(map[string]any)
		overrideNested, overrideOK := value.(map[string]any)
		if baseOK && overrideOK {
			merged[key] = mergeSingBoxObjects(baseNested, overrideNested)
		} else {
			merged[key] = value
		}
	}
	return merged
}

const fallbackSingBoxSubscriptionTemplate = `{
  "log": {"level": "warn"},
  "dns": {
    "servers": [
      {"type": "udp", "tag": "dns-remote", "server": "1.1.1.2", "server_port": 53, "detour": "proxy"},
      {"type": "local", "tag": "dns-local"}
    ],
    "final": "dns-remote",
    "strategy": "prefer_ipv4"
  },
  "inbounds": [{
    "type": "tun",
    "tag": "tun-in",
    "interface_name": "sing-tun",
    "address": ["172.19.0.1/30", "fdfe:dcba:9876::1/126"],
    "auto_route": true,
    "route_exclude_address": ["192.168.0.0/16", "fc00::/7"]
  }],
  "outbounds": [
    {"type": "selector", "tag": "proxy", "outbounds": null, "interrupt_exist_connections": true},
    {"type": "urltest", "tag": "Best Latency", "outbounds": null},
    {"type": "direct", "tag": "direct"}
  ],
  "route": {
    "rules": [
      {"action": "sniff"},
      {"protocol": "dns", "action": "hijack-dns"},
      {"ip_is_private": true, "action": "route", "outbound": "direct"}
    ],
    "final": "proxy",
    "auto_detect_interface": true,
    "default_domain_resolver": "dns-local"
  },
  "experimental": {"cache_file": {"enabled": true}}
}`

func singBoxOutboundFromShareLink(link string, tag string) (map[string]any, bool) {
	parsed, err := parseSubscriptionShareURL(link)
	if err != nil {
		return nil, false
	}
	switch parsed.Scheme {
	case "vless":
		port, ok := parseURLPort(parsed)
		if !ok || parsed.User == nil || parsed.User.Username() == "" {
			return nil, false
		}
		query := parsed.Query()
		outbound := map[string]any{
			"type":        "vless",
			"tag":         tag,
			"server":      parsed.Hostname(),
			"server_port": port,
			"uuid":        parsed.User.Username(),
		}
		if flow := query.Get("flow"); flow != "" {
			outbound["flow"] = flow
		}
		return outbound, applySingBoxStream(outbound, query)
	case "trojan":
		port, ok := parseURLPort(parsed)
		password := outboundsubapp.DecodedURLUserInfo(parsed.User)
		if !ok || password == "" {
			return nil, false
		}
		outbound := map[string]any{
			"type":        "trojan",
			"tag":         tag,
			"server":      parsed.Hostname(),
			"server_port": port,
			"password":    password,
		}
		query := parsed.Query()
		if query.Get("security") == "" {
			query.Set("security", "tls")
		}
		return outbound, applySingBoxStream(outbound, query)
	case "ss":
		return singBoxShadowsocksOutbound(parsed, tag)
	case "vmess":
		return singBoxVMessOutbound(link, tag)
	case "hysteria", "hysteria2", "hy2":
		return singBoxHysteriaOutbound(parsed, tag)
	default:
		return nil, false
	}
}

func singBoxShadowsocksOutbound(parsed *url.URL, tag string) (map[string]any, bool) {
	method, password, port, ok := parseShadowsocksURL(parsed)
	if !ok {
		return nil, false
	}
	outbound := map[string]any{
		"type":        "shadowsocks",
		"tag":         tag,
		"server":      parsed.Hostname(),
		"server_port": port,
		"method":      method,
		"password":    password,
	}
	query := parsed.Query()
	plugin, _ := parseSIP003Plugin(query.Get("plugin"))
	if plugin != "" {
		outbound["plugin"] = plugin
		if raw := query.Get("plugin"); strings.Contains(raw, ";") {
			outbound["plugin_opts"] = strings.SplitN(raw, ";", 2)[1]
		}
		return outbound, true
	}
	if shadowsocksHasNativeStreamSettings(parsed) {
		return nil, false
	}
	return outbound, true
}

func singBoxVMessOutbound(link string, tag string) (map[string]any, bool) {
	decoded, err := decodeFlexibleBase64(strings.TrimPrefix(link, "vmess://"))
	if err != nil {
		return nil, false
	}
	var payload map[string]any
	if err := json.Unmarshal(decoded, &payload); err != nil {
		return nil, false
	}
	port, err := strconv.Atoi(jsonvalue.String(payload["port"]))
	if err != nil || port <= 0 || jsonvalue.String(payload["add"]) == "" || jsonvalue.String(payload["id"]) == "" {
		return nil, false
	}
	outbound := map[string]any{
		"type":        "vmess",
		"tag":         tag,
		"server":      jsonvalue.String(payload["add"]),
		"server_port": port,
		"uuid":        jsonvalue.String(payload["id"]),
		"security":    jsonvalue.FirstNonEmpty(payload["scy"], "auto"),
		"alter_id":    jsonvalue.Int(payload["aid"]),
	}
	query := url.Values{}
	query.Set("type", jsonvalue.FirstNonEmpty(payload["net"], "tcp"))
	query.Set("security", jsonvalue.String(payload["tls"]))
	query.Set("headerType", jsonvalue.String(payload["type"]))
	setVMessTransport(query, payload)
	query.Set("sni", jsonvalue.FirstNonEmpty(payload["sni"], payload["host"]))
	query.Set("fp", jsonvalue.String(payload["fp"]))
	query.Set("cs", jsonvalue.FirstNonEmpty(payload["cs"], payload["cipherSuites"]))
	query.Set("alpn", jsonvalue.String(payload["alpn"]))
	query.Set("ech", jsonvalue.FirstNonEmpty(payload["ech"], payload["echConfigList"]))
	query.Set("pcs", jsonvalue.FirstNonEmpty(payload["pcs"], payload["pinSHA256"], payload["pinnedPeerCertSha256"]))
	query.Set("vcn", jsonvalue.FirstNonEmpty(payload["vcn"], payload["verifyPeerCertByName"]))
	query.Set("pbk", jsonvalue.String(payload["pbk"]))
	query.Set("sid", jsonvalue.String(payload["sid"]))
	query.Set("spx", jsonvalue.String(payload["spx"]))
	query.Set("pqv", jsonvalue.FirstNonEmpty(payload["pqv"], payload["mldsa65Verify"]))
	if truthy(payload["allowInsecure"]) {
		query.Set("insecure", "1")
	}
	return outbound, applySingBoxStream(outbound, query)
}

func singBoxHysteriaOutbound(parsed *url.URL, tag string) (map[string]any, bool) {
	port, ok := parseURLPort(parsed)
	if !ok {
		return nil, false
	}
	query := parsed.Query()
	query.Set("security", "tls")
	version2 := parsed.Scheme == "hysteria2" || parsed.Scheme == "hy2"
	typeName := "hysteria"
	if version2 {
		typeName = "hysteria2"
	}
	outbound := map[string]any{
		"type":   typeName,
		"tag":    tag,
		"server": parsed.Hostname(),
	}
	if ports := singBoxHysteriaPorts(query.Get("mport")); len(ports) > 0 {
		outbound["server_ports"] = ports
	} else {
		outbound["server_port"] = port
	}
	if version2 {
		if auth := outboundsubapp.DecodedURLUserInfo(parsed.User); auth != "" {
			outbound["password"] = auth
		}
		if obfs := query.Get("obfs"); obfs != "" {
			settings := map[string]any{"type": obfs, "password": query.Get("obfs-password")}
			if strings.EqualFold(obfs, "gecko") {
				settings["min_packet_size"], settings["max_packet_size"] = geckoPacketSizes(query)
			}
			outbound["obfs"] = settings
		}
	} else {
		auth := outboundsubapp.DecodedURLUserInfo(parsed.User)
		if auth == "" {
			return nil, false
		}
		outbound["auth_str"] = auth
		outbound["up_mbps"] = firstPositiveInt(query.Get("upmbps"), 100)
		outbound["down_mbps"] = firstPositiveInt(query.Get("downmbps"), 100)
		if obfs := query.Get("obfs"); obfs != "" {
			outbound["obfs"] = jsonvalue.FirstNonEmpty(query.Get("obfs-password"), obfs)
		}
	}
	if version2 {
		query.Del("fp")
	}
	outbound["tls"] = singBoxTLS(query)
	return outbound, true
}

func singBoxHysteriaPorts(raw string) []string {
	ports := splitCommaLines(raw)
	for index, value := range ports {
		from, to, ok := strings.Cut(value, "-")
		if !ok {
			continue
		}
		fromPort, fromErr := strconv.Atoi(strings.TrimSpace(from))
		toPort, toErr := strconv.Atoi(strings.TrimSpace(to))
		if fromErr == nil && toErr == nil && fromPort > 0 && fromPort <= 65535 && toPort >= fromPort && toPort <= 65535 {
			ports[index] = strconv.Itoa(fromPort) + ":" + strconv.Itoa(toPort)
		}
	}
	return ports
}

func firstPositiveInt(value string, fallback int) int {
	parsed, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil || parsed <= 0 {
		return fallback
	}
	return parsed
}

func applySingBoxStream(outbound map[string]any, query url.Values) bool {
	transport, ok := singBoxTransport(query)
	if !ok {
		return false
	}
	if transport != nil {
		outbound["transport"] = transport
	}
	security := query.Get("security")
	if security == "" || security == "none" {
		return true
	}
	if security != "tls" && security != "reality" {
		return false
	}
	outbound["tls"] = singBoxTLS(query)
	return true
}

func singBoxTransport(query url.Values) (map[string]any, bool) {
	network := jsonvalue.FirstNonEmpty(query.Get("type"), "tcp")
	if network == "raw" {
		network = "tcp"
	}
	switch network {
	case "tcp":
		return nil, query.Get("headerType") != "http"
	case "ws":
		transport := map[string]any{"type": "ws"}
		if path := query.Get("path"); path != "" {
			transport["path"] = path
		}
		if host := query.Get("host"); host != "" {
			transport["headers"] = map[string]any{"Host": host}
		}
		return transport, true
	case "grpc", "gun":
		return map[string]any{"type": "grpc", "service_name": query.Get("serviceName")}, true
	case "http", "h2", "h3":
		transport := map[string]any{"type": "http"}
		if hosts := stringList(query.Get("host")); len(hosts) > 0 {
			transport["host"] = hosts
		}
		if path := query.Get("path"); path != "" {
			transport["path"] = path
		}
		return transport, true
	case "httpupgrade":
		transport := map[string]any{"type": "httpupgrade", "path": jsonvalue.FirstNonEmpty(query.Get("path"), "/")}
		if host := query.Get("host"); host != "" {
			transport["host"] = host
		}
		return transport, true
	case "quic":
		return map[string]any{"type": "quic"}, true
	default:
		return nil, false
	}
}

func singBoxUsesRawHTTPHeaderObfuscation(link string, parsed *url.URL) bool {
	query := parsed.Query()
	if parsed.Scheme == "vmess" {
		decoded, err := decodeFlexibleBase64(strings.TrimPrefix(strings.TrimSpace(link), "vmess://"))
		if err != nil {
			return false
		}
		payload := map[string]any{}
		if json.Unmarshal(decoded, &payload) != nil {
			return false
		}
		query = url.Values{
			"type":       []string{jsonvalue.FirstNonEmpty(payload["net"], "tcp")},
			"headerType": []string{jsonvalue.String(payload["type"])},
		}
	}
	network := jsonvalue.FirstNonEmpty(query.Get("type"), "tcp")
	return (network == "tcp" || network == "raw") && query.Get("headerType") == "http"
}

func singBoxTLS(query url.Values) map[string]any {
	tls := map[string]any{"enabled": true}
	cipherSuites := strings.TrimSpace(jsonvalue.FirstNonEmpty(query.Get("cs"), query.Get("cipherSuites")))
	if serverName := query.Get("sni"); serverName != "" {
		tls["server_name"] = serverName
	}
	if peerName, err := singlePeerVerifyName(jsonvalue.FirstNonEmpty(query.Get("vcn"), query.Get("verifyPeerCertByName"))); err == nil && peerName != "" {
		if current := jsonvalue.String(tls["server_name"]); current == "" || strings.EqualFold(current, peerName) {
			tls["server_name"] = peerName
		}
	}
	if queryFlag(query, "allowInsecure", "insecure") {
		tls["insecure"] = true
	}
	if alpn := stringList(query.Get("alpn")); len(alpn) > 0 {
		tls["alpn"] = alpn
	}
	if cipherSuites != "" {
		tls["cipher_suites"] = jsonvalue.NonEmptyStrings(strings.Split(cipherSuites, ":")...)
	}
	if fingerprint := query.Get("fp"); cipherSuites == "" && fingerprint != "" && fingerprint != "none" && fingerprint != "unsafe" {
		tls["utls"] = map[string]any{"enabled": true, "fingerprint": fingerprint}
	}
	if ech, ok := singBoxECHConfig(jsonvalue.FirstNonEmpty(query.Get("ech"), query.Get("echConfigList"))); ok {
		tls["ech"] = ech
	}
	if query.Get("security") == "reality" {
		reality := map[string]any{"enabled": true}
		if publicKey := query.Get("pbk"); publicKey != "" {
			reality["public_key"] = publicKey
		}
		if shortID := query.Get("sid"); shortID != "" {
			reality["short_id"] = shortID
		}
		tls["reality"] = reality
	}
	return tls
}

func shareLinkTLSQuery(link string, parsed *url.URL) (url.Values, bool) {
	if strings.HasPrefix(strings.ToLower(strings.TrimSpace(link)), "vmess://") {
		decoded, err := decodeFlexibleBase64(strings.TrimPrefix(strings.TrimSpace(link), "vmess://"))
		if err != nil {
			return nil, false
		}
		payload := map[string]any{}
		if json.Unmarshal(decoded, &payload) != nil {
			return nil, false
		}
		security := strings.ToLower(strings.TrimSpace(jsonvalue.String(payload["tls"])))
		if security != "tls" && security != "reality" {
			return nil, false
		}
		query := url.Values{}
		for key, value := range map[string]string{
			"security": security,
			"sni":      jsonvalue.FirstNonEmpty(payload["sni"], payload["host"]),
			"fp":       jsonvalue.String(payload["fp"]),
			"cs":       jsonvalue.FirstNonEmpty(payload["cs"], payload["cipherSuites"]),
			"alpn":     jsonvalue.String(payload["alpn"]),
			"pcs":      jsonvalue.FirstNonEmpty(payload["pcs"], payload["pinSHA256"], payload["pinnedPeerCertSha256"]),
			"vcn":      jsonvalue.FirstNonEmpty(payload["vcn"], payload["verifyPeerCertByName"]),
			"ech":      jsonvalue.FirstNonEmpty(payload["ech"], payload["echConfigList"]),
			"pbk":      jsonvalue.String(payload["pbk"]),
			"sid":      jsonvalue.String(payload["sid"]),
			"spx":      jsonvalue.String(payload["spx"]),
			"pqv":      jsonvalue.FirstNonEmpty(payload["pqv"], payload["mldsa65Verify"]),
		} {
			if value != "" {
				query.Set(key, value)
			}
		}
		if truthy(payload["allowInsecure"]) {
			query.Set("insecure", "1")
		}
		return query, true
	}
	if parsed == nil {
		return nil, false
	}
	query := parsed.Query()
	security := strings.ToLower(strings.TrimSpace(query.Get("security")))
	switch parsed.Scheme {
	case "hysteria2", "hy2":
		security = "tls"
	case "vless", "ss":
		if security != "tls" && security != "reality" {
			return nil, false
		}
	case "trojan":
		if security == "" {
			security = "tls"
		}
		if security != "tls" && security != "reality" {
			return nil, false
		}
	default:
		return nil, false
	}
	query.Set("security", security)
	query.Set("pcs", jsonvalue.FirstNonEmpty(query.Get("pcs"), query.Get("pinSHA256"), query.Get("pinnedPeerCertSha256")))
	query.Set("vcn", jsonvalue.FirstNonEmpty(query.Get("vcn"), query.Get("verifyPeerCertByName")))
	query.Set("ech", jsonvalue.FirstNonEmpty(query.Get("ech"), query.Get("echConfigList")))
	query.Set("pqv", jsonvalue.FirstNonEmpty(query.Get("pqv"), query.Get("mldsa65Verify")))
	return query, true
}

func mihomoTLSCompatibilityError(link string, parsed *url.URL) error {
	query, ok := shareLinkTLSQuery(link, parsed)
	if !ok {
		return nil
	}
	if cipherSuites := jsonvalue.FirstNonEmpty(query.Get("cs"), query.Get("cipherSuites")); cipherSuites != "" {
		return fmt.Errorf("Mihomo cannot represent Xray TLS cipherSuites; use raw, sing-box, or xray-json output")
	}
	if _, err := mihomoCertificatePin(query.Get("pcs")); err != nil {
		return err
	}
	if _, err := singlePeerVerifyName(query.Get("vcn")); err != nil {
		return fmt.Errorf("Mihomo supports exactly one certificate verification name: %w", err)
	}
	if ech := query.Get("ech"); ech != "" {
		if _, ok := canonicalECHBase64(ech); !ok {
			return fmt.Errorf("Mihomo requires ECHConfigList as valid base64; dynamic Xray ECH forms cannot be represented safely")
		}
	}
	if query.Get("security") == "reality" && (query.Get("spx") != "" || query.Get("pqv") != "") {
		return fmt.Errorf("Mihomo Reality cannot represent Xray spider-x or ML-DSA verifier fields safely")
	}
	return nil
}

func singBoxTLSCompatibilityError(link string, parsed *url.URL) error {
	query, ok := shareLinkTLSQuery(link, parsed)
	if !ok {
		return nil
	}
	if pin := query.Get("pcs"); pin != "" {
		if len(strings.Split(pin, ",")) > 1 {
			return fmt.Errorf("sing-box cannot convert multiple full-certificate SHA-256 pins to public-key pins; use raw or xray-json output")
		}
		return fmt.Errorf("sing-box cannot convert a full-certificate SHA-256 pin to its public-key pin; use raw, Xray JSON, or Mihomo output")
	}
	peerName, err := singlePeerVerifyName(query.Get("vcn"))
	if err != nil {
		return fmt.Errorf("sing-box can fold only one peer verification name into tls.server_name: %w", err)
	}
	if sni := strings.TrimSpace(query.Get("sni")); peerName != "" && sni != "" && !strings.EqualFold(peerName, sni) {
		return fmt.Errorf("sing-box cannot preserve distinct SNI %q and peer verification name %q", sni, peerName)
	}
	if parsed != nil && (parsed.Scheme == "hysteria2" || parsed.Scheme == "hy2") && query.Get("fp") != "" {
		return fmt.Errorf("sing-box Hysteria 2 QUIC does not support the Xray uTLS fingerprint extension")
	}
	if ech := query.Get("ech"); ech != "" {
		if _, ok := canonicalECHBase64(ech); !ok {
			return fmt.Errorf("sing-box requires ECHConfigList as valid base64; dynamic Xray ECH forms such as domain+https://... cannot be represented safely")
		}
	}
	if query.Get("security") == "reality" && query.Get("pqv") != "" {
		return fmt.Errorf("sing-box Reality cannot represent Xray ML-DSA verifier fields safely")
	}
	return nil
}

func mihomoCertificatePin(raw string) (string, error) {
	if strings.TrimSpace(raw) == "" {
		return "", nil
	}
	if !outboundsubapp.ValidXrayCertificatePin(raw) {
		return "", fmt.Errorf("Mihomo certificate fingerprint must be a 32-byte SHA-256 value encoded as 64 hexadecimal characters")
	}
	if len(strings.Split(raw, ",")) != 1 {
		return "", fmt.Errorf("Mihomo supports exactly one certificate fingerprint; Xray CSV pins cannot be represented safely")
	}
	return strings.ToLower(strings.ReplaceAll(strings.TrimSpace(raw), ":", "")), nil
}

func singlePeerVerifyName(raw string) (string, error) {
	names := stringList(raw)
	if len(names) == 0 {
		return "", nil
	}
	if len(names) != 1 {
		return "", fmt.Errorf("multiple verification names cannot be represented without changing semantics")
	}
	return strings.TrimSpace(names[0]), nil
}

func canonicalECHBase64(raw string) (string, bool) {
	decoded, err := decodeFlexibleBase64(strings.TrimSpace(raw))
	if err != nil || len(decoded) == 0 {
		return "", false
	}
	return base64.StdEncoding.EncodeToString(decoded), true
}

func singBoxECHConfig(raw string) (map[string]any, bool) {
	encoded, ok := canonicalECHBase64(raw)
	if !ok {
		return nil, false
	}
	pem := "-----BEGIN ECH CONFIGS-----\n" + encoded + "\n-----END ECH CONFIGS-----"
	return map[string]any{"enabled": true, "config": []string{pem}}, true
}

func applyMihomoTLSOptions(proxy map[string]any, query url.Values) {
	if alpn := stringList(query.Get("alpn")); len(alpn) > 0 {
		proxy["alpn"] = alpn
	}
	if fingerprint := query.Get("fp"); fingerprint != "" && fingerprint != "none" {
		proxy["client-fingerprint"] = fingerprint
	}
	if query.Get("security") == "tls" {
		pinValue := jsonvalue.FirstNonEmpty(query.Get("pcs"), query.Get("pinSHA256"), query.Get("pinnedPeerCertSha256"))
		if pin, err := mihomoCertificatePin(pinValue); err == nil && pin != "" {
			proxy["fingerprint"] = pin
		}
		peerNameValue := jsonvalue.FirstNonEmpty(query.Get("vcn"), query.Get("verifyPeerCertByName"))
		if peerName, err := singlePeerVerifyName(peerNameValue); err == nil && peerName != "" {
			proxy["name-cert-verify"] = peerName
		}
		if ech, ok := canonicalECHBase64(jsonvalue.FirstNonEmpty(query.Get("ech"), query.Get("echConfigList"))); ok {
			proxy["ech-opts"] = map[string]any{"enable": true, "config": ech}
		}
	}
	if query.Get("security") == "reality" {
		reality := map[string]any{}
		if publicKey := query.Get("pbk"); publicKey != "" {
			reality["public-key"] = publicKey
		}
		if shortID := query.Get("sid"); shortID != "" {
			reality["short-id"] = shortID
		}
		if len(reality) > 0 {
			proxy["reality-opts"] = reality
		}
	}
}

func renderV2RayJSONSubscription(links []string, reverse bool) (string, error) {
	return renderV2RayJSONSubscriptionWithTemplate(links, reverse, "")
}

func renderV2RayJSONSubscriptionWithTemplate(links []string, reverse bool, templateContent string) (string, error) {
	return renderV2RayJSONSubscriptionWithMetadata(links, nil, reverse, templateContent, "")
}

func renderV2RayJSONSubscriptionWithMetadata(links []string, metadata []ConfigLinkMetadata, reverse bool, templateContent, muxTemplateContent string) (string, error) {
	return renderXrayJSONSubscriptionWithMetadata(links, metadata, reverse, templateContent, muxTemplateContent, false)
}

func renderXrayJSONSubscription(links []string, reverse bool) (string, error) {
	return renderXrayJSONSubscriptionWithMetadata(links, nil, reverse, "", "", true)
}

func renderXrayJSONSubscriptionWithMetadata(links []string, metadata []ConfigLinkMetadata, reverse bool, templateContent, muxTemplateContent string, current bool) (string, error) {
	renderer := xraySubscriptionRenderer{
		current: current, hostTemplates: current, muxTemplate: muxTemplateContent,
		readTemplate: func() (settingsapp.TemplateContent, error) {
			return settingsapp.TemplateContent{Content: templateContent}, nil
		},
	}
	return renderer.render(ConfigLinksResponse{Links: links, Metadata: metadata}, reverse)
}

func flattenXrayJSONSubscription(body string) (string, error) {
	var configs []map[string]any
	decoder := json.NewDecoder(strings.NewReader(body))
	decoder.UseNumber()
	if err := decoder.Decode(&configs); err != nil {
		return "", err
	}
	for _, config := range configs {
		for _, outbound := range jsonvalue.ListAny(config["outbounds"]) {
			xrayconfig.PortableClientOutbound(mapValue(outbound))
		}
	}
	return marshalPretty(configs)
}

func applyV2RayConfigLinkMetadata(outbound map[string]any, metadata ConfigLinkMetadata, muxTemplateContent string, finalMaskInLink, current bool) error {
	if metadata.hysteriaPort > 0 && outbound["protocol"] == "hysteria" {
		// Keep the full udpHop port set while restoring this route's primary port.
		mapValue(outbound["settings"])["port"] = metadata.hysteriaPort
	}
	if len(metadata.FinalMask) > 0 && !finalMaskInLink {
		finalMask := cloneJSONMap(metadata.FinalMask)
		if err := prepareV2RayFinalMask(finalMask, current); err != nil {
			return err
		}
		stream, _ := outbound["streamSettings"].(map[string]any)
		if stream == nil {
			stream = map[string]any{}
			outbound["streamSettings"] = stream
		}
		if strings.EqualFold(jsonvalue.String(stream["network"]), "kcp") {
			metadataTransport := false
			metadataHeaders := map[string]bool{}
			for _, mask := range listOfMaps(finalMask["udp"]) {
				transport, header := v2rayMKCPMaskRole(mask, current)
				metadataTransport = metadataTransport || transport
				if header != "" {
					metadataHeaders[header] = true
				}
			}
			preserved := make([]any, 0, 2)
			for _, mask := range listOfMaps(mapValue(stream["finalmask"])["udp"]) {
				transport, header := v2rayMKCPMaskRole(mask, current)
				if !metadataTransport && (transport || (header != "" && !metadataHeaders[header])) {
					preserved = append(preserved, mask)
				}
			}
			if len(preserved) > 0 {
				if current {
					finalMask = mergeCurrentGeneratedFinalMask(finalMask, map[string]any{"udp": preserved}, true)
				} else {
					finalMask = mergeV2RayFinalMask(map[string]any{"udp": preserved}, finalMask)
				}
			}
		}
		stream["finalmask"] = finalMask
	}
	if metadata.usesMuxTemplate(outbound) {
		mux, err := v2rayMuxTemplate(muxTemplateContent)
		if err != nil {
			return err
		}
		mux["enabled"] = true
		outbound["mux"] = mux
	}
	settings := outboundHostSettings(outbound, metadata.ClientSettings)
	if err := (hostSettingsValidator{stored: true}).validate(settings); err != nil {
		return err
	}
	applyHostClientSettingsForDialect(outbound, settings, current)
	return nil
}

func (m ConfigLinkMetadata) usesMuxTemplate(outbound map[string]any) bool {
	// Legacy Vision hosts remain unchanged. An explicit XUDP pool can
	// opt in to UDP multiplexing, but the server never accepts TCP mux.
	return m.MuxEnabled && (!v2rayOutboundUsesVision(outbound) || hostVisionUDPMux(mapValue(m.ClientSettings["mux"])))
}

func v2rayOutboundUsesVision(outbound map[string]any) bool {
	if !strings.EqualFold(jsonvalue.String(outbound["protocol"]), "vless") {
		return false
	}
	if normalizeFlowForServer(jsonvalue.String(mapValue(outbound["settings"])["flow"])) == "xtls-rprx-vision" {
		return true
	}
	for _, server := range listOfMaps(mapValue(outbound["settings"])["vnext"]) {
		for _, user := range listOfMaps(server["users"]) {
			if normalizeFlowForServer(jsonvalue.String(user["flow"])) == "xtls-rprx-vision" {
				return true
			}
		}
	}
	return false
}

func v2rayMuxTemplate(content string) (map[string]any, error) {
	if strings.TrimSpace(content) == "" {
		return map[string]any{
			"enabled":         true,
			"concurrency":     8,
			"xudpConcurrency": 8,
			"xudpProxyUDP443": "reject",
		}, nil
	}
	template := map[string]any{}
	if err := json.Unmarshal([]byte(content), &template); err != nil {
		return nil, fmt.Errorf("invalid mux template: %w", err)
	}
	mux, ok := template["v2ray"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("invalid mux template: v2ray must be an object")
	}
	return cloneJSONMap(mux), nil
}

func xrayJSONTLSCompatibilityError(link string, parsed *url.URL) error {
	insecure := false
	pin := ""
	peerName := ""
	if strings.HasPrefix(strings.ToLower(strings.TrimSpace(link)), "vmess://") {
		decoded, err := decodeFlexibleBase64(strings.TrimPrefix(strings.TrimSpace(link), "vmess://"))
		if err != nil {
			return nil
		}
		var payload map[string]any
		if json.Unmarshal(decoded, &payload) != nil {
			return nil
		}
		if !strings.EqualFold(jsonvalue.String(payload["tls"]), "tls") {
			return nil
		}
		insecure = truthy(payload["allowInsecure"])
		pin = jsonvalue.FirstNonEmpty(payload["pcs"], payload["pinSHA256"], payload["pinnedPeerCertSha256"])
		peerName = jsonvalue.FirstNonEmpty(payload["vcn"], payload["verifyPeerCertByName"])
	} else if parsed != nil {
		query := parsed.Query()
		effectiveTLS := false
		switch parsed.Scheme {
		case "hysteria2", "hy2":
			effectiveTLS = true
		case "vless", "ss":
			effectiveTLS = strings.EqualFold(query.Get("security"), "tls")
		case "trojan":
			security := strings.TrimSpace(query.Get("security"))
			effectiveTLS = security == "" || strings.EqualFold(security, "tls")
		}
		if !effectiveTLS {
			return nil
		}
		insecure = queryFlag(query, "allowInsecure", "insecure")
		pin = jsonvalue.FirstNonEmpty(query.Get("pcs"), query.Get("pinSHA256"), query.Get("pinnedPeerCertSha256"))
		peerName = jsonvalue.FirstNonEmpty(query.Get("vcn"), query.Get("verifyPeerCertByName"))
	}
	if pin != "" && !outboundsubapp.ValidXrayCertificatePin(pin) {
		return fmt.Errorf("Xray certificate pins must be comma-separated 32-byte SHA-256 values encoded as 64 hexadecimal characters")
	}
	if insecure && pin == "" && peerName == "" {
		return fmt.Errorf("Xray 26.1.31+ requires certificate pinning or peer-name verification when insecure TLS verification is requested")
	}
	return nil
}

func cloneJSONMap(source map[string]any) map[string]any {
	if len(source) == 0 {
		return map[string]any{}
	}
	raw, err := json.Marshal(source)
	if err != nil {
		return map[string]any{}
	}
	var cloned map[string]any
	if err := json.Unmarshal(raw, &cloned); err != nil {
		return map[string]any{}
	}
	return cloned
}

func defaultV2RayClientConfig() map[string]any {
	return map[string]any{
		"log": map[string]any{
			"access":   "",
			"error":    "",
			"loglevel": "warning",
		},
		"inbounds": []any{
			map[string]any{
				"tag":      "socks",
				"port":     10808,
				"listen":   "::",
				"protocol": "socks",
				"sniffing": map[string]any{
					"enabled":      true,
					"destOverride": []any{"http", "tls"},
					"routeOnly":    false,
				},
				"settings": map[string]any{
					"auth":             "noauth",
					"udp":              true,
					"allowTransparent": false,
				},
			},
			map[string]any{
				"tag":      "http",
				"port":     10809,
				"listen":   "::",
				"protocol": "http",
				"sniffing": map[string]any{
					"enabled":      true,
					"destOverride": []any{"http", "tls"},
					"routeOnly":    false,
				},
				"settings": map[string]any{
					"auth":             "noauth",
					"udp":              true,
					"allowTransparent": false,
				},
			},
		},
		"outbounds": []any{},
		"dns":       map[string]any{"servers": []any{"1.1.1.1", "8.8.8.8"}},
		"routing": map[string]any{
			"domainStrategy": "AsIs",
			"rules":          []any{},
		},
	}
}

func v2rayOutboundFromShareLink(link string) (string, map[string]any, bool) {
	return v2rayOutboundFromShareLinkForDialect(link, false)
}

func v2rayOutboundFromShareLinkForDialect(link string, current bool) (string, map[string]any, bool) {
	parsed, err := parseSubscriptionShareURL(link)
	if err != nil {
		return "", nil, false
	}
	switch parsed.Scheme {
	case "vless":
		return v2rayVLESSOutbound(parsed, current)
	case "trojan":
		return v2rayTrojanOutbound(parsed, current)
	case "ss":
		return v2rayShadowsocksOutbound(parsed, current)
	case "vmess":
		return v2rayVMessOutbound(link, current)
	case "hysteria", "hysteria2", "hy2":
		return v2rayHysteriaOutbound(parsed)
	case "masque":
		return v2rayMasqueOutbound(parsed)
	default:
		return "", nil, false
	}
}

func v2rayMasqueOutbound(parsed *url.URL) (string, map[string]any, bool) {
	port, ok := parseURLPort(parsed)
	if !ok || parsed.User == nil {
		return "", nil, false
	}
	user := parsed.User.Username()
	pass, _ := parsed.User.Password()
	if user == "" || pass == "" {
		return "", nil, false
	}
	query := parsed.Query()
	query.Set("security", "tls")
	masqueSettings := map[string]any{"user": user, "pass": pass}
	if host := query.Get("host"); host != "" {
		masqueSettings["host"] = host
	}
	if path := query.Get("path"); path != "" {
		masqueSettings["path"] = path
	}
	outbound := map[string]any{
		"tag":      "proxy",
		"protocol": "masque",
		"settings": map[string]any{
			"address": parsed.Hostname(),
			"port":    port,
		},
		"streamSettings": map[string]any{
			"network":        "masque",
			"security":       "tls",
			"masqueSettings": masqueSettings,
			"tlsSettings":    v2rayTLSSettings(query),
		},
	}
	return v2rayLinkRemark(parsed), outbound, true
}

func v2rayVLESSOutbound(parsed *url.URL, current bool) (string, map[string]any, bool) {
	port, ok := parseURLPort(parsed)
	id := strings.TrimSpace(parsed.User.Username())
	if !ok || id == "" {
		return "", nil, false
	}
	query := parsed.Query()
	user := map[string]any{
		"id":         id,
		"encryption": jsonvalue.FirstNonEmpty(query.Get("encryption"), "none"),
		"level":      0,
	}
	if flow := query.Get("flow"); flow != "" {
		user["flow"] = flow
	}
	outbound := map[string]any{
		"tag":      "proxy",
		"protocol": "vless",
		"settings": map[string]any{
			"vnext": []any{map[string]any{
				"address": parsed.Hostname(),
				"port":    port,
				"users":   []any{user},
			}},
		},
	}
	if stream := v2rayStreamSettingsForDialect(query, current); len(stream) > 0 {
		outbound["streamSettings"] = stream
	}
	return v2rayLinkRemark(parsed), outbound, true
}

func v2rayTrojanOutbound(parsed *url.URL, current bool) (string, map[string]any, bool) {
	port, ok := parseURLPort(parsed)
	password := outboundsubapp.DecodedURLUserInfo(parsed.User)
	if !ok || password == "" {
		return "", nil, false
	}
	outbound := map[string]any{
		"tag":      "proxy",
		"protocol": "trojan",
		"settings": map[string]any{
			"servers": []any{map[string]any{
				"address":  parsed.Hostname(),
				"port":     port,
				"password": password,
				"level":    0,
			}},
		},
	}
	if stream := v2rayStreamSettingsForDialect(parsed.Query(), current); len(stream) > 0 {
		outbound["streamSettings"] = stream
	}
	return v2rayLinkRemark(parsed), outbound, true
}

func v2rayShadowsocksOutbound(parsed *url.URL, current bool) (string, map[string]any, bool) {
	method, password, port, ok := parseShadowsocksURL(parsed)
	if !ok {
		return "", nil, false
	}
	outbound := map[string]any{
		"tag":      "proxy",
		"protocol": "shadowsocks",
		"settings": map[string]any{
			"servers": []any{map[string]any{
				"address":  parsed.Hostname(),
				"port":     port,
				"method":   method,
				"password": password,
			}},
		},
	}
	query := parsed.Query()
	if plugin, options := parseSIP003Plugin(query.Get("plugin")); plugin == "obfs-local" || plugin == "simple-obfs" {
		if options["obfs"] == "http" {
			query.Set("type", "tcp")
			query.Set("headerType", "http")
			query.Set("host", options["obfs-host"])
		}
	}
	if stream := v2rayStreamSettingsForDialect(query, current); len(stream) > 0 {
		outbound["streamSettings"] = stream
	}
	if queryFlag(query, "mux") {
		outbound["mux"] = map[string]any{"enabled": true}
	}
	return v2rayLinkRemark(parsed), outbound, true
}

func parseShadowsocksURL(parsed *url.URL) (string, string, int, bool) {
	port, ok := parseURLPort(parsed)
	if !ok || parsed.User == nil {
		return "", "", 0, false
	}
	userInfo := parsed.User.Username()
	if password, hasPassword := parsed.User.Password(); hasPassword {
		userInfo += ":" + password
	}
	if decoded, err := decodeFlexibleBase64(userInfo); err == nil {
		userInfo = string(decoded)
	}
	method, password, ok := strings.Cut(userInfo, ":")
	if !ok || strings.TrimSpace(method) == "" || strings.TrimSpace(password) == "" {
		return "", "", 0, false
	}
	return method, password, port, true
}

func parseSIP003Plugin(raw string) (string, map[string]string) {
	parts := strings.Split(strings.TrimSpace(raw), ";")
	if len(parts) == 0 || strings.TrimSpace(parts[0]) == "" {
		return "", nil
	}
	options := make(map[string]string, len(parts)-1)
	for _, part := range parts[1:] {
		key, value, ok := strings.Cut(part, "=")
		key = strings.TrimSpace(key)
		if key == "" {
			continue
		}
		if !ok {
			options[key] = "true"
			continue
		}
		options[key] = strings.TrimSpace(value)
	}
	return strings.TrimSpace(parts[0]), options
}

func queryFlag(query url.Values, keys ...string) bool {
	for _, key := range keys {
		value := query.Get(key)
		if value == "1" || strings.EqualFold(value, "true") {
			return true
		}
	}
	return false
}

func v2rayHysteriaOutbound(parsed *url.URL) (string, map[string]any, bool) {
	if parsed.Scheme != "hysteria2" && parsed.Scheme != "hy2" {
		return "", nil, false
	}
	port, ok := parseURLPort(parsed)
	if !ok {
		return "", nil, false
	}
	query := parsed.Query()
	const version = 2
	tlsQuery := url.Values{}
	for key, values := range query {
		tlsQuery[key] = append([]string(nil), values...)
	}
	tlsQuery.Set("security", "tls")
	if pin := query.Get("pinSHA256"); pin != "" {
		tlsQuery.Set("pcs", pin)
	}
	hysteriaSettings := map[string]any{
		"version": version,
	}
	if auth := outboundsubapp.DecodedURLUserInfo(parsed.User); auth != "" {
		hysteriaSettings["auth"] = auth
	}
	stream := map[string]any{
		"network":          "hysteria",
		"security":         "tls",
		"hysteriaSettings": hysteriaSettings,
		"tlsSettings":      v2rayTLSSettings(tlsQuery),
	}
	finalMask := map[string]any{}
	if obfs := query.Get("obfs"); obfs != "" {
		settings := map[string]any{"password": query.Get("obfs-password")}
		maskType := obfs
		if obfs == "gecko" {
			maskType = "salamander"
			settings["packetSize"] = "512-1200"
		}
		finalMask["udp"] = []any{map[string]any{
			"type":     maskType,
			"settings": settings,
		}}
	}
	if ports := query.Get("mport"); ports != "" {
		finalMask["quicParams"] = map[string]any{"udpHop": map[string]any{"ports": ports}}
	}
	if len(finalMask) > 0 {
		stream["finalmask"] = finalMask
	}
	outbound := map[string]any{
		"tag":      "proxy",
		"protocol": "hysteria",
		"settings": map[string]any{
			"address": parsed.Hostname(),
			"port":    port,
			"version": version,
		},
		"streamSettings": stream,
	}
	return v2rayLinkRemark(parsed), outbound, true
}

func setVMessTransport(query url.Values, payload map[string]any) {
	query.Set("path", jsonvalue.String(payload["path"]))
	query.Set("host", jsonvalue.String(payload["host"]))
	if network := query.Get("type"); network == "grpc" || network == "gun" {
		query.Set("serviceName", jsonvalue.FirstNonEmpty(payload["serviceName"], payload["path"]))
		query.Set("authority", jsonvalue.FirstNonEmpty(payload["authority"], payload["host"]))
		query.Set("mode", jsonvalue.FirstNonEmpty(payload["mode"], payload["type"]))
	}
	query.Set("heartbeatPeriod", jsonvalue.String(payload["heartbeatPeriod"]))
}

func v2rayVMessOutbound(link string, current bool) (string, map[string]any, bool) {
	raw := strings.TrimPrefix(link, "vmess://")
	decoded, err := decodeFlexibleBase64(raw)
	if err != nil {
		return "", nil, false
	}
	var payload map[string]any
	if err := json.Unmarshal(decoded, &payload); err != nil {
		return "", nil, false
	}
	port, err := strconv.Atoi(jsonvalue.String(payload["port"]))
	if err != nil || port <= 0 || jsonvalue.String(payload["add"]) == "" || jsonvalue.String(payload["id"]) == "" {
		return "", nil, false
	}
	user := map[string]any{
		"id":       jsonvalue.String(payload["id"]),
		"alterId":  jsonvalue.Int(payload["aid"]),
		"security": jsonvalue.FirstNonEmpty(payload["scy"], "auto"),
		"level":    0,
	}
	outbound := map[string]any{
		"tag":      "proxy",
		"protocol": "vmess",
		"settings": map[string]any{
			"vnext": []any{map[string]any{
				"address": jsonvalue.String(payload["add"]),
				"port":    port,
				"users":   []any{user},
			}},
		},
	}
	query := url.Values{}
	network := jsonvalue.FirstNonEmpty(payload["net"], "tcp")
	query.Set("type", network)
	query.Set("security", jsonvalue.String(payload["tls"]))
	if network == "xhttp" || network == "splithttp" {
		query.Set("mode", jsonvalue.FirstNonEmpty(payload["mode"], payload["type"]))
		if raw := vmessXHTTPExtra(payload["extra"]); raw != "" {
			query.Set("extra", raw)
		}
	} else {
		query.Set("headerType", jsonvalue.String(payload["type"]))
	}
	setVMessTransport(query, payload)
	query.Set("sni", jsonvalue.FirstNonEmpty(payload["sni"], payload["host"]))
	query.Set("fp", jsonvalue.String(payload["fp"]))
	query.Set("cs", jsonvalue.FirstNonEmpty(payload["cs"], payload["cipherSuites"]))
	query.Set("alpn", jsonvalue.String(payload["alpn"]))
	query.Set("ech", jsonvalue.FirstNonEmpty(payload["ech"], payload["echConfigList"]))
	query.Set("vcn", jsonvalue.FirstNonEmpty(payload["vcn"], payload["verifyPeerCertByName"]))
	query.Set("pcs", jsonvalue.FirstNonEmpty(payload["pcs"], payload["pinSHA256"], payload["pinnedPeerCertSha256"]))
	if truthy(payload["allowInsecure"]) {
		query.Set("allowInsecure", "1")
	}
	query.Set("pbk", jsonvalue.String(payload["pbk"]))
	query.Set("sid", jsonvalue.String(payload["sid"]))
	query.Set("spx", jsonvalue.String(payload["spx"]))
	query.Set("pqv", jsonvalue.String(payload["pqv"]))
	query.Set("fragment", jsonvalue.String(payload["fragment"]))
	query.Set("noise", jsonvalue.String(payload["noise"]))
	query.Set("mtu", jsonvalue.String(payload["mtu"]))
	query.Set("tti", jsonvalue.String(payload["tti"]))
	if raw := vmessXHTTPExtra(payload["fm"]); raw != "" {
		query.Set("fm", raw)
	}
	if stream := v2rayStreamSettingsForDialect(query, current); len(stream) > 0 {
		outbound["streamSettings"] = stream
	}
	return jsonvalue.FirstNonEmpty(payload["ps"], "proxy"), outbound, true
}

func v2rayStreamSettings(query url.Values) map[string]any {
	return v2rayStreamSettingsForDialect(query, false)
}

func v2rayStreamSettingsForDialect(query url.Values, current bool) map[string]any {
	network := jsonvalue.FirstNonEmpty(query.Get("type"), "tcp")
	if network == "raw" {
		network = "tcp"
	}
	security := strings.TrimSpace(query.Get("security"))
	stream := map[string]any{"network": network}
	if security != "" && security != "none" {
		stream["security"] = security
		switch security {
		case "tls":
			stream["tlsSettings"] = v2rayTLSSettings(query)
		case "reality":
			stream["realitySettings"] = v2rayRealitySettings(query)
		}
	}
	switch network {
	case "ws":
		settings := map[string]any{}
		if path := query.Get("path"); path != "" {
			settings["path"] = path
		}
		if host := query.Get("host"); host != "" {
			if current {
				settings["host"] = host
			} else {
				settings["headers"] = map[string]any{"Host": host}
			}
		}
		if heartbeat := jsonvalue.Int(query.Get("heartbeatPeriod")); heartbeat > 0 {
			settings["heartbeatPeriod"] = heartbeat
		}
		if len(settings) > 0 {
			stream["wsSettings"] = settings
		}
	case "grpc", "gun":
		stream["network"] = "grpc"
		settings := map[string]any{}
		if service := query.Get("serviceName"); service != "" {
			settings["serviceName"] = service
		}
		if authority := query.Get("authority"); authority != "" {
			settings["authority"] = authority
		}
		settings["multiMode"] = query.Get("mode") == "multi"
		stream["grpcSettings"] = settings
	case "tcp":
		if header := query.Get("headerType"); header == "http" {
			settings := map[string]any{"header": map[string]any{"type": "http", "request": map[string]any{}}}
			request := settings["header"].(map[string]any)["request"].(map[string]any)
			if path := query.Get("path"); path != "" {
				request["path"] = []any{path}
			}
			if host := query.Get("host"); host != "" {
				request["headers"] = map[string]any{"Host": []any{host}}
			}
			stream["tcpSettings"] = settings
		} else {
			stream["tcpSettings"] = map[string]any{"header": map[string]any{"type": "none"}}
		}
	case "httpupgrade":
		settings := map[string]any{
			"path": jsonvalue.FirstNonEmpty(query.Get("path"), "/"),
		}
		if host := query.Get("host"); host != "" {
			settings["host"] = host
		}
		stream["httpupgradeSettings"] = settings
	case "kcp":
		settings := map[string]any{}
		if mtu := jsonvalue.Int(query.Get("mtu")); mtu > 0 {
			settings["mtu"] = mtu
		}
		if tti := jsonvalue.Int(query.Get("tti")); tti > 0 {
			settings["tti"] = tti
		}
		stream["kcpSettings"] = settings
		if finalMask := legacyMKCPFinalMask(query, current); len(finalMask) > 0 {
			stream["finalmask"] = finalMask
		}
	case "http", "h2", "h3":
		settings := map[string]any{}
		if path := query.Get("path"); path != "" {
			settings["path"] = path
		}
		if host := query.Get("host"); host != "" {
			settings["host"] = []any{host}
		}
		stream["httpSettings"] = settings
	case "quic":
		settings := map[string]any{
			"security": jsonvalue.FirstNonEmpty(query.Get("quicSecurity"), "none"),
			"key":      query.Get("key"),
			"header":   map[string]any{"type": jsonvalue.FirstNonEmpty(query.Get("headerType"), "none")},
		}
		stream["quicSettings"] = settings
	case "splithttp", "xhttp":
		settings := map[string]any{}
		if path := query.Get("path"); path != "" {
			settings["path"] = path
		}
		if host := query.Get("host"); host != "" {
			settings["host"] = host
		}
		if mode := query.Get("mode"); mode != "" {
			settings["mode"] = mode
		}
		if extra := query.Get("extra"); extra != "" {
			extraSettings := map[string]any{}
			if err := json.Unmarshal([]byte(extra), &extraSettings); err == nil {
				extraMap := map[string]any{}
				for _, key := range []string{
					"scMaxEachPostBytes", "scMinPostsIntervalMs",
					"xPaddingBytes", "noGRPCHeader", "h2Params", "xmux",
					"xPaddingObfsMode", "xPaddingKey", "xPaddingHeader", "xPaddingPlacement", "xPaddingMethod",
					"uplinkHTTPMethod", "seqPlacement", "seqKey",
					"uplinkDataPlacement", "uplinkDataKey", "uplinkChunkSize", "downloadSettings",
				} {
					if value, ok := extraSettings[key]; ok {
						extraMap[key] = value
					}
				}
				if headers := outboundsubapp.XHTTPHeadersWithoutHost(extraSettings["headers"]); len(headers) > 0 {
					extraMap["headers"] = headers
				}
				if current {
					jsonvalue.CopyOptional(extraMap, "sessionIDPlacement", extraSettings, "sessionPlacement")
					jsonvalue.CopyOptional(extraMap, "sessionIDKey", extraSettings, "sessionKey")
					jsonvalue.CopyOptional(extraMap, "sessionIDTable", extraSettings, "sessionTable")
					jsonvalue.CopyOptional(extraMap, "sessionIDLength", extraSettings, "sessionLength")
				} else {
					jsonvalue.CopyOptional(extraMap, "sessionPlacement", extraSettings, "sessionIDPlacement")
					jsonvalue.CopyOptional(extraMap, "sessionKey", extraSettings, "sessionIDKey")
					jsonvalue.CopyOptional(extraMap, "sessionTable", extraSettings, "sessionIDTable")
					jsonvalue.CopyOptional(extraMap, "sessionLength", extraSettings, "sessionIDLength")
				}

				if len(extraMap) > 0 {
					settings["extra"] = extraMap
				}
			}
		}
		if len(settings) > 0 {
			if network == "xhttp" {
				stream["xhttpSettings"] = settings
			} else {
				stream["splithttpSettings"] = settings
			}
		}
	}
	applyV2RayFinalMask(stream, query, current)
	return stream
}

func xrayJSONMKCPCompatibilityError(link string, parsed *url.URL, current bool) error {
	network := ""
	values := url.Values{}
	if strings.HasPrefix(link, "vmess://") {
		decoded, err := decodeFlexibleBase64(strings.TrimPrefix(link, "vmess://"))
		if err != nil {
			return nil
		}
		var payload map[string]any
		if json.Unmarshal(decoded, &payload) != nil {
			return nil
		}
		network = jsonvalue.String(payload["net"])
		for _, key := range []string{"mtu", "tti", "type", "host", "path"} {
			if value := jsonvalue.String(payload[key]); value != "" {
				values.Set(key, value)
			}
		}
		values.Set("seed", jsonvalue.String(payload["path"]))
		values.Set("headerType", jsonvalue.String(payload["type"]))
	} else if parsed != nil {
		values = parsed.Query()
		network = values.Get("type")
	}
	if network != "kcp" {
		return nil
	}
	if err := validateMKCPShareNumber("mtu", values.Get("mtu"), 21, maxMKCPMTU); err != nil {
		return err
	}
	ttiMaximum := int64(5000)
	if current {
		ttiMaximum = 1000
	}
	if err := validateMKCPShareNumber("tti", values.Get("tti"), 10, ttiMaximum); err != nil {
		return err
	}
	if header := normalizeShareMKCPHeader(values.Get("headerType")); header == "invalid" {
		return fmt.Errorf("Xray JSON cannot safely translate unsupported mKCP header %q to FinalMask", values.Get("headerType"))
	}
	return nil
}

func validateMKCPShareNumber(field, raw string, minimum, maximum int64) error {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	value, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
	if err != nil || value < minimum || value > maximum {
		return fmt.Errorf("Xray mKCP %s must be an integer between %d and %d", field, minimum, maximum)
	}
	return nil
}

func legacyMKCPFinalMask(query url.Values, current bool) map[string]any {
	udp := make([]any, 0, 2)
	if seed := query.Get("seed"); current && seed != "" {
		udp = append(udp, map[string]any{"type": "mkcp-legacy", "settings": map[string]any{"header": "", "value": seed}})
	} else if current && !finalMaskHasMKCPTransport(query.Get("fm"), true) {
		udp = append(udp, map[string]any{"type": "mkcp-legacy", "settings": map[string]any{"header": "", "value": ""}})
	} else if seed != "" {
		udp = append(udp, map[string]any{"type": "mkcp-aes128gcm", "settings": map[string]any{"password": seed}})
	} else if !finalMaskHasMKCPTransport(query.Get("fm"), false) {
		udp = append(udp, map[string]any{"type": "mkcp-original", "settings": map[string]any{}})
	}
	header := normalizeShareMKCPHeader(query.Get("headerType"))
	if header != "none" && header != "invalid" {
		settings := map[string]any{"header": header, "value": ""}
		maskType := "mkcp-legacy"
		if !current {
			settings = map[string]any{}
			maskType = "header-" + header
			if header == "dns" && query.Get("host") != "" {
				settings["domain"] = query.Get("host")
			}
		} else if header == "dns" {
			settings["value"] = query.Get("host")
		}
		udp = append(udp, map[string]any{"type": maskType, "settings": settings})
	}
	if len(udp) == 0 {
		return nil
	}
	return map[string]any{"udp": udp}
}

func finalMaskHasMKCPTransport(raw string, current bool) bool {
	finalMask := map[string]any{}
	if json.Unmarshal([]byte(raw), &finalMask) != nil {
		return false
	}
	for _, mask := range listOfMaps(finalMask["udp"]) {
		if transport, _ := v2rayMKCPMaskRole(mask, current); transport {
			return true
		}
	}
	return false
}

func v2rayMKCPMaskRole(mask map[string]any, current bool) (bool, string) {
	typeName := strings.ToLower(strings.TrimSpace(jsonvalue.String(mask["type"])))
	if current && typeName == "mkcp-legacy" {
		if header := strings.ToLower(strings.TrimSpace(jsonvalue.String(mapValue(mask["settings"])["header"]))); header != "" {
			return false, "header-" + header
		}
		return true, ""
	}
	if strings.HasPrefix(typeName, "mkcp-") {
		return true, ""
	}
	if strings.HasPrefix(typeName, "header-") {
		return false, typeName
	}
	return false, ""
}

func normalizeShareMKCPHeader(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "", "none":
		return "none"
	case "dns", "dtls", "srtp", "utp", "wireguard":
		return strings.ToLower(strings.TrimSpace(value))
	case "wechat", "wechat-video":
		return "wechat"
	default:
		return "invalid"
	}
}

func shareLinkHasFinalMask(link string, parsed *url.URL) bool {
	if parsed != nil && strings.TrimSpace(parsed.Query().Get("fm")) != "" {
		return true
	}
	if !strings.HasPrefix(link, "vmess://") {
		return false
	}
	decoded, err := decodeFlexibleBase64(strings.TrimPrefix(link, "vmess://"))
	if err != nil {
		return false
	}
	var payload map[string]any
	if json.Unmarshal(decoded, &payload) != nil {
		return false
	}
	switch value := payload["fm"].(type) {
	case map[string]any:
		return len(value) > 0
	case string:
		return strings.TrimSpace(value) != ""
	default:
		return value != nil
	}
}

func xrayJSONFinalMaskCompatibilityError(link string, parsed *url.URL, current bool) error {
	if current {
		return xrayJSONCurrentFinalMaskCompatibilityError(link, parsed)
	}
	return xrayJSONStableFinalMaskCompatibilityError(link, parsed)
}

func xrayJSONStableFinalMaskCompatibilityError(link string, parsed *url.URL) error {
	finalMask, err := shareLinkFinalMask(link, parsed)
	if err != nil {
		return fmt.Errorf("generic Xray JSON cannot parse FinalMask for stable v26.3.27: %w", err)
	}
	return xrayJSONStableFinalMaskValueCompatibilityError(finalMask)
}

func xrayJSONStableFinalMaskValueCompatibilityError(finalMask map[string]any) error {
	stableTypes := map[string]map[string]bool{
		"tcp": {"header-custom": true, "fragment": true, "sudoku": true},
		"udp": {
			"header-custom": true, "header-dns": true, "header-dtls": true, "header-srtp": true,
			"header-utp": true, "header-wechat": true, "header-wireguard": true,
			"mkcp-original": true, "mkcp-aes128gcm": true, "noise": true, "salamander": true,
			"sudoku": true, "xdns": true, "xicmp": true,
		},
	}
	for _, mask := range listOfMaps(finalMask["tcp"]) {
		typeName := strings.ToLower(strings.TrimSpace(jsonvalue.String(mask["type"])))
		if !stableTypes["tcp"][typeName] {
			return fmt.Errorf("generic Xray JSON targets stable v26.3.27 and cannot represent FinalMask TCP type %q", typeName)
		}
		if typeName != "fragment" {
			continue
		}
		settings := mapValue(mask["settings"])
		for _, pair := range [][2]string{{"lengths", "length"}, {"delays", "delay"}} {
			values, exists := settings[pair[0]]
			if !exists {
				continue
			}
			items := jsonvalue.ListAny(values)
			if len(items) != 1 || (settings[pair[1]] != nil && jsonvalue.String(settings[pair[1]]) != jsonvalue.String(items[0])) {
				return fmt.Errorf("generic Xray JSON targets stable v26.3.27 and cannot losslessly represent FinalMask fragment %s with multiple or conflicting ranges", pair[0])
			}
		}
	}
	for _, mask := range listOfMaps(finalMask["udp"]) {
		typeName := strings.ToLower(strings.TrimSpace(jsonvalue.String(mask["type"])))
		settings := mapValue(mask["settings"])
		if !stableTypes["udp"][typeName] {
			return fmt.Errorf("generic Xray JSON targets stable v26.3.27 and cannot represent FinalMask UDP type %q", typeName)
		}
		if typeName == "salamander" && strings.TrimSpace(jsonvalue.String(settings["packetSize"])) != "" {
			return fmt.Errorf("generic Xray JSON targets stable v26.3.27 and cannot represent Hysteria Gecko packetSize introduced in 26.6.1")
		}
		if typeName == "xdns" && (settings["domains"] != nil || settings["resolvers"] != nil) {
			return fmt.Errorf("generic Xray JSON targets stable v26.3.27 and cannot represent current FinalMask XDNS domains/resolvers")
		}
		if typeName == "xicmp" && (settings["dgram"] != nil || settings["ips"] != nil) {
			return fmt.Errorf("generic Xray JSON targets stable v26.3.27 and cannot represent current FinalMask XICMP dgram/ips")
		}
	}
	if _, exists := mapValue(finalMask["quicParams"])["bbrProfile"]; exists {
		return fmt.Errorf("generic Xray JSON targets stable v26.3.27 and cannot represent FinalMask quicParams.bbrProfile introduced after that release")
	}
	return nil
}

func xrayJSONCurrentFinalMaskCompatibilityError(link string, parsed *url.URL) error {
	finalMask, err := shareLinkFinalMask(link, parsed)
	if err != nil {
		return fmt.Errorf("xray-json cannot parse FinalMask: %w", err)
	}
	return prepareV2RayFinalMask(finalMask, true)
}

func xrayJSONCurrentFinalMaskValueCompatibilityError(finalMask map[string]any) error {
	currentTypes := map[string]map[string]bool{
		"tcp": {"header-custom": true, "fragment": true, "sudoku": true, "xmc": true},
		"udp": {
			"header-custom": true, "mkcp-legacy": true, "noise": true, "salamander": true,
			"sudoku": true, "xdns": true, "xicmp": true, "realm": true, "udphop": true,
		},
	}
	for family, supported := range currentTypes {
		masks := listOfMaps(finalMask[family])
		for index, mask := range masks {
			typeName := strings.ToLower(strings.TrimSpace(jsonvalue.String(mask["type"])))
			if !supported[typeName] {
				return fmt.Errorf("xray-json cannot represent unsupported FinalMask %s type %q", strings.ToUpper(family), typeName)
			}
			if family == "udp" && finalMaskFirstUDP(typeName) && index != 0 {
				return fmt.Errorf("xray-json requires FinalMask UDP %s at index 0", typeName)
			}
			if family == "udp" && typeName == "sudoku" && index != len(masks)-1 {
				return fmt.Errorf("xray-json requires FinalMask UDP sudoku as the last layer")
			}
		}
	}
	return nil
}

func shareLinkFinalMask(link string, parsed *url.URL) (map[string]any, error) {
	var raw any
	if strings.HasPrefix(strings.ToLower(strings.TrimSpace(link)), "vmess://") {
		decoded, err := decodeFlexibleBase64(strings.TrimPrefix(strings.TrimSpace(link), "vmess://"))
		if err != nil {
			return nil, err
		}
		payload := map[string]any{}
		if err := json.Unmarshal(decoded, &payload); err != nil {
			return nil, err
		}
		raw = payload["fm"]
	} else if parsed != nil {
		raw = parsed.Query().Get("fm")
	}
	switch value := raw.(type) {
	case nil:
		return nil, nil
	case map[string]any:
		return value, nil
	case string:
		if strings.TrimSpace(value) == "" {
			return nil, nil
		}
		result := map[string]any{}
		if err := json.Unmarshal([]byte(value), &result); err != nil {
			return nil, err
		}
		return result, nil
	default:
		return nil, fmt.Errorf("unsupported FinalMask value type %T", raw)
	}
}

func shareLinkXHTTPExtra(link string, parsed *url.URL) (map[string]any, bool) {
	if strings.HasPrefix(strings.ToLower(strings.TrimSpace(link)), "vmess://") {
		decoded, err := decodeFlexibleBase64(strings.TrimPrefix(strings.TrimSpace(link), "vmess://"))
		if err != nil {
			return nil, false
		}
		payload := map[string]any{}
		if json.Unmarshal(decoded, &payload) != nil {
			return nil, false
		}
		network := strings.ToLower(jsonvalue.FirstNonEmpty(payload["net"], "tcp"))
		if network != "xhttp" && network != "splithttp" {
			return nil, false
		}
		return xhttpExtraMap(payload["extra"]), true
	}
	if parsed == nil {
		return nil, false
	}
	network := strings.ToLower(jsonvalue.FirstNonEmpty(parsed.Query().Get("type"), "tcp"))
	if network != "xhttp" && network != "splithttp" {
		return nil, false
	}
	return xhttpExtraMap(parsed.Query().Get("extra")), true
}

func xhttpExtraMap(value any) map[string]any {
	switch typed := value.(type) {
	case map[string]any:
		return typed
	case string:
		result := map[string]any{}
		if json.Unmarshal([]byte(typed), &result) == nil {
			return result
		}
	}
	return map[string]any{}
}

func v2rayTLSSettings(query url.Values) map[string]any {
	settings := map[string]any{"show": false}
	if sni := query.Get("sni"); sni != "" {
		settings["serverName"] = sni
	}
	if cipherSuites := jsonvalue.FirstNonEmpty(query.Get("cs"), query.Get("cipherSuites")); cipherSuites != "" {
		settings["cipherSuites"] = cipherSuites
		settings["fingerprint"] = "unsafe"
	} else if fp := query.Get("fp"); fp != "" {
		settings["fingerprint"] = fp
	}
	if alpn := query.Get("alpn"); alpn != "" {
		settings["alpn"] = stringList(alpn)
	}
	if ech := query.Get("ech"); ech != "" {
		settings["echConfigList"] = ech
	}
	if vcn := jsonvalue.FirstNonEmpty(query.Get("vcn"), query.Get("verifyPeerCertByName")); vcn != "" {
		settings["verifyPeerCertByName"] = vcn
	}
	if pcs := jsonvalue.FirstNonEmpty(query.Get("pcs"), query.Get("pinSHA256")); pcs != "" {
		settings["pinnedPeerCertSha256"] = pcs
	}
	return settings
}

func v2rayRealitySettings(query url.Values) map[string]any {
	settings := map[string]any{"show": false}
	if sni := query.Get("sni"); sni != "" {
		settings["serverName"] = sni
	}
	if fp := query.Get("fp"); fp != "" {
		settings["fingerprint"] = fp
	}
	if pbk := query.Get("pbk"); pbk != "" {
		settings["publicKey"] = pbk
	}
	if query.Has("sid") {
		settings["shortId"] = query.Get("sid")
	}
	if spx := query.Get("spx"); spx != "" {
		settings["spiderX"] = spx
	}
	if pqv := query.Get("pqv"); pqv != "" {
		settings["mldsa65Verify"] = pqv
	}
	return settings
}

func applyV2RayFinalMask(stream map[string]any, query url.Values, current bool) {
	merged := mergeV2RayFinalMask(stream["finalmask"], nil)
	if raw := query.Get("fm"); raw != "" {
		var parsed map[string]any
		if err := json.Unmarshal([]byte(raw), &parsed); err == nil {
			if current {
				merged = mergeCurrentGeneratedFinalMask(parsed, merged, true)
			} else {
				merged = mergeV2RayFinalMask(merged, parsed)
			}
		}
	}
	if generated := finalMaskFromLinkParams(query); len(generated) > 0 {
		if current {
			merged = mergeCurrentGeneratedFinalMask(merged, generated, false)
		} else {
			merged = mergeV2RayFinalMask(merged, generated)
		}
	}
	if len(merged) > 0 {
		if current {
			_ = normalizeV2RayFinalMaskForCurrent(merged)
		} else {
			normalizeV2RayFinalMaskForStable(merged)
		}
		stream["finalmask"] = merged
	}
}

func prepareV2RayOutboundFinalMask(outbound map[string]any, current bool) error {
	stream := mapValue(outbound["streamSettings"])
	finalMask, ok := stream["finalmask"].(map[string]any)
	if !ok || len(finalMask) == 0 {
		return nil
	}
	return prepareV2RayFinalMask(finalMask, current)
}

func prepareV2RayFinalMask(finalMask map[string]any, current bool) error {
	if !current {
		if err := xrayJSONStableFinalMaskValueCompatibilityError(finalMask); err != nil {
			return err
		}
		normalizeV2RayFinalMaskForStable(finalMask)
		return nil
	}
	if err := normalizeV2RayFinalMaskForCurrent(finalMask); err != nil {
		return err
	}
	return xrayJSONCurrentFinalMaskValueCompatibilityError(finalMask)
}

func normalizeV2RayFinalMaskForStable(finalMask map[string]any) {
	for _, mask := range listOfMaps(finalMask["tcp"]) {
		if !strings.EqualFold(jsonvalue.String(mask["type"]), "fragment") {
			continue
		}
		settings := mapValue(mask["settings"])
		for _, pair := range [][2]string{{"lengths", "length"}, {"delays", "delay"}} {
			if values := jsonvalue.ListAny(settings[pair[0]]); len(values) == 1 {
				settings[pair[1]] = values[0]
				delete(settings, pair[0])
			}
		}
	}
}

func normalizeV2RayFinalMaskForCurrent(finalMask map[string]any) error {
	for _, mask := range listOfMaps(finalMask["tcp"]) {
		if !strings.EqualFold(jsonvalue.String(mask["type"]), "fragment") {
			continue
		}
		settings := mapValue(mask["settings"])
		for _, pair := range [][2]string{{"length", "lengths"}, {"delay", "delays"}} {
			singular, hasSingular := settings[pair[0]]
			plural, hasPlural := settings[pair[1]]
			if hasPlural {
				values := jsonvalue.ListAny(plural)
				if hasSingular && (len(values) != 1 || jsonvalue.String(values[0]) != jsonvalue.String(singular)) {
					return fmt.Errorf("xray-json cannot losslessly represent conflicting FinalMask fragment %s/%s", pair[0], pair[1])
				}
				delete(settings, pair[0])
			} else if hasSingular {
				settings[pair[1]] = []any{singular}
				delete(settings, pair[0])
			}
		}
	}

	udp := jsonvalue.ListAny(finalMask["udp"])
	for _, raw := range udp {
		mask, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		typeName := strings.ToLower(strings.TrimSpace(jsonvalue.String(mask["type"])))
		settings := mapValue(mask["settings"])
		header, value := "", ""
		switch typeName {
		case "mkcp-original":
			if unsupported := firstUnsupportedConfigKey(settings); unsupported != "" {
				return fmt.Errorf("xray-json cannot losslessly convert mkcp-original setting %q", unsupported)
			}
		case "mkcp-aes128gcm":
			if unsupported := firstUnsupportedConfigKey(settings, "password"); unsupported != "" {
				return fmt.Errorf("xray-json cannot losslessly convert mkcp-aes128gcm setting %q", unsupported)
			}
			value = jsonvalue.String(settings["password"])
		case "header-dns", "header-dtls", "header-srtp", "header-utp", "header-wechat", "header-wireguard":
			header = strings.TrimPrefix(typeName, "header-")
			allowed := []string{}
			if header == "dns" {
				allowed = []string{"domain"}
				value = jsonvalue.String(settings["domain"])
			}
			if unsupported := firstUnsupportedConfigKey(settings, allowed...); unsupported != "" {
				return fmt.Errorf("xray-json cannot losslessly convert %s setting %q", typeName, unsupported)
			}
		default:
			continue
		}
		mask["type"] = "mkcp-legacy"
		mask["settings"] = map[string]any{"header": header, "value": value}
	}

	return nil
}

func mergeCurrentGeneratedFinalMask(base, generated map[string]any, afterLeading bool) map[string]any {
	merged := mergeV2RayFinalMask(base, nil)
	for key, value := range generated {
		if key != "udp" {
			merged = mergeV2RayFinalMask(merged, map[string]any{key: value})
			continue
		}
		insert := jsonvalue.ListAny(generated["udp"])
		if len(insert) == 0 {
			continue
		}
		existing := jsonvalue.ListAny(merged["udp"])
		index := len(existing)
		if afterLeading {
			index = 0
			if len(existing) > 0 {
				typeName := strings.ToLower(strings.TrimSpace(jsonvalue.String(mapValue(existing[0])["type"])))
				if finalMaskFirstUDP(typeName) {
					index = 1
				}
			}
		} else if index > 0 && strings.EqualFold(jsonvalue.String(mapValue(existing[index-1])["type"]), "sudoku") {
			index--
		}
		items := make([]any, 0)
		items = append(items, existing[:index]...)
		items = append(items, insert...)
		items = append(items, existing[index:]...)
		merged["udp"] = items
	}
	return merged
}

func finalMaskFromLinkParams(query url.Values) map[string]any {
	result := map[string]any{}
	if fragment := fragmentFinalMask(query.Get("fragment")); len(fragment) > 0 {
		result["tcp"] = []any{map[string]any{"type": "fragment", "settings": fragment}}
	}
	if noises := noiseFinalMask(query.Get("noise")); len(noises) > 0 {
		result["udp"] = []any{map[string]any{"type": "noise", "settings": map[string]any{"noise": noises}}}
	}
	return result
}

func fragmentFinalMask(value string) map[string]any {
	parts := splitCommaLines(value)
	if len(parts) == 0 {
		return nil
	}
	length := firstSliceValue(parts, 0)
	if length == "" {
		return nil
	}
	settings := map[string]any{"length": length}
	if interval := firstSliceValue(parts, 1); interval != "" {
		settings["delay"] = interval
	}
	if packets := firstSliceValue(parts, 2); packets != "" {
		settings["packets"] = packets
	}
	if maxSplit := firstSliceValue(parts, 3); maxSplit != "" {
		settings["maxSplit"] = maxSplit
	}
	return settings
}

func noiseFinalMask(value string) []any {
	patterns := strings.Split(value, "&")
	result := make([]any, 0, len(patterns))
	for _, raw := range patterns {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			continue
		}
		noiseType := "rand"
		rest := raw
		if before, after, ok := strings.Cut(raw, ":"); ok {
			noiseType = strings.ToLower(strings.TrimSpace(before))
			rest = after
		}
		switch noiseType {
		case "rand", "str", "hex", "base64":
		default:
			noiseType = "rand"
		}
		parts := splitCommaLines(rest)
		packet := firstSliceValue(parts, 0)
		if packet == "" {
			continue
		}
		item := map[string]any{}
		if noiseType == "rand" {
			item["rand"] = packet
		} else {
			item["type"] = noiseType
			item["packet"] = packet
		}
		if delay := firstSliceValue(parts, 1); delay != "" {
			item["delay"] = delay
		}
		result = append(result, item)
	}
	return result
}

func mergeV2RayFinalMask(base any, extra map[string]any) map[string]any {
	merged := map[string]any{}
	if baseMap, ok := base.(map[string]any); ok {
		for key, value := range baseMap {
			switch key {
			case "tcp", "udp":
				if items := jsonvalue.ListAny(value); len(items) > 0 {
					merged[key] = append([]any(nil), items...)
				}
			default:
				merged[key] = value
			}
		}
	}
	for key, value := range extra {
		switch key {
		case "tcp", "udp":
			items := append(jsonvalue.ListAny(merged[key]), jsonvalue.ListAny(value)...)
			if len(items) > 0 {
				merged[key] = items
			}
		default:
			merged[key] = value
		}
	}
	return merged
}

func firstSliceValue(values []string, index int) string {
	if index < 0 || index >= len(values) {
		return ""
	}
	return strings.TrimSpace(values[index])
}

func v2rayLinkRemark(parsed *url.URL) string {
	if parsed.Fragment == "" {
		return "proxy"
	}
	return parsed.Fragment
}

const fallbackSubscriptionPageTemplate = `<!DOCTYPE html>
<html>
<head>
    <meta charset="utf-8">
    <title>Subscription Information</title>
    <style>
        body { font-family: Arial, sans-serif; padding: 20px; }
        h1 { margin-top: 0; }
        .link-input { margin-bottom: 10px; }
        .copy-button { margin-left: 10px; }
        .status { display: inline-block; padding: 3px 8px; border-radius: 3px; font-weight: bold; font-size: 16px; line-height: 1; }
        .active { background-color: #4CAF50; color: white; }
        .limited { background-color: #F44336; color: white; }
        .expired { background-color: #FF9800; color: white; }
        .disabled { background-color: #9E9E9E; color: white; }
        .qr-popup { position: fixed; top: 50%; left: 50%; transform: translate(-50%, -50%); background-color: white; padding: 10px 25px 25px 25px; border-radius: 8px; box-shadow: 0 2px 8px rgba(0,0,0,.1); display: none; z-index: 9999; }
        .qr-close-button { text-align: right; margin-bottom: 5px; margin-right: -15px; }
        input[type=text] { width: min(900px, 80vw); }
    </style>
    <script src="https://cdnjs.cloudflare.com/ajax/libs/qrcodejs/1.0.0/qrcode.min.js"></script>
</head>
<body>
    <h1>User Information</h1>
    <p>Username: {{ user.username }}</p>
    <p>Status: <span class="status {{ user.status_class }}">{{ user.status }}</span></p>
    <p>Data Limit: {% if not user.data_limit %}∞{% else %}{{ user.data_limit | bytesformat }}{% endif %}</p>
    <p>Data Used: {{ user.used_traffic | bytesformat }}{% if user.data_limit_reset_strategy != 'no_reset' %} (resets every {{ user.data_limit_reset_strategy }}){% endif %}</p>
    <p>Expiration Date: {% if not user.expire %}∞{% else %}{{ user.expire | datetime }} ({{ remaining_days | int }} days remaining){% endif %}</p>
    <p><a href="{{ usage_url }}">Usage</a>{% if support_url %} · <a href="{{ support_url }}">Support</a>{% endif %}</p>
    {% if user.status == 'active' or user.status == 'on_hold' or user.placeholder %}
    <h2>Links:</h2>
    <ul>
        {% for link in user.links %}
        <li class="link-input">
            <input type="text" value="{{ link }}" readonly>
            <button class="copy-button" onclick="copyLink(this.previousElementSibling.value, this)">Copy</button>
            <button class="qr-button" data-link="{{ link }}">QR Code</button>
        </li>
        {% endfor %}
    </ul>
    <div class="qr-popup" id="qrPopup">
        <div class="qr-close-button"><button onclick="closeQrPopup()">X</button></div>
        <div id="qrCodeContainer"></div>
    </div>
    {% endif %}
    <script>
        function copyLink(link, button) {
            const tempInput = document.createElement('input');
            tempInput.setAttribute('value', link);
            document.body.appendChild(tempInput);
            tempInput.select();
            document.execCommand('copy');
            document.body.removeChild(tempInput);
            button.textContent = 'Copied!';
            setTimeout(function () { button.textContent = 'Copy'; }, 1500);
        }
        const qrButtons = document.querySelectorAll('.qr-button');
        const qrPopup = document.getElementById('qrPopup');
        const qrCodeContainer = document.getElementById('qrCodeContainer');
        qrButtons.forEach((qrButton) => {
            qrButton.addEventListener('click', () => {
                const link = qrButton.dataset.link;
                while (qrCodeContainer.firstChild) qrCodeContainer.removeChild(qrCodeContainer.firstChild);
                new QRCode(qrCodeContainer, { text: link, width: 256, height: 256, correctLevel: QRCode.CorrectLevel.L });
                qrPopup.style.display = 'block';
            });
        });
        function closeQrPopup() { document.getElementById('qrPopup').style.display = 'none'; }
    </script>
</body>
</html>`

var (
	subscriptionTemplateFiltersOnce        sync.Once
	subscriptionTemplateFiltersErr         error
	subscriptionTemplateTagPattern         = regexp.MustCompile(`(?s)(\{\{.*?\}\}|\{%.*?%\})`)
	subscriptionCurrentTimeSetPattern      = regexp.MustCompile(`(?s)\{%\s*set\s+current_timestamp\s*=.*?%\}`)
	subscriptionRemainingSetPattern        = regexp.MustCompile(`(?s)\{%\s*set\s+remaining_days\s*=.*?%\}`)
	subscriptionPythonDatetimeFilter       = regexp.MustCompile(`\|\s*datetime\s*\([^)]*\)`)
	subscriptionPythonBytesFormatFilter    = regexp.MustCompile(`\|\s*bytesformat\s*\([^)]*\)`)
	subscriptionPythonIntFilter            = regexp.MustCompile(`\|\s*int\s*\([^)]*\)`)
	subscriptionPythonDefaultFilterPattern = regexp.MustCompile(`\|\s*default\s*\(([^)]*)\)`)
	subscriptionRemainingDaysClampPattern  = regexp.MustCompile(`\{\{\s*remaining_days\s*\|\s*int\s+if\s*\([^}]*remaining_days[^}]*\)\s*>\s*-?1\s+else\s+0\s*\}\}`)
	subscriptionDirectUserLinksPattern     = regexp.MustCompile(`\{\{\s*user\.links\s*\}\}`)
)

func renderSubscriptionPageTemplate(content string, user UserDetail, links []string, usageURL string, supportURL string, profileTitle string, token string, vpnInfo ...map[string]any) (string, error) {
	if err := registerSubscriptionTemplateFilters(); err != nil {
		return "", err
	}
	if strings.TrimSpace(content) == "" {
		content = fallbackSubscriptionPageTemplate
	}
	tpl, err := pongo2.FromString(normalizeLegacySubscriptionTemplate(content))
	if err != nil {
		return "", err
	}
	rendered, err := tpl.Execute(subscriptionTemplateContext(user, links, usageURL, supportURL, profileTitle, token, vpnInfo...))
	if err != nil {
		return "", err
	}
	return rendered, nil
}

func registerSubscriptionTemplateFilters() error {
	subscriptionTemplateFiltersOnce.Do(func() {
		for name, filter := range map[string]pongo2.FilterFunction{
			"bytesformat": subscriptionBytesFilter,
			"datetime":    subscriptionDatetimeFilter,
			"int":         subscriptionIntFilter,
		} {
			if err := pongo2.RegisterFilter(name, filter); err != nil && !strings.Contains(strings.ToLower(err.Error()), "already") {
				subscriptionTemplateFiltersErr = err
				return
			}
		}
	})
	return subscriptionTemplateFiltersErr
}

func normalizeLegacySubscriptionTemplate(content string) string {
	normalized := subscriptionTemplateTagPattern.ReplaceAllStringFunc(content, func(tag string) string {
		return strings.Join(strings.Fields(tag), " ")
	})
	normalized = strings.ReplaceAll(normalized, "user.status.value", "user.status")
	normalized = strings.ReplaceAll(normalized, "user.data_limit_reset_strategy.value", "user.data_limit_reset_strategy")
	normalized = subscriptionCurrentTimeSetPattern.ReplaceAllString(normalized, "")
	normalized = subscriptionRemainingSetPattern.ReplaceAllString(normalized, "")
	normalized = strings.ReplaceAll(normalized, "now().timestamp()", "current_timestamp")
	normalized = strings.ReplaceAll(normalized, "datetime.now().timestamp()", "current_timestamp")
	normalized = subscriptionPythonDatetimeFilter.ReplaceAllString(normalized, "| datetime")
	normalized = subscriptionPythonBytesFormatFilter.ReplaceAllString(normalized, "| bytesformat")
	normalized = subscriptionPythonIntFilter.ReplaceAllString(normalized, "| int")
	normalized = subscriptionPythonDefaultFilterPattern.ReplaceAllString(normalized, `| default:$1`)
	normalized = subscriptionRemainingDaysClampPattern.ReplaceAllString(normalized, `{{ remaining_days | int }}`)
	normalized = subscriptionDirectUserLinksPattern.ReplaceAllString(normalized, `{{ links_text|safe }}`)
	normalized = strings.ReplaceAll(normalized, "user.status == 'active'", "user.status == 'active' or user.status == 'on_hold' or user.placeholder")
	normalized = strings.ReplaceAll(normalized, `user.status == "active"`, `user.status == "active" or user.status == "on_hold" or user.placeholder`)
	return normalized
}

func subscriptionTemplateContext(user UserDetail, links []string, usageURL string, supportURL string, profileTitle string, token string, vpnInfo ...map[string]any) pongo2.Context {
	var dataLimit any
	if user.DataLimit != nil && *user.DataLimit > 0 {
		dataLimit = *user.DataLimit
	}
	var expire any
	if user.Expire != nil && *user.Expire > 0 {
		expire = *user.Expire
	}
	resetStrategy := strings.TrimSpace(user.DataLimitResetStrategy)
	if resetStrategy == "" {
		resetStrategy = "no_reset"
	}
	vpn := map[string]any{}
	if len(vpnInfo) > 0 && vpnInfo[0] != nil {
		vpn = vpnInfo[0]
	}
	placeholder, _ := vpn["placeholder"].(bool)
	onlineCount := user.OnlineCount
	if value, ok := vpn["online_count"].(int64); ok {
		onlineCount = value
	}
	announce, _ := vpn["announce"].(string)
	announceURL, _ := vpn["announce_url"].(string)
	webPushPublicKey, _ := vpn["web_push_public_key"].(string)
	webPushBaseURL, _ := vpn["web_push_base_url"].(string)
	if webPushBaseURL == "" && strings.HasSuffix(usageURL, "/usage") {
		webPushBaseURL = strings.TrimSuffix(usageURL, "/usage") + "/push"
	}
	webPushSWURL := "/rebecca-sub-sw.js"
	webPushManifestURL := ""
	if webPushBaseURL != "" {
		webPushSWURL = webPushBaseURL + "/sw.js"
		webPushManifestURL = webPushBaseURL + "/manifest.webmanifest"
	}
	context := pongo2.Context{
		"user": map[string]any{
			"username":                   user.Username,
			"status":                     user.Status,
			"status_class":               subscriptionStatusClass(user.Status),
			"data_limit":                 dataLimit,
			"used_traffic":               user.UsedTraffic,
			"data_limit_reset_strategy":  resetStrategy,
			"expire":                     expire,
			"created_at":                 user.CreatedAt,
			"online_at":                  user.OnlineAt,
			"online_count":               onlineCount,
			"announce":                   announce,
			"announce_url":               announceURL,
			"links":                      links,
			"subscription_url":           user.SubscriptionURL,
			"subscription_urls":          user.SubscriptionURLs,
			"service_id":                 user.ServiceID,
			"service_name":               user.ServiceName,
			"placeholder":                placeholder,
			"subscription_profile_title": profileTitle,
			"profile_title":              profileTitle,
			"brand_name":                 profileTitle,
		},
		"links":                      links,
		"links_text":                 legacyTemplateStringList(links),
		"announce":                   announce,
		"announce_url":               announceURL,
		"usage_url":                  usageURL,
		"support_url":                supportURL,
		"subscription_profile_title": profileTitle,
		"profile_title":              profileTitle,
		"brand_name":                 profileTitle,
		"token":                      token,
		"current_timestamp":          time.Now().UTC().Unix(),
		"remaining_days":             subscriptionRemainingDaysInt(user.Expire),
		"web_push_enabled":           webPushPublicKey != "",
		"web_push_public_key":        webPushPublicKey,
		"web_push_base_url":          webPushBaseURL,
		"web_push_sw_url":            webPushSWURL,
		"web_push_manifest_url":      webPushManifestURL,
	}
	for _, key := range []string{"openvpn", "wireguard", "amneziawg", "l2tp", "pptp", "ikev2", "anyconnect", "sstp", "gre"} {
		if value, ok := vpn[key]; ok {
			context[key] = value
		}
	}
	context["vpn"] = vpn
	return context
}

func legacyTemplateStringList(values []string) string {
	if len(values) == 0 {
		return "[]"
	}
	quoted := make([]string, 0, len(values))
	for _, value := range values {
		escaped := strings.ReplaceAll(value, `\`, `\\`)
		escaped = strings.ReplaceAll(escaped, `'`, `\'`)
		quoted = append(quoted, `'`+escaped+`'`)
	}
	return "[" + strings.Join(quoted, ", ") + "]"
}

func subscriptionBytesFilter(in *pongo2.Value, param *pongo2.Value) (*pongo2.Value, *pongo2.Error) {
	return pongo2.AsValue(formatBytes(int64(in.Integer()))), nil
}

func subscriptionDatetimeFilter(in *pongo2.Value, param *pongo2.Value) (*pongo2.Value, *pongo2.Error) {
	return pongo2.AsValue(time.Unix(int64(in.Integer()), 0).UTC().Format("2006-01-02 15:04:05")), nil
}

func subscriptionIntFilter(in *pongo2.Value, param *pongo2.Value) (*pongo2.Value, *pongo2.Error) {
	return pongo2.AsValue(in.Integer()), nil
}

func subscriptionStatusClass(status string) string {
	switch status {
	case "active", "limited", "expired", "disabled":
		return status
	case "on_hold":
		return "active"
	default:
		return "disabled"
	}
}

func subscriptionRemainingDaysInt(value *int64) int64 {
	if value == nil || *value <= 0 {
		return 0
	}
	days := int64(time.Until(time.Unix(*value, 0).UTC()).Hours() / 24)
	if days < 0 {
		return 0
	}
	return days
}

func formatBytes(value int64) string {
	if value < 0 {
		value = 0
	}
	units := []string{"B", "KB", "MB", "GB", "TB", "PB"}
	size := float64(value)
	unit := 0
	for size >= 1024 && unit < len(units)-1 {
		size /= 1024
		unit++
	}
	if unit == 0 {
		return strconv.FormatInt(value, 10) + " " + units[unit]
	}
	return strconv.FormatFloat(size, 'f', 2, 64) + " " + units[unit]
}

func clashProxyFromShareLink(name string, link string) (map[string]any, bool) {
	parsed, err := parseSubscriptionShareURL(link)
	if err != nil {
		return nil, false
	}
	switch parsed.Scheme {
	case "ss":
		return clashShadowsocksProxy(name, parsed)
	case "vless":
		return clashVLESSProxy(name, parsed)
	case "trojan":
		return clashTrojanProxy(name, parsed)
	case "vmess":
		return clashVMessProxy(name, parsed)
	case "hysteria", "hysteria2", "hy2":
		return clashHysteriaProxy(name, parsed)
	default:
		return nil, false
	}
}

func parseSubscriptionShareURL(link string) (*url.URL, error) {
	if strings.HasPrefix(link, "hysteria2://") || strings.HasPrefix(link, "hy2://") {
		return parseHysteria2ShareURL(link)
	}
	if strings.HasPrefix(strings.ToLower(strings.TrimSpace(link)), "v2rayn://shadowsocks/") {
		normalized, err := outboundsubapp.NormalizeV2rayNShadowsocks(link)
		if err != nil {
			return nil, err
		}
		return url.Parse(normalized)
	}
	return url.Parse(link)
}

func supportedSubscriptionScheme(link string, parsed *url.URL) (string, bool) {
	if strings.HasPrefix(strings.ToLower(strings.TrimSpace(link)), "v2rayn://shadowsocks/") {
		return "ss", true
	}
	scheme := ""
	if parsed != nil {
		scheme = strings.ToLower(strings.TrimSpace(parsed.Scheme))
	}
	if scheme == "" {
		if rawScheme, _, ok := strings.Cut(strings.TrimSpace(link), ":"); ok {
			scheme = strings.ToLower(strings.TrimSpace(rawScheme))
		}
	}
	switch scheme {
	case "vless", "vmess", "trojan", "ss", "hysteria", "hysteria2", "hy2":
		return scheme, true
	default:
		return scheme, false
	}
}

func subscriptionLinkConversionError(format string, index int, scheme string, cause error) error {
	if cause != nil {
		return fmt.Errorf("%s subscription link %d (%s) is invalid: %w", format, index+1, scheme, cause)
	}
	return fmt.Errorf("%s subscription link %d (%s) cannot be converted safely", format, index+1, scheme)
}

func clashShadowsocksProxy(name string, parsed *url.URL) (map[string]any, bool) {
	method, password, port, ok := parseShadowsocksURL(parsed)
	if !ok {
		return nil, false
	}
	proxy := map[string]any{
		"name":     name,
		"type":     "ss",
		"server":   parsed.Hostname(),
		"port":     port,
		"cipher":   method,
		"password": password,
		"udp":      true,
	}
	query := parsed.Query()
	plugin, options := parseSIP003Plugin(query.Get("plugin"))
	if plugin == "" && shadowsocksHasNativeStreamSettings(parsed) {
		return nil, false
	}
	switch plugin {
	case "obfs-local", "simple-obfs":
		proxy["plugin"] = "obfs"
		pluginOpts := map[string]any{"mode": jsonvalue.FirstNonEmpty(options["obfs"], "http")}
		if host := options["obfs-host"]; host != "" {
			pluginOpts["host"] = host
		}
		proxy["plugin-opts"] = pluginOpts
	case "v2ray-plugin":
		proxy["plugin"] = "v2ray-plugin"
		pluginOpts := make(map[string]any, len(options))
		for key, value := range options {
			if value == "true" {
				pluginOpts[key] = true
			} else {
				pluginOpts[key] = value
			}
		}
		proxy["plugin-opts"] = pluginOpts
	}
	return proxy, true
}

func shadowsocksHasNativeStreamSettings(parsed *url.URL) bool {
	if parsed == nil || parsed.Scheme != "ss" {
		return false
	}
	query := parsed.Query()
	security := strings.ToLower(strings.TrimSpace(query.Get("security")))
	network := strings.ToLower(jsonvalue.FirstNonEmpty(query.Get("type"), "tcp"))
	header := strings.ToLower(strings.TrimSpace(query.Get("headerType")))
	return (security != "" && security != "none") || (network != "tcp" && network != "raw") || (header != "" && header != "none") || strings.TrimSpace(query.Get("fm")) != "" || queryFlag(query, "mux")
}

func clashHysteriaProxy(name string, parsed *url.URL) (map[string]any, bool) {
	port, ok := parseURLPort(parsed)
	if !ok {
		return nil, false
	}
	password := outboundsubapp.DecodedURLUserInfo(parsed.User)
	query := parsed.Query()
	version2 := parsed.Scheme == "hysteria2" || parsed.Scheme == "hy2"
	typeName := "hysteria"
	if version2 {
		typeName = "hysteria2"
	}
	proxy := map[string]any{
		"name":   name,
		"type":   typeName,
		"server": parsed.Hostname(),
		"port":   port,
		"udp":    true,
	}
	if version2 {
		if password != "" {
			proxy["password"] = password
		}
	} else {
		if password == "" {
			return nil, false
		}
		proxy["auth-str"] = password
		proxy["up"] = jsonvalue.FirstNonEmpty(query.Get("up"), "100 Mbps")
		proxy["down"] = jsonvalue.FirstNonEmpty(query.Get("down"), "100 Mbps")
	}
	if ports := query.Get("mport"); ports != "" {
		proxy["ports"] = ports
	}
	if obfs := query.Get("obfs"); obfs != "" {
		proxy["obfs"] = obfs
		if version2 && strings.EqualFold(obfs, "gecko") {
			proxy["obfs-min-packet-size"], proxy["obfs-max-packet-size"] = geckoPacketSizes(query)
		}
	}
	if password := query.Get("obfs-password"); password != "" {
		proxy["obfs-password"] = password
	}
	if sni := query.Get("sni"); sni != "" {
		proxy["sni"] = sni
	}
	if pin := jsonvalue.FirstNonEmpty(query.Get("pinSHA256"), query.Get("pcs")); pin != "" {
		if normalized, err := mihomoCertificatePin(pin); err == nil {
			proxy["fingerprint"] = normalized
		}
	}
	if peerName, err := singlePeerVerifyName(jsonvalue.FirstNonEmpty(query.Get("vcn"), query.Get("verifyPeerCertByName"))); err == nil && peerName != "" {
		proxy["name-cert-verify"] = peerName
	}
	if alpn := stringList(query.Get("alpn")); len(alpn) > 0 {
		proxy["alpn"] = alpn
	}
	if ech, ok := canonicalECHBase64(jsonvalue.FirstNonEmpty(query.Get("ech"), query.Get("echConfigList"))); ok {
		proxy["ech-opts"] = map[string]any{"enable": true, "config": ech}
	}
	if queryFlag(query, "allowInsecure", "insecure") {
		proxy["skip-cert-verify"] = true
	}
	return proxy, true
}

func clashVLESSProxy(name string, parsed *url.URL) (map[string]any, bool) {
	port, ok := parseURLPort(parsed)
	if !ok || strings.TrimSpace(parsed.User.Username()) == "" {
		return nil, false
	}
	query := parsed.Query()
	network := jsonvalue.FirstNonEmpty(query.Get("type"), "tcp")
	security := query.Get("security")
	proxy := map[string]any{
		"name":    name,
		"type":    "vless",
		"server":  parsed.Hostname(),
		"port":    port,
		"uuid":    parsed.User.Username(),
		"network": network,
		"udp":     true,
	}
	if security == "tls" || security == "reality" {
		proxy["tls"] = true
	}
	if sni := query.Get("sni"); sni != "" {
		proxy["servername"] = sni
	}
	if flow := query.Get("flow"); flow != "" {
		proxy["flow"] = flow
	}
	if encryption := strings.TrimSpace(query.Get("encryption")); encryption != "" && encryption != "none" {
		proxy["encryption"] = encryption
	}
	if queryFlag(query, "allowInsecure", "insecure") {
		proxy["skip-cert-verify"] = true
	}
	applyMihomoTLSOptions(proxy, query)
	appendClashNetworkOptions(proxy, network, query)
	return proxy, true
}

func clashTrojanProxy(name string, parsed *url.URL) (map[string]any, bool) {
	port, ok := parseURLPort(parsed)
	password := outboundsubapp.DecodedURLUserInfo(parsed.User)
	if !ok || password == "" {
		return nil, false
	}
	query := parsed.Query()
	if query.Get("security") == "" {
		query.Set("security", "tls")
	}
	network := jsonvalue.FirstNonEmpty(query.Get("type"), "tcp")
	proxy := map[string]any{
		"name":     name,
		"type":     "trojan",
		"server":   parsed.Hostname(),
		"port":     port,
		"password": password,
		"network":  network,
		"udp":      true,
	}
	if query.Get("security") == "tls" || query.Get("security") == "reality" {
		proxy["tls"] = true
	}
	if sni := query.Get("sni"); sni != "" {
		proxy["sni"] = sni
	}
	if queryFlag(query, "allowInsecure", "insecure") {
		proxy["skip-cert-verify"] = true
	}
	applyMihomoTLSOptions(proxy, query)
	appendClashNetworkOptions(proxy, network, query)
	return proxy, true
}

func clashVMessProxy(name string, parsed *url.URL) (map[string]any, bool) {
	raw := strings.TrimPrefix(parsed.String(), "vmess://")
	decoded, err := decodeFlexibleBase64(raw)
	if err != nil {
		return nil, false
	}
	var payload map[string]any
	if err := json.Unmarshal(decoded, &payload); err != nil {
		return nil, false
	}
	port, err := strconv.Atoi(jsonvalue.String(payload["port"]))
	if err != nil || port <= 0 {
		return nil, false
	}
	network := jsonvalue.FirstNonEmpty(payload["net"], "tcp")
	proxy := map[string]any{
		"name":    name,
		"type":    "vmess",
		"server":  jsonvalue.String(payload["add"]),
		"port":    port,
		"uuid":    jsonvalue.String(payload["id"]),
		"alterId": jsonvalue.Int(payload["aid"]),
		"cipher":  jsonvalue.FirstNonEmpty(payload["scy"], "auto"),
		"network": network,
		"udp":     true,
	}
	security := strings.ToLower(jsonvalue.String(payload["tls"]))
	if security == "tls" || security == "reality" {
		proxy["tls"] = true
	}
	if sni := jsonvalue.FirstNonEmpty(payload["sni"], payload["host"]); sni != "" {
		proxy["servername"] = sni
	}
	query := url.Values{}
	query.Set("security", security)
	setVMessTransport(query, payload)
	query.Set("sni", jsonvalue.FirstNonEmpty(payload["sni"], payload["host"]))
	query.Set("fp", jsonvalue.String(payload["fp"]))
	query.Set("cs", jsonvalue.FirstNonEmpty(payload["cs"], payload["cipherSuites"]))
	query.Set("alpn", jsonvalue.String(payload["alpn"]))
	query.Set("pcs", jsonvalue.FirstNonEmpty(payload["pcs"], payload["pinSHA256"], payload["pinnedPeerCertSha256"]))
	query.Set("vcn", jsonvalue.FirstNonEmpty(payload["vcn"], payload["verifyPeerCertByName"]))
	query.Set("ech", jsonvalue.FirstNonEmpty(payload["ech"], payload["echConfigList"]))
	query.Set("pbk", jsonvalue.String(payload["pbk"]))
	query.Set("sid", jsonvalue.String(payload["sid"]))
	query.Set("spx", jsonvalue.String(payload["spx"]))
	query.Set("pqv", jsonvalue.FirstNonEmpty(payload["pqv"], payload["mldsa65Verify"]))
	if network == "xhttp" || network == "splithttp" {
		query.Set("mode", jsonvalue.FirstNonEmpty(payload["mode"], payload["type"]))
		if raw := vmessXHTTPExtra(payload["extra"]); raw != "" {
			query.Set("extra", raw)
		}
	}
	applyMihomoTLSOptions(proxy, query)
	appendClashNetworkOptions(proxy, network, query)
	return proxy, true
}

func vmessXHTTPExtra(value any) string {
	if raw, ok := value.(string); ok {
		return raw
	}
	encoded, err := json.Marshal(value)
	if err != nil || string(encoded) == "null" {
		return ""
	}
	return string(encoded)
}

func appendClashNetworkOptions(proxy map[string]any, network string, query url.Values) {
	switch network {
	case "ws":
		opts := map[string]any{}
		if path := query.Get("path"); path != "" {
			opts["path"] = path
		}
		if host := query.Get("host"); host != "" {
			opts["headers"] = map[string]any{"Host": host}
		}
		if len(opts) > 0 {
			proxy["ws-opts"] = opts
		}
	case "grpc":
		opts := map[string]any{}
		if service := query.Get("serviceName"); service != "" {
			opts["grpc-service-name"] = service
		}
		if len(opts) > 0 {
			proxy["grpc-opts"] = opts
		}
	case "http":
		opts := map[string]any{}
		if host := query.Get("host"); host != "" {
			opts["headers"] = map[string]any{"Host": []string{host}}
		}
		if path := query.Get("path"); path != "" {
			opts["path"] = []string{path}
		}
		if len(opts) > 0 {
			proxy["http-opts"] = opts
		}
	case "xhttp", "splithttp":
		if opts := clashXHTTPOptions(query); len(opts) > 0 {
			proxy["xhttp-opts"] = opts
		}
	}
}

func clashXHTTPOptions(query url.Values) map[string]any {
	source := map[string]any{}
	if raw := query.Get("extra"); raw != "" {
		_ = json.Unmarshal([]byte(raw), &source)
	}
	opts := map[string]any{}
	for _, key := range []string{"path", "host", "mode"} {
		if value := query.Get(key); value != "" {
			opts[key] = value
		}
	}
	fields := map[string]string{
		"noGRPCHeader":         "no-grpc-header",
		"xPaddingBytes":        "x-padding-bytes",
		"xPaddingObfsMode":     "x-padding-obfs-mode",
		"xPaddingKey":          "x-padding-key",
		"xPaddingHeader":       "x-padding-header",
		"xPaddingPlacement":    "x-padding-placement",
		"xPaddingMethod":       "x-padding-method",
		"uplinkHTTPMethod":     "uplink-http-method",
		"sessionIDTable":       "session-table",
		"sessionIDLength":      "session-length",
		"seqPlacement":         "seq-placement",
		"seqKey":               "seq-key",
		"uplinkDataPlacement":  "uplink-data-placement",
		"uplinkDataKey":        "uplink-data-key",
		"uplinkChunkSize":      "uplink-chunk-size",
		"scMaxEachPostBytes":   "sc-max-each-post-bytes",
		"scMinPostsIntervalMs": "sc-min-posts-interval-ms",
	}
	if headers := outboundsubapp.XHTTPHeadersWithoutHost(source["headers"]); len(headers) > 0 {
		opts["headers"] = headers
	}
	for sourceKey, targetKey := range fields {
		if value, ok := source[sourceKey]; ok {
			opts[targetKey] = value
		}
		if value := query.Get(sourceKey); value != "" {
			opts[targetKey] = value
		}
	}
	copyMihomoXHTTPAlias(opts, source, query, "sessionIDPlacement", "sessionPlacement", "session-placement")
	copyMihomoXHTTPAlias(opts, source, query, "sessionIDKey", "sessionKey", "session-key")
	copyMihomoXHTTPAlias(opts, source, query, "sessionIDTable", "sessionTable", "session-table")
	copyMihomoXHTTPAlias(opts, source, query, "sessionIDLength", "sessionLength", "session-length")
	if xmux, ok := source["xmux"].(map[string]any); ok {
		reuse := mihomoXHTTPReuseSettings(xmux)
		if len(reuse) > 0 {
			opts["reuse-settings"] = reuse
		}
	}
	if download, err := mihomoXHTTPDownloadSettings(source["downloadSettings"]); err == nil && len(download) > 0 {
		opts["download-settings"] = download
	}
	return opts
}

func mihomoXHTTPDownloadSettings(value any) (map[string]any, error) {
	source := mapValue(value)
	if len(source) == 0 {
		return nil, nil
	}
	if unsupported := firstUnsupportedConfigKey(source, "address", "port", "method", "network", "security", "tlsSettings", "realitySettings", "xhttpSettings", "splithttpSettings"); unsupported != "" {
		return nil, fmt.Errorf("Mihomo download-settings cannot safely represent Xray downloadSettings.%s", unsupported)
	}
	network := strings.ToLower(jsonvalue.FirstNonEmpty(source["method"], source["network"], "xhttp"))
	if network != "xhttp" && network != "splithttp" {
		return nil, fmt.Errorf("Mihomo download-settings requires nested XHTTP transport, got %q", network)
	}
	result := map[string]any{}
	if address := jsonvalue.String(source["address"]); address != "" {
		result["server"] = address
	}
	if port := jsonvalue.Int(source["port"]); port > 0 {
		result["port"] = port
	}
	security := strings.ToLower(jsonvalue.String(source["security"]))
	if security != "" && security != "none" && security != "tls" && security != "reality" {
		return nil, fmt.Errorf("Mihomo download-settings cannot safely represent Xray security %q", security)
	}
	if security == "tls" || security == "reality" {
		result["tls"] = true
	}
	if err := mapMihomoDownloadTLS(result, mapValue(source["tlsSettings"])); err != nil {
		return nil, err
	}
	if security == "reality" {
		if err := mapMihomoDownloadReality(result, mapValue(source["realitySettings"])); err != nil {
			return nil, err
		}
	}
	xhttp := mapValue(firstNonEmptyValue(source["xhttpSettings"], source["splithttpSettings"]))
	if unsupported := firstUnsupportedConfigKey(xhttp, "path", "host", "headers", "xmux", "extra"); unsupported != "" {
		return nil, fmt.Errorf("Mihomo download-settings cannot safely represent nested XHTTP field %q", unsupported)
	}
	if path := jsonvalue.String(xhttp["path"]); path != "" {
		result["path"] = path
	}
	if host := jsonvalue.String(xhttp["host"]); host != "" {
		result["host"] = host
	}
	if headers := outboundsubapp.XHTTPHeadersWithoutHost(xhttp["headers"]); len(headers) > 0 {
		result["headers"] = headers
	}
	xmux := mapValue(xhttp["xmux"])
	if extra := mapValue(xhttp["extra"]); len(extra) > 0 {
		if unsupported := firstUnsupportedConfigKey(extra, "xmux"); unsupported != "" {
			return nil, fmt.Errorf("Mihomo download-settings cannot safely represent nested XHTTP extra field %q", unsupported)
		}
		if len(xmux) == 0 {
			xmux = mapValue(extra["xmux"])
		}
	}
	if reuse := mihomoXHTTPReuseSettings(xmux); len(reuse) > 0 {
		result["reuse-settings"] = reuse
	}
	return result, nil
}

func mapMihomoDownloadTLS(result map[string]any, tls map[string]any) error {
	if len(tls) == 0 {
		return nil
	}
	metadata := mapValue(tls["settings"])
	if unsupported := firstUnsupportedConfigKey(tls,
		"show", "serverName", "sni", "fingerprint", "alpn", "allowInsecure", "settings",
		"pinnedPeerCertSha256", "pinSHA256", "pcs", "verifyPeerCertByName", "vcn", "echConfigList", "ech",
	); unsupported != "" {
		return fmt.Errorf("Mihomo download-settings cannot safely represent Xray tlsSettings.%s", unsupported)
	}
	if unsupported := firstUnsupportedConfigKey(metadata,
		"serverName", "sni", "fingerprint", "alpn", "allowInsecure",
		"pinnedPeerCertSha256", "pinSHA256", "pcs", "verifyPeerCertByName", "vcn", "echConfigList", "ech",
	); unsupported != "" {
		return fmt.Errorf("Mihomo download-settings cannot safely represent Xray tlsSettings.settings.%s", unsupported)
	}
	if serverName := jsonvalue.FirstNonEmpty(tls["serverName"], tls["sni"], metadata["serverName"], metadata["sni"]); serverName != "" {
		result["servername"] = serverName
	}
	if fingerprint := jsonvalue.FirstNonEmpty(tls["fingerprint"], metadata["fingerprint"]); fingerprint != "" {
		result["client-fingerprint"] = fingerprint
	}
	if alpn := stringList(firstNonEmptyValue(tls["alpn"], metadata["alpn"])); len(alpn) > 0 {
		result["alpn"] = alpn
	}
	if jsonvalue.Bool(firstNonEmptyValue(tls["allowInsecure"], metadata["allowInsecure"])) {
		result["skip-cert-verify"] = true
	}
	pin := jsonvalue.FirstNonEmpty(
		tls["pinnedPeerCertSha256"], tls["pinSHA256"], tls["pcs"],
		metadata["pinnedPeerCertSha256"], metadata["pinSHA256"], metadata["pcs"],
	)
	if pin != "" {
		normalized, err := mihomoCertificatePin(pin)
		if err != nil {
			return fmt.Errorf("Mihomo download-settings: %w", err)
		}
		result["fingerprint"] = normalized
	}
	peerName := jsonvalue.FirstNonEmpty(tls["verifyPeerCertByName"], tls["vcn"], metadata["verifyPeerCertByName"], metadata["vcn"])
	if peerName != "" {
		normalized, err := singlePeerVerifyName(peerName)
		if err != nil {
			return fmt.Errorf("Mihomo download-settings supports exactly one certificate verification name: %w", err)
		}
		result["name-cert-verify"] = normalized
	}
	ech := jsonvalue.FirstNonEmpty(tls["echConfigList"], tls["ech"], metadata["echConfigList"], metadata["ech"])
	if ech != "" {
		encoded, ok := canonicalECHBase64(ech)
		if !ok {
			return fmt.Errorf("Mihomo download-settings requires ECHConfigList as valid base64")
		}
		result["ech-opts"] = map[string]any{"enable": true, "config": encoded}
	}
	return nil
}

func mapMihomoDownloadReality(result map[string]any, reality map[string]any) error {
	if len(reality) == 0 {
		return nil
	}
	metadata := mapValue(reality["settings"])
	if unsupported := firstUnsupportedConfigKey(reality, "show", "serverName", "sni", "fingerprint", "publicKey", "shortId", "settings"); unsupported != "" {
		return fmt.Errorf("Mihomo download-settings cannot safely represent Xray realitySettings.%s", unsupported)
	}
	if unsupported := firstUnsupportedConfigKey(metadata, "serverName", "sni", "fingerprint", "publicKey", "shortId"); unsupported != "" {
		return fmt.Errorf("Mihomo download-settings cannot safely represent Xray realitySettings.settings.%s", unsupported)
	}
	if serverName := jsonvalue.FirstNonEmpty(reality["serverName"], reality["sni"], metadata["serverName"], metadata["sni"]); serverName != "" {
		result["servername"] = serverName
	}
	if fingerprint := jsonvalue.FirstNonEmpty(reality["fingerprint"], metadata["fingerprint"]); fingerprint != "" {
		result["client-fingerprint"] = fingerprint
	}
	options := map[string]any{}
	if publicKey := jsonvalue.FirstNonEmpty(reality["publicKey"], metadata["publicKey"]); publicKey != "" {
		options["public-key"] = publicKey
	}
	if shortID := jsonvalue.FirstNonEmpty(reality["shortId"], metadata["shortId"]); shortID != "" {
		options["short-id"] = shortID
	}
	if len(options) > 0 {
		result["reality-opts"] = options
	}
	return nil
}

func mihomoXHTTPReuseSettings(xmux map[string]any) map[string]any {
	result := map[string]any{}
	for sourceKey, targetKey := range map[string]string{
		"maxConcurrency":   "max-concurrency",
		"maxConnections":   "max-connections",
		"cMaxReuseTimes":   "c-max-reuse-times",
		"hMaxRequestTimes": "h-max-request-times",
		"hMaxReusableSecs": "h-max-reusable-secs",
		"hKeepAlivePeriod": "h-keep-alive-period",
		"keepAlivePeriod":  "h-keep-alive-period",
	} {
		if value, exists := xmux[sourceKey]; exists {
			result[targetKey] = value
		}
	}
	return result
}

func firstUnsupportedConfigKey(values map[string]any, allowed ...string) string {
	allowedSet := make(map[string]struct{}, len(allowed))
	for _, key := range allowed {
		allowedSet[key] = struct{}{}
	}
	for key, value := range values {
		if _, ok := allowedSet[key]; !ok && configValuePresent(value) {
			return key
		}
	}
	return ""
}

func configValuePresent(value any) bool {
	switch typed := value.(type) {
	case nil:
		return false
	case string:
		return strings.TrimSpace(typed) != ""
	case bool:
		return typed
	case int:
		return typed != 0
	case int64:
		return typed != 0
	case float64:
		return typed != 0
	case []any:
		return len(typed) > 0
	case []string:
		return len(typed) > 0
	case map[string]any:
		return len(typed) > 0
	default:
		return true
	}
}

func copyMihomoXHTTPAlias(opts map[string]any, source map[string]any, query url.Values, current string, legacy string, target string) {
	if value, ok := source[current]; ok {
		opts[target] = value
	} else if value, ok := source[legacy]; ok {
		opts[target] = value
	}
	if value := jsonvalue.FirstNonEmpty(query.Get(current), query.Get(legacy)); value != "" {
		opts[target] = value
	}
}

func writeClashProxy(b *strings.Builder, proxy map[string]any) {
	order := []string{
		"name", "type", "server", "port", "cipher", "password", "uuid", "alterId",
		"tls", "servername", "sni", "skip-cert-verify", "client-fingerprint", "fingerprint", "name-cert-verify",
		"flow", "encryption", "network", "udp", "plugin", "plugin-opts", "auth-str", "up", "down",
		"ports", "obfs", "obfs-password", "obfs-min-packet-size", "obfs-max-packet-size", "alpn", "ech-opts",
		"ws-opts", "grpc-opts", "http-opts", "xhttp-opts", "reality-opts",
	}
	b.WriteString("  - ")
	first := true
	for _, key := range order {
		value, ok := proxy[key]
		if !ok || isEmptyYAMLValue(value) {
			continue
		}
		if first {
			b.WriteString(key)
			b.WriteString(": ")
			writeYAMLInlineValue(b, value)
			b.WriteString("\n")
			first = false
			continue
		}
		b.WriteString("    ")
		b.WriteString(key)
		b.WriteString(":")
		writeYAMLValue(b, value, 4)
	}
}

func writeYAMLValue(b *strings.Builder, value any, indent int) {
	switch typed := value.(type) {
	case map[string]any:
		b.WriteString("\n")
		writeYAMLMap(b, typed, indent+2)
	case map[string]string:
		b.WriteString("\n")
		mapped := make(map[string]any, len(typed))
		for key, value := range typed {
			mapped[key] = value
		}
		writeYAMLMap(b, mapped, indent+2)
	default:
		b.WriteString(" ")
		writeYAMLInlineValue(b, value)
		b.WriteString("\n")
	}
}

func writeYAMLMap(b *strings.Builder, values map[string]any, indent int) {
	keys := []string{"mode", "host", "path", "headers", "Host", "grpc-service-name", "public-key", "short-id", "spider-x"}
	seen := map[string]bool{}
	for _, key := range keys {
		if value, ok := values[key]; ok && !isEmptyYAMLValue(value) {
			writeYAMLMapItem(b, key, value, indent)
			seen[key] = true
		}
	}
	remaining := make([]string, 0, len(values)-len(seen))
	for key, value := range values {
		if seen[key] || isEmptyYAMLValue(value) {
			continue
		}
		remaining = append(remaining, key)
	}
	sort.Strings(remaining)
	for _, key := range remaining {
		value := values[key]
		writeYAMLMapItem(b, key, value, indent)
	}
}

func writeYAMLMapItem(b *strings.Builder, key string, value any, indent int) {
	b.WriteString(strings.Repeat(" ", indent))
	b.WriteString(key)
	b.WriteString(":")
	writeYAMLValue(b, value, indent)
}

func writeYAMLInlineValue(b *strings.Builder, value any) {
	switch typed := value.(type) {
	case bool:
		if typed {
			b.WriteString("true")
		} else {
			b.WriteString("false")
		}
	case int:
		b.WriteString(strconv.Itoa(typed))
	case int64:
		b.WriteString(strconv.FormatInt(typed, 10))
	case float64:
		b.WriteString(strconv.FormatFloat(typed, 'f', -1, 64))
	case []string:
		b.WriteString("[")
		for index, item := range typed {
			if index > 0 {
				b.WriteString(", ")
			}
			b.WriteString(yamlQuote(item))
		}
		b.WriteString("]")
	default:
		b.WriteString(yamlQuote(jsonvalue.String(typed)))
	}
}

func yamlQuote(value string) string {
	return strconv.Quote(value)
}

func isEmptyYAMLValue(value any) bool {
	switch typed := value.(type) {
	case nil:
		return true
	case string:
		return typed == ""
	case []string:
		return len(typed) == 0
	case map[string]any:
		return len(typed) == 0
	default:
		return false
	}
}

func parseURLPort(parsed *url.URL) (int, bool) {
	port, err := strconv.Atoi(parsed.Port())
	return port, err == nil && port > 0
}

func decodeFlexibleBase64(value string) ([]byte, error) {
	value = strings.TrimSpace(value)
	if decoded, err := base64.StdEncoding.DecodeString(value); err == nil {
		return decoded, nil
	}
	if decoded, err := base64.RawStdEncoding.DecodeString(value); err == nil {
		return decoded, nil
	}
	if decoded, err := base64.URLEncoding.DecodeString(value); err == nil {
		return decoded, nil
	}
	return base64.RawURLEncoding.DecodeString(value)
}

func marshalPretty(value any) (string, error) {
	raw, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

func subscriptionUsageRange(startRaw string, endRaw string) (time.Time, time.Time, error) {
	end := time.Now().UTC()
	start := end.Add(-30 * 24 * time.Hour)
	if strings.TrimSpace(startRaw) != "" {
		parsed, err := parseSubscriptionTime(startRaw)
		if err != nil {
			return time.Time{}, time.Time{}, err
		}
		start = parsed
	}
	if strings.TrimSpace(endRaw) != "" {
		parsed, err := parseSubscriptionTime(endRaw)
		if err != nil {
			return time.Time{}, time.Time{}, err
		}
		end = parsed
	}
	if end.Before(start) {
		return time.Time{}, time.Time{}, fmt.Errorf("invalid range")
	}
	return start, end, nil
}

func parseSubscriptionTime(value string) (time.Time, error) {
	value = strings.TrimSpace(value)
	for _, layout := range []string{time.RFC3339Nano, time.RFC3339, "2006-01-02T15:04:05.999999", "2006-01-02T15:04:05", "2006-01-02 15:04:05.999999", "2006-01-02 15:04:05"} {
		if parsed, err := time.Parse(layout, value); err == nil {
			return parsed.UTC(), nil
		}
	}
	return time.Time{}, fmt.Errorf("invalid time")
}

func parseDBTime(value any) (time.Time, bool) {
	switch typed := value.(type) {
	case nil:
		return time.Time{}, false
	case time.Time:
		return typed.UTC(), true
	case string:
		parsed, err := parseSubscriptionTime(typed)
		return parsed, err == nil
	case []byte:
		parsed, err := parseSubscriptionTime(string(typed))
		return parsed, err == nil
	default:
		parsed, err := parseSubscriptionTime(fmt.Sprint(typed))
		return parsed, err == nil
	}
}

func normalizeSubscriptionKey(value string) (string, bool) {
	cleaned := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(value), "-", ""))
	return cleaned, len(cleaned) == 32 && isHexString(cleaned)
}

func firstVersion(value string) string {
	re := regexp.MustCompile(`(\d+(?:\.\d+){1,2})`)
	match := re.FindStringSubmatch(value)
	if len(match) > 1 {
		return match[1]
	}
	return ""
}

func versionAtLeast(value string, minimum string) bool {
	left := versionParts(value)
	right := versionParts(minimum)
	for len(left) < len(right) {
		left = append(left, 0)
	}
	for len(right) < len(left) {
		right = append(right, 0)
	}
	for i := range left {
		if left[i] > right[i] {
			return true
		}
		if left[i] < right[i] {
			return false
		}
	}
	return true
}

func versionParts(value string) []int {
	parts := strings.Split(value, ".")
	result := make([]int, 0, len(parts))
	for _, part := range parts {
		n, _ := strconv.Atoi(part)
		result = append(result, n)
	}
	return result
}

func sameUTCDate(left time.Time, right time.Time) bool {
	l := left.UTC()
	r := right.UTC()
	return l.Year() == r.Year() && l.YearDay() == r.YearDay()
}

func int64Value(value any) int64 {
	switch typed := value.(type) {
	case float64:
		return int64(typed)
	case int64:
		return typed
	case int:
		return int64(typed)
	case json.Number:
		n, _ := typed.Int64()
		return n
	default:
		n, _ := strconv.ParseInt(strings.TrimSpace(fmt.Sprint(value)), 10, 64)
		return n
	}
}

func htmlEscape(value string) string {
	replacer := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&#34;")
	return replacer.Replace(value)
}
