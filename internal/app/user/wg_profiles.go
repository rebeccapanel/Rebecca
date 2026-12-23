package user

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"net"
	"net/url"
	"path"
	"strings"

	"golang.org/x/crypto/curve25519"

	"github.com/rebeccapanel/rebecca/internal/app/jsonvalue"
)

const (
	defaultWGProfilePoolCIDR     = "10.69.0.0/16"
	wgAndroidTunnelNameMaxLength = 15
)

type WGProfile struct {
	HostTag         string `json:"host_tag"`
	HostName        string `json:"host_name"`
	InboundTag      string `json:"inbound_tag"`
	Remark          string `json:"remark"`
	Filename        string `json:"filename"`
	DownloadURL     string `json:"download_url,omitempty"`
	Link            string `json:"link,omitempty"`
	Body            string `json:"body,omitempty"`
	Server          string `json:"server"`
	Address         string `json:"address"`
	Port            int    `json:"port"`
	ClientAddress   string `json:"client_address"`
	ClientPublicKey string `json:"client_public_key"`
	ServerPublicKey string `json:"server_public_key"`
}

type wgProfileMaterial struct {
	Body            string
	Link            string
	ClientAddress   string
	ClientPublicKey string
	ServerPublicKey string
	Port            int
}

func (s Service) WGProfiles(ctx context.Context, userID int64, hostTag string, includeBody bool) ([]WGProfile, error) {
	return s.wgProfiles(ctx, userID, hostTag, includeBody, "wireguard")
}

func (s Service) AWGProfiles(ctx context.Context, userID int64, hostTag string, includeBody bool) ([]WGProfile, error) {
	return s.wgProfiles(ctx, userID, hostTag, includeBody, "amneziawg")
}

func (s Service) wgProfiles(ctx context.Context, userID int64, hostTag string, includeBody bool, protocol string) ([]WGProfile, error) {
	item, err := s.repo.ConfigLinkUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	if item.ServiceID == nil || *item.ServiceID <= 0 {
		return []WGProfile{}, nil
	}
	inbounds, inboundOrder, err := s.repo.ResolvedInboundsByTag(ctx)
	if err != nil {
		return nil, err
	}
	hosts, err := s.repo.hosts(ctx)
	if err != nil {
		return nil, err
	}
	item.XrayInboundsByTag = inbounds
	item.XrayInboundOrder = inboundOrder
	item.Hosts = hosts
	if item.ServiceHostOrders == nil {
		orders, err := s.repo.serviceHostOrders(ctx, []int64{*item.ServiceID})
		if err != nil {
			return nil, err
		}
		item.ServiceHostOrders = orders[*item.ServiceID]
	}
	hosts = s.repo.personalizeConfigHosts(ctx, &item, hosts)
	if strings.TrimSpace(item.ServerIP) == "" {
		item.ServerIP = s.repo.configServerIP(ctx)
	}
	if err := s.repo.populateTunnelAddresses(ctx, &item, inbounds, protocol); err != nil {
		return nil, err
	}

	inboundIndex := make(map[string]int, len(inboundOrder))
	for i, tag := range inboundOrder {
		inboundIndex[tag] = i
	}
	selectedHosts := selectConfigHosts(hosts, item.ServiceID)
	sortConfigHosts(selectedHosts, item.ServiceHostOrders, inboundIndex)
	variables := configFormatVariables(item)
	profiles := make([]WGProfile, 0)
	for _, selected := range selectedHosts {
		host := selected.host
		inbound, ok := inbounds[host.InboundTag]
		if !ok || normalizeProxyProtocol(jsonvalue.String(inbound["protocol"])) != protocol {
			continue
		}
		inboundVariables := cloneFormatVariables(variables)
		inboundVariables["PROTOCOL"] = protocol
		inboundVariables["protocol"] = protocol
		inboundVariables["TRANSPORT"] = configTransportName(inbound)
		inboundVariables["transport"] = strings.ToLower(inboundVariables["TRANSPORT"])
		remark, address, effective, ok := effectiveInboundForHost(item.Username, inboundVariables, inbound, host)
		if !ok {
			continue
		}
		tag := WGHostTag(host, remark, address)
		if hostTag != "" && !WGHostTagMatches(host, remark, address, tag, hostTag) {
			continue
		}
		material, err := buildWGProfileMaterialForProtocol(item, remark, address, effective, host, includeBody, protocol)
		if err != nil {
			return nil, err
		}
		profiles = append(profiles, WGProfile{
			HostTag:         tag,
			HostName:        jsonvalue.FirstNonEmpty(host.Remark, remark, address),
			InboundTag:      host.InboundTag,
			Remark:          remark,
			Filename:        WGProfileFilename(item.Username, tag),
			Link:            material.Link,
			Body:            material.Body,
			Server:          address,
			Address:         address,
			Port:            material.Port,
			ClientAddress:   material.ClientAddress,
			ClientPublicKey: material.ClientPublicKey,
			ServerPublicKey: material.ServerPublicKey,
		})
	}
	return profiles, nil
}

