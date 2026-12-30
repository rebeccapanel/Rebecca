package user

import (
	"crypto/mlkem"
	"encoding/base64"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/rebeccapanel/rebecca/internal/app/jsonvalue"
	"github.com/rebeccapanel/rebecca/internal/app/xrayconfig"
)

// ResolveHostInbound uses the subscription projection for a config read in
// the same transaction as the host edit. Raw server settings stay internal.
func ResolveHostInbound(raw map[string]any) (ResolvedInbound, error) {
	return resolveInbound(raw)
}

func hostAllowsPlaintext(inbound ResolvedInbound) bool {
	if inbound["tls"] == "reality" {
		return false
	}
	switch normalizeProxyProtocol(jsonvalue.String(inbound["protocol"])) {
	case "vless":
		return normalizeFlowForServer(jsonvalue.String(inbound["flow"])) == "" || vlessClientEncryptionConfigured(inbound)
	case "vmess", "trojan", "shadowsocks":
		return true
	}
	return false
}

// Host overrides belong to the client endpoint. The listener and other hosts
// share the original inbound, including its nested Shadowsocks settings.
func withHostEncryption(inbound ResolvedInbound, host Host) (ResolvedInbound, error) {
	value, _ := host.ClientSettings["clientEncryption"].(string)
	value = nonDefaultHostText(value)
	if value == "" {
		return inbound, nil
	}
	switch normalizeProxyProtocol(jsonvalue.String(inbound["protocol"])) {
	case "vless":
		if value == jsonvalue.String(inbound["encryption"]) {
			return inbound, nil
		}
		if !validHostVLESSEncryption(value) {
			return inbound, fmt.Errorf("expected a VLESS client encryption value with 0rtt or 1rtt and public keys")
		}
		effective := copyInbound(inbound)
		effective["encryption"] = value
		return effective, nil
	case "shadowsocks":
		settings := mapValue(inbound["settings"])
		method := jsonvalue.String(settings["method"])
		if value == method {
			return inbound, nil
		}
		if strings.HasPrefix(method, "2022-") || strings.HasPrefix(value, "2022-") {
			return inbound, fmt.Errorf("Shadowsocks 2022 requires the inbound method and matching server key")
		}
		switch value {
		case "aes-128-gcm", "aes-256-gcm", "chacha20-poly1305", "chacha20-ietf-poly1305", "xchacha20-poly1305", "xchacha20-ietf-poly1305":
		default:
			return inbound, fmt.Errorf("unsupported Shadowsocks client method")
		}
		effective := copyInbound(inbound)
		overrides := make(map[string]any, len(settings))
		maps.Copy(overrides, settings)
		overrides["method"] = value
		effective["settings"] = overrides
		return effective, nil
	}
	return inbound, fmt.Errorf("client_settings.clientEncryption requires VLESS or Shadowsocks")
}

// Match Xray's outbound syntax. Server decryption values use a lifetime
// instead of an RTT selector and must never be copied into a client profile.
func validHostVLESSEncryption(value string) bool {
	parts := strings.Split(value, ".")
	if len(parts) < 4 || parts[0] != "mlkem768x25519plus" ||
		!slices.Contains([]string{"native", "xorpub", "random"}, parts[1]) ||
		(parts[2] != "0rtt" && parts[2] != "1rtt") {
		return false
	}
	hasKey := false
	for _, part := range parts[3:] {
		if !hasKey && len(part) < 20 {
			continue // Optional client padding precedes the public keys.
		}
		key, err := base64.RawURLEncoding.DecodeString(part)
		if err != nil || len(key) != 32 && len(key) != mlkem.EncapsulationKeySize768 {
			return false
		}
		hasKey = true
	}
	return hasKey
}