func (s Service) generateWGProfile(ctx context.Context, user UserDetail, req SubscriptionRenderRequest) (SubscriptionHTTPResponse, error) {
	profiles, err := s.WGProfiles(ctx, user.ID, jsonvalue.FirstNonEmpty(req.HostTag, req.InboundTag), true)
	if err != nil {
		return SubscriptionHTTPResponse{}, err
	}
	if len(profiles) == 0 {
		return SubscriptionHTTPResponse{}, clientError(404, "WireGuard profile not found")
	}
	profile := profiles[0]
	return SubscriptionHTTPResponse{
		Status:    200,
		MediaType: "application/x-wireguard-profile",
		Headers: map[string]string{
			"content-disposition": `attachment; filename="` + profile.Filename + `"`,
		},
		Body: []byte(profile.Body),
	}, nil
}

func (s Service) generateAWGProfile(ctx context.Context, user UserDetail, req SubscriptionRenderRequest) (SubscriptionHTTPResponse, error) {
	profiles, err := s.AWGProfiles(ctx, user.ID, jsonvalue.FirstNonEmpty(req.HostTag, req.InboundTag), true)
	if err != nil {
		return SubscriptionHTTPResponse{}, err
	}
	if len(profiles) == 0 {
		return SubscriptionHTTPResponse{}, clientError(404, "AmneziaWG profile not found")
	}
	profile := profiles[0]
	return SubscriptionHTTPResponse{Status: 200, MediaType: "application/x-wireguard-profile", Headers: map[string]string{"content-disposition": `attachment; filename="` + profile.Filename + `"`}, Body: []byte(profile.Body)}, nil
}

func (s Service) WGDownloadProfiles(ctx context.Context, user UserDetail, subscriptionURL string) ([]WGProfile, error) {
	return s.wgDownloadProfiles(ctx, user, subscriptionURL, "wireguard")
}

func (s Service) AWGDownloadProfiles(ctx context.Context, user UserDetail, subscriptionURL string) ([]WGProfile, error) {
	return s.wgDownloadProfiles(ctx, user, subscriptionURL, "amneziawg")
}

func (s Service) wgDownloadProfiles(ctx context.Context, user UserDetail, subscriptionURL, protocol string) ([]WGProfile, error) {
	profiles, err := s.wgProfiles(ctx, user.ID, "", true, protocol)
	if err != nil {
		return nil, err
	}
	if len(profiles) == 0 {
		return []WGProfile{}, nil
	}
	baseURL, err := url.Parse(subscriptionURL)
	if err != nil {
		return profiles, nil
	}
	basePath := strings.TrimRight(baseURL.Path, "/")
	if strings.HasSuffix(basePath, "/usage") || strings.HasSuffix(basePath, "/info") {
		basePath = path.Dir(basePath)
	}
	for i := range profiles {
		profiles[i].DownloadURL = wgProfileDownloadURL(baseURL, basePath, profiles[i].HostTag, protocol)
	}
	return profiles, nil
}

func (s Service) WGDownloadLinks(ctx context.Context, user UserDetail, subscriptionURL string) ([]string, error) {
	profiles, err := s.WGDownloadProfiles(ctx, user, subscriptionURL)
	if err != nil {
		return nil, err
	}
	links := make([]string, 0, len(profiles))
	for _, profile := range profiles {
		if strings.TrimSpace(profile.DownloadURL) != "" {
			links = append(links, profile.DownloadURL)
		}
	}
	return links, nil
}

func buildWGShareLink(item ConfigLinkUser, remark string, address string, inbound ResolvedInbound, host Host) (string, error) {
	material, err := buildWGProfileMaterialForProtocol(item, remark, address, inbound, host, false, "wireguard")
	if err != nil {
		return "", err
	}
	return material.Link, nil
}

func buildWGProfileMaterial(item ConfigLinkUser, remark string, address string, inbound ResolvedInbound, host Host, includeBody bool) (wgProfileMaterial, error) {
	return buildWGProfileMaterialForProtocol(item, remark, address, inbound, host, includeBody, "wireguard")
}

func buildWGProfileMaterialForProtocol(item ConfigLinkUser, remark string, address string, inbound ResolvedInbound, host Host, includeBody bool, protocol string) (wgProfileMaterial, error) {
	pair, err := WGKeyPairFromCredentialKey(item.CredentialKey)
	if err != nil {
		return wgProfileMaterial{}, err
	}
	settings := normalizeWGProfileSettings(mapValue(inbound["settings"]))
	settings["dns_servers"] = wgHostDNSServers(host)
	port := jsonvalue.Int(inbound["port"])
	if port < 1 || port > 65535 {
		return wgProfileMaterial{}, fmt.Errorf("WireGuard port is required")
	}
	serverPublicKey, err := wgServerPublicKey(settings)
	if err != nil {
		return wgProfileMaterial{}, err
	}
	clientAddress := item.WireGuardAddresses[jsonvalue.String(inbound["tag"])]
	if clientAddress == "" {
		clientAddress = WGIPv4AddressForUser(item.ID, jsonvalue.String(settings["address_pool"]), jsonvalue.String(settings["server_address"]))
	}
	clientAddress += "/32"
	endpoint := formatWGEndpoint(address, portString(inbound["port"]))
	if endpoint == "" {
		return wgProfileMaterial{}, fmt.Errorf("WireGuard endpoint is required")
	}

	material := wgProfileMaterial{
		Link:            buildWGURI(remark, address, portString(inbound["port"]), pair.PrivateKey, clientAddress, serverPublicKey, settings),
		ClientAddress:   clientAddress,
		ClientPublicKey: pair.PublicKey,
		ServerPublicKey: serverPublicKey,
		Port:            port,
	}
	if includeBody {
		material.Body = buildWGConfigBody(pair.PrivateKey, clientAddress, serverPublicKey, endpoint, settings)
		if protocol == "amneziawg" {
			material.Body = buildAWGConfigBody(pair.PrivateKey, clientAddress, serverPublicKey, endpoint, settings)
		}
	}
	if protocol == "amneziawg" {
		material.Link = ""
	}
	return material, nil
}

func wgHostDNSServers(host Host) []string {
	primary := strings.TrimSpace(host.DNSPrimary)
	if primary == "" {
		primary = "1.1.1.1"
	}
	secondary := strings.TrimSpace(host.DNSSecondary)
	if secondary == "" {
		secondary = "8.8.8.8"
	}
	if primary == secondary {
		return []string{primary}
	}
	return []string{primary, secondary}
}