// ValidateHostForInbound complements the client JSON schema with the constraints
// of the listener. Registered tags without a stored config have no such context.
func ValidateHostForInbound(inbound ResolvedInbound, host Host) error {
	settings := host.ClientSettings
	if err := ValidateHostClientSettings(settings); err != nil {
		return err
	}
	// Validate legacy writes against the original listener, never against a
	// per-host override. Existing stored values are handled by the API.
	encryption := nonDefaultHostText(host.HostEncryption)
	protocol := normalizeProxyProtocol(jsonvalue.String(inbound["protocol"]))
	if settings["vlessRoutes"] != nil && protocol != "vless" {
		return fmt.Errorf("client_settings.vlessRoutes requires VLESS")
	}
	if encryption != "" {
		switch protocol {
		case "vless":
			if encryption != jsonvalue.String(inbound["encryption"]) {
				return fmt.Errorf("use client_settings.clientEncryption to override VLESS encryption")
			}
		case "shadowsocks":
			if encryption != jsonvalue.String(mapValue(inbound["settings"])["method"]) {
				return fmt.Errorf("use client_settings.clientEncryption to override the Shadowsocks method")
			}
		}
	}
	inbound, err := withHostEncryption(inbound, host)
	if err != nil {
		return err
	}
	if normalizedHostSecurity(host.Security) == "none" {
		if !hostAllowsPlaintext(inbound) {
			return fmt.Errorf("this inbound does not allow disabling transport security")
		}
		if protocol == "trojan" || protocol == "vless" && !vlessClientEncryptionConfigured(inbound) {
			for _, address := range normalizeHostOptionList(append([]string{host.Address}, host.AddressOptions...)) {
				if !xrayconfig.AllowsPlaintextDestination(address) {
					return fmt.Errorf("Xray requires TLS for public %s destinations without other encryption", protocol)
				}
			}
		}
	}
	switch protocol {
	case "vless", "vmess", "shadowsocks", "trojan", "hysteria", "masque":
	default:
		return nil
	}
	network := normalizeNetwork(jsonvalue.String(inbound["network"]))
	group, _ := hostClientTransport(nil, network)
	security := jsonvalue.FirstNonEmpty(normalizedHostSecurity(host.Security), inbound["tls"], "none")
	if security != "none" && security != "tls" && security != "reality" {
		return fmt.Errorf("invalid host security")
	}
	if (security == "reality") != (inbound["tls"] == "reality") {
		return fmt.Errorf("REALITY security must match the inbound")
	}
	if protocol == "hysteria" || protocol == "masque" {
		if network != protocol || security != "tls" {
			return fmt.Errorf("%s requires its own transport and TLS", protocol)
		}
	}
	for _, key := range []string{"tcpSettings", "wsSettings", "httpupgradeSettings", "grpcSettings", "kcpSettings", "xhttpSettings", "masqueSettings"} {
		if _, ok := settings[key]; ok && key != group {
			return fmt.Errorf("client_settings.%s cannot be used with %s", key, network)
		}
	}
	if settings["tlsSettings"] != nil && security != "tls" || settings["realitySettings"] != nil && security != "reality" {
		return fmt.Errorf("client security settings must match %s", security)
	}
	if settings["remoteDNS"] != nil && protocol != "masque" {
		return fmt.Errorf("remoteDNS requires MASQUE")
	}
	if settings["vmessSecurity"] != nil && protocol != "vmess" {
		return fmt.Errorf("vmessSecurity requires VMess")
	}
	if host.MuxEnable && (protocol == "trojan" || protocol == "hysteria" || protocol == "masque") {
		return fmt.Errorf("multiplexing is not supported on %s", protocol)
	}
	if settings["mux"] != nil && protocol != "vmess" && protocol != "vless" {
		return fmt.Errorf("client_settings.mux requires VMess or VLESS")
	}
	vision := protocol == "vless" && normalizeFlowForServer(jsonvalue.String(inbound["flow"])) != ""
	if settings["visionUDP443"] != nil && !vision {
		return fmt.Errorf("visionUDP443 requires Vision on the inbound")
	}
	if mux := mapValue(settings["mux"]); vision && (jsonvalue.Int(mux["maxInnerConns"]) > 0 || jsonvalue.Int(mux["concurrency"]) > 0) {
		return fmt.Errorf("Vision only supports UDP multiplexing")
	}
	switch protocol {
	case "vless":
		if jsonvalue.Bool(inbound["encrypted"]) && !vlessClientEncryptionConfigured(inbound) {
			return fmt.Errorf("VLESS requires the corresponding client encryption on the inbound")
		}
	case "shadowsocks": // Already checked by withHostEncryption.
	case "vmess":
		if !validHostClientField("vmess-security", encryption) {
			return fmt.Errorf("unsupported VMess security")
		}
	default:
		if encryption != "" {
			return fmt.Errorf("host_encryption cannot be used with %s", protocol)
		}
	}
	if security == "reality" {
		if group != "tcpSettings" && group != "grpcSettings" && group != "xhttpSettings" {
			return fmt.Errorf("REALITY requires RAW, gRPC or XHTTP")
		}
		if fp := strings.ToLower(host.Fingerprint); fp == "unsafe" || fp == "hellogolang" {
			return fmt.Errorf("unsupported REALITY fingerprint")
		}
		names := stringList(inbound["sni"])
		for _, name := range normalizeHostOptionList(append([]string{hostOverrideList(host.SNI, "")}, host.SNIOptions...)) {
			if !slices.Contains(names, name) {
				return fmt.Errorf("REALITY serverName must be listed on the inbound")
			}
		}
		if id, ok := mapValue(settings["realitySettings"])["shortId"].(string); ok && !slices.Contains(shortIDsForHost(inbound), id) {
			return fmt.Errorf("REALITY shortId must be listed on the inbound")
		}
		if nonDefaultHostText(host.ALPN) != "" || host.PinnedPeerCertSHA256 != "" || host.VerifyPeerCertByName != "" || host.AllowInsecure != nil && *host.AllowInsecure {
			return fmt.Errorf("TLS verification and ALPN cannot override REALITY")
		}
	}
	if tls := mapValue(settings["tlsSettings"]); tls["echSockopt"] != nil && !strings.Contains(jsonvalue.FirstNonEmpty(tls["echConfigList"], inbound["echConfigList"], inbound["ech"]), "://") {
		return fmt.Errorf("echSockopt requires a DNS resolver for ECH")
	}
	if host.AllowInsecure != nil && *host.AllowInsecure && jsonvalue.FirstNonEmpty(host.PinnedPeerCertSHA256, host.VerifyPeerCertByName, inbound["pinSHA256"], inbound["vcn"]) == "" {
		return fmt.Errorf("allowInsecure is removed in Xray, configure certificate pins or verifyPeerCertByName")
	}
	transport := mapValue(settings[group])
	path := hostOverrideList(host.Path, "")
	switch group {
	case "grpcSettings":
		if path != "" {
			return fmt.Errorf("the gRPC serviceName is inherited from the inbound")
		}
	case "tcpSettings":
		if len(transport) > 0 && !strings.EqualFold(jsonvalue.String(inbound["header_type"]), "http") {
			return fmt.Errorf("tcpSettings.request requires the inbound HTTP header")
		}
		request := mapValue(mapValue(transport["header"])["request"])
		if path != "" && len(stringList(request["path"])) > 0 {
			return fmt.Errorf("RAW request paths and a separate path cannot be set together")
		}
	case "kcpSettings":
		if path != "" || hostOverrideList(host.Host, "") != "" || len(host.HostOptions) > 0 {
			return fmt.Errorf("mKCP seed and header are inherited from the inbound")
		}
		mtu := jsonvalue.Int(firstNonEmptyValue(transport["mtu"], inbound["mtu"], 1350))
		window := jsonvalue.Int(firstNonEmptyValue(transport["maxSendingWindow"], 2<<20))
		if window < mtu {
			return fmt.Errorf("kcpSettings.maxSendingWindow must be at least the effective mtu")
		}
	case "xhttpSettings":
		if err := validateHostXHTTPInbound(inbound, transport, security); err != nil {
			return err
		}
	}
	if (group == "xhttpSettings" || group == "masqueSettings") && transport["xmux"] != nil {
		xmux := mergeSingBoxObjects(mapValue(inbound["xmux"]), mapValue(transport["xmux"]))
		if err := (hostSettingsValidator{}).group("xmux", group+".xmux", xmux, false); err != nil {
			return err
		}
	}
	return ValidateHostFinalMaskForInbound(inbound, host)
}