func normalizeWGProfileSettings(settings map[string]any) map[string]any {
	out := make(map[string]any, len(settings))
	for key, value := range settings {
		out[key] = value
	}
	pool := strings.TrimSpace(jsonvalue.FirstNonEmpty(out["address_pool"], out["ipv4_pool_cidr"], out["ipv4PoolCidr"]))
	if pool == "" {
		pool = defaultWGProfilePoolCIDR
	}
	out["address_pool"] = pool
	out["ipv4_pool_cidr"] = pool
	delete(out, "dns_servers")
	delete(out, "dnsServers")
	out["allowed_ips"] = stringList(jsonvalue.FirstNonEmptyAny(out["allowed_ips"], out["allowedIPs"]))
	if len(stringList(out["allowed_ips"])) == 0 {
		out["allowed_ips"] = []string{"0.0.0.0/0"}
	}
	if _, ok := out["persistent_keepalive"]; !ok {
		out["persistent_keepalive"] = 25
	}
	if publicKey := strings.TrimSpace(jsonvalue.FirstNonEmpty(out["public_key"], out["publicKey"])); publicKey != "" {
		out["public_key"] = publicKey
	}
	return out
}

func buildWGConfigBody(privateKey string, clientAddress string, serverPublicKey string, endpoint string, settings map[string]any) string {
	var b strings.Builder
	writeWGLine(&b, "[Interface]")
	writeWGLine(&b, "PrivateKey = "+privateKey)
	writeWGLine(&b, "Address = "+clientAddress)
	if dns := stringList(settings["dns_servers"]); len(dns) > 0 {
		writeWGLine(&b, "DNS = "+strings.Join(dns, ", "))
	}
	if mtu := jsonvalue.Int(settings["mtu"]); mtu > 0 {
		writeWGLine(&b, "MTU = "+fmt.Sprint(mtu))
	}
	writeWGLine(&b, "")
	writeWGLine(&b, "[Peer]")
	writeWGLine(&b, "PublicKey = "+serverPublicKey)
	if psk := wgPresharedKey(settings); psk != "" {
		writeWGLine(&b, "PresharedKey = "+psk)
	}
	writeWGLine(&b, "Endpoint = "+endpoint)
	writeWGLine(&b, "AllowedIPs = "+strings.Join(stringList(settings["allowed_ips"]), ", "))
	if keepalive := jsonvalue.Int(settings["persistent_keepalive"]); keepalive > 0 {
		writeWGLine(&b, "PersistentKeepalive = "+fmt.Sprint(keepalive))
	}
	return b.String()
}

func buildAWGConfigBody(privateKey string, clientAddress string, serverPublicKey string, endpoint string, settings map[string]any) string {
	var b strings.Builder
	writeWGLine(&b, "[Interface]")
	writeWGLine(&b, "PrivateKey = "+privateKey)
	writeWGLine(&b, "Address = "+clientAddress)
	if dns := stringList(settings["dns_servers"]); len(dns) > 0 {
		writeWGLine(&b, "DNS = "+strings.Join(dns, ", "))
	}
	if mtu := jsonvalue.Int(settings["mtu"]); mtu > 0 {
		writeWGLine(&b, "MTU = "+fmt.Sprint(mtu))
	}
	for _, line := range awgObfuscationLines(settings) {
		writeWGLine(&b, line)
	}
	writeWGLine(&b, "")
	writeWGLine(&b, "[Peer]")
	writeWGLine(&b, "PublicKey = "+serverPublicKey)
	if psk := wgPresharedKey(settings); psk != "" {
		writeWGLine(&b, "PresharedKey = "+psk)
	}
	writeWGLine(&b, "Endpoint = "+endpoint)
	writeWGLine(&b, "AllowedIPs = "+strings.Join(stringList(settings["allowed_ips"]), ", "))
	if keepalive := jsonvalue.Int(settings["persistent_keepalive"]); keepalive > 0 {
		writeWGLine(&b, "PersistentKeepalive = "+fmt.Sprint(keepalive))
	}
	return b.String()
}

func awgObfuscationLines(settings map[string]any) []string {
	text := func(key string) string {
		return strings.TrimSpace(strings.NewReplacer("\r", "", "\n", "").Replace(jsonvalue.String(settings[key])))
	}
	lines := []string{}
	for _, item := range []struct{ name, key string }{{"Jc", "jc"}, {"Jmin", "jmin"}, {"Jmax", "jmax"}, {"S1", "s1"}, {"S2", "s2"}} {
		lines = append(lines, item.name+" = "+fmt.Sprint(jsonvalue.Int(settings[item.key])))
	}
	for _, item := range []struct{ name, key string }{{"S3", "s3"}, {"S4", "s4"}} {
		if value := text(item.key); value != "" {
			lines = append(lines, item.name+" = "+value)
		}
	}
	for _, item := range []struct{ name, key string }{{"H1", "h1"}, {"H2", "h2"}, {"H3", "h3"}, {"H4", "h4"}} {
		value := text(item.key)
		if !strings.Contains(value, "-") {
			value = fmt.Sprint(jsonvalue.Int(settings[item.key]))
		}
		lines = append(lines, item.name+" = "+value)
	}
	for _, item := range []struct{ name, key string }{
		{"I1", "i1"}, {"I2", "i2"}, {"I3", "i3"}, {"I4", "i4"}, {"I5", "i5"},
		{"HeaderProtectionKey", "header_protection_key"}, {"ContentPaddingAddition", "content_padding_addition"},
		{"RekeyAfterTime", "rekey_after_time"}, {"RekeyTimeout", "rekey_timeout"}, {"RejectAfterTime", "reject_after_time"},
		{"KeepaliveTimeout", "keepalive_timeout"}, {"MaxHandshakeAttempts", "max_handshake_attempts"},
	} {
		if value := text(item.key); value != "" {
			lines = append(lines, item.name+" = "+value)
		}
	}
	for _, item := range []struct{ name, key string }{{"RandomTrailers", "random_trailers"}, {"DisableCookies", "disable_cookies"}} {
		if enabled, _ := settings[item.key].(bool); enabled {
			lines = append(lines, item.name+" = on")
		}
	}
	return lines
}

func buildWGURI(remark string, address string, port string, privateKey string, clientAddress string, serverPublicKey string, settings map[string]any) string {
	values := url.Values{}
	values.Set("address", clientAddress)
	values.Set("publickey", serverPublicKey)
	if reserved := wgReservedBytes(settings); reserved != "" {
		values.Set("reserved", reserved)
	}
	if allowed := stringList(settings["allowed_ips"]); len(allowed) > 0 {
		values.Set("allowedips", strings.Join(allowed, ","))
	}
	if dns := stringList(settings["dns_servers"]); len(dns) > 0 {
		values.Set("dns", strings.Join(dns, ","))
	}
	if psk := wgPresharedKey(settings); psk != "" {
		values.Set("presharedkey", psk)
	}
	if mtu := jsonvalue.Int(settings["mtu"]); mtu > 0 {
		values.Set("mtu", fmt.Sprint(mtu))
	}
	if keepalive := jsonvalue.Int(settings["persistent_keepalive"]); keepalive > 0 {
		values.Set("keepalive", fmt.Sprint(keepalive))
	}
	u := url.URL{
		Scheme:   "wireguard",
		User:     url.User(privateKey),
		Host:     formatWGEndpoint(address, port),
		RawQuery: values.Encode(),
		Fragment: remark,
	}
	return u.String()
}

func wgReservedBytes(settings map[string]any) string {
	for _, key := range []string{"reserved", "reserved_bytes", "reservedBytes"} {
		if reserved, ok := settings[key].(string); ok && strings.TrimSpace(reserved) != "" {
			return strings.TrimSpace(reserved)
		}
		if parts := stringList(settings[key]); len(parts) > 0 {
			return strings.Join(parts, ",")
		}
	}
	return ""
}