func shortIDsForHost(inbound ResolvedInbound) []string {
	ids := xrayconfig.RealityShortIDs(map[string]any{"shortIds": inbound["sids"]})
	if len(ids) == 0 {
		ids = xrayconfig.RealityShortIDs(inbound)
	}
	return ids
}

func validateHostXHTTPInbound(inbound ResolvedInbound, host map[string]any, security string) error {
	server := jsonvalue.FirstNonEmpty(inbound["mode"], "auto")
	mode := jsonvalue.FirstNonEmpty(host["mode"], server)
	download := len(mapValue(host["downloadSettings"])) > 0 || len(mapValue(inbound["downloadSettings"])) > 0
	effective := mode
	if mode == "auto" {
		effective = "packet-up"
		if security == "reality" {
			effective = "stream-one"
			if download {
				effective = "stream-up"
			}
		}
	}
	if server != "auto" && server != effective && !(server == "stream-up" && effective == "stream-one") {
		return fmt.Errorf("XHTTP %s cannot be used with inbound mode %s", effective, server)
	}
	if download && effective == "stream-one" {
		return fmt.Errorf("XHTTP downloadSettings cannot be used with stream-one")
	}
	if strings.EqualFold(jsonvalue.FirstNonEmpty(host["uplinkHTTPMethod"], inbound["uplinkHTTPMethod"]), "GET") && mode != "packet-up" {
		return fmt.Errorf("XHTTP GET requires explicit packet-up mode")
	}
	if placement := jsonvalue.String(inbound["uplinkDataPlacement"]); (placement == "header" || placement == "cookie") && mode != "packet-up" {
		return fmt.Errorf("XHTTP %s upload requires packet-up mode", placement)
	}
	if value, ok := host["xPaddingBytes"]; ok {
		lo, hi, _ := hostClientRange(value)
		if hi == 0 {
			lo, hi = 100, 1000
		}
		min, max, _ := hostClientRange(inbound["xPaddingBytes"])
		if max == 0 {
			min, max = 100, 1000
		}
		if lo < min || hi > max {
			return fmt.Errorf("xPaddingBytes must be within the inbound range %d-%d", min, max)
		}
	}
	if value, ok := host["scMaxEachPostBytes"]; ok && effective == "packet-up" {
		_, size, _ := hostClientRange(value)
		if size == 0 {
			size = 1000000
		}
		_, limit, _ := hostClientRange(inbound["scMaxEachPostBytes"])
		if limit == 0 {
			limit = 1000000
		}
		if size > limit {
			return fmt.Errorf("scMaxEachPostBytes exceeds the inbound limit of %d", limit)
		}
	}
	return nil
}