func wgServerPublicKey(settings map[string]any) (string, error) {
	if publicKey := strings.TrimSpace(jsonvalue.String(settings["public_key"])); publicKey != "" {
		return publicKey, nil
	}
	privateText := strings.TrimSpace(jsonvalue.FirstNonEmpty(settings["private_key"], settings["privateKey"]))
	privateKey, err := base64.StdEncoding.DecodeString(privateText)
	if err != nil || len(privateKey) != 32 {
		return "", fmt.Errorf("WireGuard private_key must be a 32-byte base64 key")
	}
	publicKey, err := curve25519.X25519(privateKey, curve25519.Basepoint)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(publicKey), nil
}

func writeWGLine(b *strings.Builder, line string) {
	b.WriteString(line)
	b.WriteByte('\n')
}

func formatWGEndpoint(address string, port string) string {
	host := strings.TrimSpace(address)
	port = strings.TrimSpace(port)
	if host == "" || port == "" {
		return ""
	}
	if strings.HasPrefix(host, "[") && strings.Contains(host, "]") {
		host = strings.TrimPrefix(host, "[")
		host = strings.TrimSuffix(host, "]")
	}
	return net.JoinHostPort(host, port)
}

func wgProfileDownloadURL(baseURL *url.URL, basePath string, hostTag string, protocol string) string {
	next := *baseURL
	next.RawQuery = ""
	next.Fragment = ""
	segment := "wg"
	if protocol == "amneziawg" {
		segment = "awg"
	}
	next.Path = basePath + "/" + segment + "/" + url.PathEscape(hostTag) + ".conf"
	return next.String()
}

func WGHostTag(host Host, remark string, address string) string {
	return WGSafePathComponent(jsonvalue.FirstNonEmpty(host.Remark, remark, host.Address, address, host.InboundTag, "wireguard"))
}

func WGHostTagMatches(host Host, remark string, address string, generated string, requested string) bool {
	requested = WGSafePathComponent(strings.TrimSuffix(strings.TrimSpace(requested), ".conf"))
	if requested == "" {
		return true
	}
	candidates := []string{
		generated,
		host.Remark,
		remark,
		host.Address,
		address,
		host.InboundTag,
	}
	if host.ID > 0 {
		for _, candidate := range append([]string{}, candidates...) {
			safe := WGSafePathComponent(candidate)
			if safe != "" {
				candidates = append(candidates, fmt.Sprintf("%s-%d", safe, host.ID))
			}
		}
	}
	for _, candidate := range candidates {
		if WGSafePathComponent(candidate) == requested {
			return true
		}
	}
	return false
}

func WGProfileFilename(_ string, hostTag string) string {
	return wgAndroidTunnelName(hostTag) + ".conf"
}

func wgAndroidTunnelName(value string) string {
	var b strings.Builder
	for _, r := range strings.TrimSpace(value) {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' {
			b.WriteRune(r)
		}
	}
	name := b.String()
	if name == "" {
		name = "wireguard"
	}
	if len(name) <= wgAndroidTunnelNameMaxLength {
		return name
	}
	digest := sha256.Sum256([]byte(value))
	suffix := fmt.Sprintf("%x", digest[:2])
	return name[:wgAndroidTunnelNameMaxLength-len(suffix)] + suffix
}

func WGSafePathComponent(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return "wireguard"
	}
	var b strings.Builder
	lastDash := false
	for _, r := range value {
		ok := (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '.' || r == '_' || r == '~'
		if ok {
			b.WriteRune(r)
			lastDash = false
			continue
		}
		if !lastDash {
			b.WriteByte('-')
			lastDash = true
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		return "wireguard"
	}
	return out
}

func wgPresharedKey(settings map[string]any) string {
	return strings.TrimSpace(jsonvalue.FirstNonEmpty(settings["pre_shared_key"], settings["preshared_key"], settings["presharedKey"]))
}
