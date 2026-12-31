package user

import (
	"crypto/tls"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"net/netip"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/rebeccapanel/rebecca/internal/app/jsonvalue"
	"golang.org/x/net/http/httpguts"
)

// The root and each nested object have separate allowlists. In particular,
// transport, credentials, server keys and listener settings cannot be supplied
// through a generic nested map such as extra or downloadSettings.
var hostClientSettingFields = map[string]map[string]string{
	"client_settings": {
		"vlessRoutes":      "vlessRoutes",
		"clientEncryption": "client-encryption", "vmessSecurity": "vmess-security", "visionUDP443": "bool", "targetStrategy": "domain-strategy",
		"remoteDNS": "ips", "tlsSettings": "tlsSettings", "realitySettings": "realitySettings",
		"sockopt": "sockopt", "mux": "mux", "tcpSettings": "tcpSettings", "wsSettings": "wsSettings",
		"httpupgradeSettings": "httpupgradeSettings", "grpcSettings": "grpcSettings", "kcpSettings": "kcpSettings",
		"xhttpSettings": "xhttpSettings", "masqueSettings": "masqueSettings",
	},
	"tlsSettings": {
		"echConfigList": "ech", "cipherSuites": "cipher-suites",
		"minVersion": "tls-version", "maxVersion": "tls-version",
		"curvePreferences": "curves", "enableSessionResumption": "bool",
		"disableSystemRoot": "bool", "useSystemCA": "bool", "echSockopt": "sockopt",
	},
	"realitySettings": {"shortId": "short-id", "spiderX": "spider"},
	"sockopt": {
		"tcpFastOpen": "fast-open", "tcpMptcp": "bool", "tcpKeepAliveIdle": "signed",
		"tcpKeepAliveInterval": "signed", "tcpUserTimeout": "integer",
		"tcpCongestion": "string", "domainStrategy": "domain-strategy",
		"tcpMaxSeg": "nonnegative", "tcpWindowClamp": "nonnegative",
		"happyEyeballs": "happyEyeballs", "penetrate": "bool", "addressPortStrategy": "address-port-strategy",
	},
	"happyEyeballs": {
		"prioritizeIPv6": "bool", "tryDelayMs": "nonnegative", "interleave": "positive", "maxConcurrentTry": "positive",
	},
	"wsSettings":          {"heartbeatPeriod": "uint32", "headers": "headers", "ed": "uint32"},
	"httpupgradeSettings": {"headers": "headers", "ed": "uint32"},
	"grpcSettings": {
		"idle_timeout": "integer", "health_check_timeout": "integer",
		"permit_without_stream": "bool", "initial_windows_size": "integer",
		"user_agent": "string", "multiMode": "bool",
	},
	"kcpSettings": {
		"uplinkCapacity": "uint32", "downlinkCapacity": "uint32", "mtu": "mtu", "tti": "tti",
		"cwndMultiplier": "positive", "maxSendingWindow": "positive",
	},
	"xhttpSettings": {
		"mode": "xhttp-mode", "headers": "headers", "scMaxEachPostBytes": "positive-range",
		"xPaddingBytes": "positive-range", "scMinPostsIntervalMs": "range", "xmux": "xmux",
		"noGRPCHeader": "bool", "uplinkChunkSize": "range", "uplinkHTTPMethod": "method",
		"sessionIDTable": "string", "sessionIDLength": "range", "h2Params": "h2Params",
		"downloadSettings": "downloadSettings",
	},
	"masqueSettings": {"headers": "masque-headers", "xmux": "xmux"},
	"xmux": {
		"maxConcurrency": "range", "maxConnections": "range", "cMaxReuseTimes": "range",
		"hMaxRequestTimes": "range", "hMaxReusableSecs": "range", "hKeepAlivePeriod": "integer",
	},
	"mux": {
		"concurrency": "mux-concurrency", "xudpConcurrency": "mux-concurrency", "xudpProxyUDP443": "udp443",
		"maxInnerConns": "mux-count", "xudpMaxInnerConns": "mux-count",
		"maxReuseTimes": "nonnegative", "xudpMaxReuseTimes": "nonnegative",
	},
	"tcpSettings":    {"header": "request-header"},
	"request-header": {"request": "request"},
	"request":        {"method": "method", "version": "http-version", "headers": "multi-headers", "path": "paths"},
	"downloadSettings": {
		"address": "address", "port": "port", "network": "xhttp-network", "method": "xhttp-network",
		"security": "download-security", "tlsSettings": "tlsSettings", "realitySettings": "realitySettings",
		"sockopt": "sockopt", "xhttpSettings": "xhttpSettings", "splithttpSettings": "xhttpSettings",
	},
}

func ValidateHostClientSettings(settings map[string]any) error {
	return hostSettingsValidator{}.validate(settings)
}

// Adapt only previously accepted XHTTP values that current Core rejects.
// Do this before generating both share links and subscription metadata. Never
// change the stored host or relax the schema for new writes.
func storedHostClientSettings(settings map[string]any) map[string]any {
	xhttp, ok := settings["xhttpSettings"].(map[string]any)
	if !ok {
		return settings
	}
	low, high, valid := hostClientRange(xhttp["scMaxEachPostBytes"])
	fixRange := valid && low == 0 && high > 0
	xmux := mapValue(xhttp["xmux"])
	_, connections, validConnections := hostClientRange(xmux["maxConnections"])
	_, concurrency, validConcurrency := hostClientRange(xmux["maxConcurrency"])
	fixLimits := validConnections && validConcurrency && connections > 0 && concurrency > 0
	if !fixRange && !fixLimits {
		return settings
	}
	result := maps.Clone(settings)
	xhttp = maps.Clone(xhttp)
	result["xhttpSettings"] = xhttp
	if fixRange {
		xhttp["scMaxEachPostBytes"] = fmt.Sprintf("1-%d", high)
	}
	if fixLimits {
		// Preserve the connection cap and let Core choose stream concurrency.
		xmux = maps.Clone(xmux)
		delete(xmux, "maxConcurrency")
		xhttp["xmux"] = xmux
	}
	return result
}

// Existing profiles can contain legacy TLS selections accepted when they were
// saved. Keep their representation when exporting. New writes and nested
// download endpoints always use the current schema.
type hostSettingsValidator struct{ stored bool }

func (v hostSettingsValidator) validate(settings map[string]any) error {
	encoded, err := json.Marshal(settings)
	if err != nil || len(encoded) > 64<<10 {
		return fmt.Errorf("host client_settings must be a JSON object of at most 64 KiB")
	}
	return v.group("client_settings", "client_settings", settings, false)
}

func (v hostSettingsValidator) group(group, path string, value any, download bool) error {
	object, ok := value.(map[string]any)
	if !ok {
		return fmt.Errorf("%s must be an object", path)
	}
	for key, value := range object {
		kind := hostClientSettingFields[group][key]
		if download {
			if extra := hostDownloadFields[group][key]; extra != "" {
				kind = extra
			}
			if kind == "downloadSettings" {
				kind = ""
			}
		}
		field := path + "." + key
		switch {
		case kind == "":
			return fmt.Errorf("%s is not a supported client-only setting", field)
		case kind == "vlessRoutes":
			if value == nil {
				return fmt.Errorf("%s must be an array", field)
			}
			if _, err := parseVLESSRoutes(value); err != nil {
				return err
			}
		case kind == "h2Params":
			if err := validateHostH2Params(value, field); err != nil {
				return err
			}
		case hostClientSettingFields[kind] != nil:
			if err := v.group(kind, field, value, download || kind == "downloadSettings"); err != nil {
				return err
			}
		case v.stored && !download && group == "tlsSettings" && legacyHostTLSValue(kind, value):
			continue
		case !validHostClientField(kind, value):
			return fmt.Errorf("invalid %s", field)
		}
	}
	switch group {
	case "tlsSettings":
		min, max := jsonvalue.String(object["minVersion"]), jsonvalue.String(object["maxVersion"])
		if min != "" && max != "" && min > max {
			return fmt.Errorf("%s.minVersion cannot exceed maxVersion", path)
		}
		if ech, ok := object["echConfigList"].(string); (ok || download) && object["echSockopt"] != nil && !strings.Contains(ech, "://") {
			return fmt.Errorf("%s.echSockopt requires a DNS resolver for ECH", path)
		}
	case "sockopt":
		idle, interval := jsonvalue.Int(object["tcpKeepAliveIdle"]), jsonvalue.Int(object["tcpKeepAliveInterval"])
		if (!v.stored || download) && (idle < 0 && interval > 0 || idle > 0 && interval < 0) {
			return fmt.Errorf("%s.tcpKeepAliveIdle and tcpKeepAliveInterval cannot have opposite signs", path)
		}
	case "mux":
		if object["concurrency"] != nil && object["maxInnerConns"] != nil || object["xudpConcurrency"] != nil && object["xudpMaxInnerConns"] != nil {
			return fmt.Errorf("%s cannot specify both legacy and modern names for one connection limit", path)
		}
	case "xmux":
		_, connections, _ := hostClientRange(object["maxConnections"])
		_, concurrency, _ := hostClientRange(object["maxConcurrency"])
		if connections > 0 && concurrency > 0 {
			return fmt.Errorf("%s.maxConnections and maxConcurrency cannot both be positive", path)
		}
	case "kcpSettings":
		if mtu, window := jsonvalue.Int(object["mtu"]), jsonvalue.Int(object["maxSendingWindow"]); window > 0 && window < max(mtu, 21) {
			return fmt.Errorf("%s.maxSendingWindow must be at least mtu", path)
		}
	case "request-header":
		if object["request"] == nil {
			return fmt.Errorf("%s.request is required", path)
		}
	case "xhttpSettings":
		return validateHostXHTTPGroup(object, path, download)
	case "downloadSettings":
		return validateHostDownload(object, path)
	}
	return nil
}

func legacyHostTLSValue(kind string, value any) bool {
	switch kind {
	case "ech":
		text, ok := value.(string)
		return ok && strings.Contains(text, "https+local://") && validHostECH(strings.Replace(text, "https+local://", "https://", 1))
	case "cipher-suites":
		return validHostClientField("string", value)
	case "curves":
		return validHostClientList("strings", value)
	}
	return false
}

func validHostClientField(kind string, value any) bool {
	text, isText := value.(string)
	switch kind {
	case "string":
		return isText && httpguts.ValidHeaderFieldValue(text)
	case "bool":
		_, ok := value.(bool)
		return ok
	case "fast-open":
		_, ok := value.(bool)
		return ok || hostClientInteger(value, math.MinInt32, math.MaxInt32)
	case "signed":
		return hostClientInteger(value, math.MinInt32, math.MaxInt32)
	case "integer":
		return hostClientInteger(value, -1, math.MaxInt32)
	case "mux-concurrency":
		return hostClientInteger(value, -1, math.MaxInt16)
	case "mux-count":
		return hostClientInteger(value, 0, math.MaxInt16)
	case "nonnegative":
		return hostClientInteger(value, 0, math.MaxInt32)
	case "uint32":
		return hostClientInteger(value, 0, math.MaxUint32)
	case "positive":
		return hostClientInteger(value, 1, math.MaxUint32)
	case "mtu":
		return hostClientInteger(value, 21, math.MaxUint32)
	case "tti":
		return hostClientInteger(value, 10, 1000)
	case "port":
		return hostClientInteger(value, 1, math.MaxUint16)
	case "range", "positive-range":
		low, high, valid := hostClientRange(value)
		return valid && (kind != "positive-range" || high == 0 || low > 0)
	case "tls-version":
		return hostClientEnum(value, "", "1.0", "1.1", "1.2", "1.3")
	case "client-encryption":
		return isText && len(text) <= 8192 && !strings.ContainsAny(text, " &?#") && httpguts.ValidHeaderFieldValue(text) && !strings.Contains(text, "\t")
	case "vmess-security":
		// Older stored selections still need to round-trip.
		return hostClientEnum(value, "", "auto", "aes-128-gcm", "chacha20-poly1305", "none", "zero")
	case "domain-strategy":
		return isText && hostClientEnum(strings.ToLower(text), "asis", "useip", "useipv4", "useipv6", "useipv4v6", "useipv6v4", "forceip", "forceipv4", "forceipv6", "forceipv4v6", "forceipv6v4")
	case "address-port-strategy":
		return isText && hostClientEnum(strings.ToLower(text), "none", "srvportonly", "srvaddressonly", "srvportandaddress", "txtportonly", "txtaddressonly", "txtportandaddress")
	case "udp443":
		return hostClientEnum(value, "reject", "allow", "skip")
	case "xhttp-mode":
		return hostClientEnum(value, "auto", "stream-up", "stream-one", "packet-up")
	case "ech":
		return isText && validHostECH(text)
	case "headers", "masque-headers", "multi-headers":
		return validHostClientHeaders(value, kind)
	case "short-id":
		_, err := hex.DecodeString(text)
		return isText && len(text) <= 16 && err == nil
	case "spider":
		_, err := url.Parse(text)
		return isText && (text == "" || strings.HasPrefix(text, "/")) && err == nil
	case "method":
		return isText && httpguts.ValidHeaderFieldName(text)
	case "http-version":
		return isText && len(text) == 3 && text[1] == '.' && text[0] >= '0' && text[0] <= '9' && text[2] >= '0' && text[2] <= '9'
	case "ips", "paths", "curves", "alpn":
		return validHostClientList(kind, value)
	case "cipher-suites":
		if !isText || text == "" {
			return isText
		}
		for name := range strings.SplitSeq(text, ":") {
			if _, ok := hostCipherSuites[strings.TrimSpace(name)]; !ok {
				return false
			}
		}
		return true
	default:
		return validHostDownloadField(kind, text, isText)
	}
}

var hostCipherSuites = func() map[string]struct{} {
	names := make(map[string]struct{})
	for _, suite := range append(tls.CipherSuites(), tls.InsecureCipherSuites()...) {
		names[suite.Name] = struct{}{}
	}
	return names
}()

func validHostClientList(kind string, value any) bool {
	items, ok := value.([]any)
	if values, stringsOK := value.([]string); stringsOK {
		ok = true
		for _, v := range values {
			items = append(items, v)
		}
	}
	if !ok || (kind == "paths" && len(items) == 0) {
		return false
	}
	for _, item := range items {
		text, ok := item.(string)
		if !ok || text == "" || !httpguts.ValidHeaderFieldValue(text) {
			return false
		}
		switch kind {
		case "ips":
			if _, err := netip.ParseAddr(text); err != nil {
				return false
			}
		case "paths":
			if !strings.HasPrefix(text, "/") || strings.ContainsAny(text, " \t") {
				return false
			}
		case "curves":
			if !hostClientEnum(strings.ToLower(text), "curvep256", "curvep384", "curvep521", "x25519", "x25519mlkem768", "secp256r1mlkem768", "secp384r1mlkem1024", "mlkem1024") {
				return false
			}
		case "alpn":
			if len(text) > 255 || len(items) > 1 && strings.EqualFold(text, "fromMitm") {
				return false
			}
		}
	}
	return true
}

func hostClientInteger(value any, minimum, maximum float64) bool {
	var number float64
	switch typed := value.(type) {
	case float64:
		number = typed
	case int:
		number = float64(typed)
	case int64:
		number = float64(typed)
	default:
		return false
	}
	return number >= minimum && number <= maximum && number == math.Trunc(number)
}

// Core reads singleton ranges as JSON numbers and intervals as "N-M".
func hostClientRange(value any) (int64, int64, bool) {
	if hostClientInteger(value, 0, math.MaxInt32) {
		n := int64(jsonvalue.Int(value))
		return n, n, true
	}
	text, ok := value.(string)
	if !ok {
		return 0, 0, false
	}
	from, to, found := strings.Cut(text, "-")
	low, lowErr := strconv.ParseInt(from, 10, 32)
	high, highErr := strconv.ParseInt(to, 10, 32)
	return low, high, found && lowErr == nil && highErr == nil && low >= 0 && high >= low && text == fmt.Sprintf("%d-%d", low, high)
}

func hostClientEnum(value any, choices ...string) bool {
	text, ok := value.(string)
	return ok && slices.Contains(choices, text)
}

func validHostECH(value string) bool {
	if value == "" {
		return true // Explicitly disable an inherited ECH value.
	}
	if !strings.Contains(value, "://") {
		decoded, err := base64.StdEncoding.DecodeString(value)
		return err == nil && len(decoded) > 0
	}
	resolver := value
	if domain, suffix, found := strings.Cut(value, "+"); found {
		if domain == "" || strings.ContainsAny(domain, " \t\r\n/:@") {
			return false
		}
		resolver = suffix
	}
	parsed, err := url.Parse(resolver)
	return err == nil && parsed.Hostname() != "" && parsed.User == nil &&
		(strings.HasPrefix(resolver, "udp://") || strings.HasPrefix(resolver, "https://") || strings.HasPrefix(resolver, "h2c://"))
}

func validHostClientHeaders(value any, kind string) bool {
	headers, ok := value.(map[string]any)
	if !ok {
		return false
	}
	seen := make(map[string]bool)
	for name, raw := range headers {
		lower := strings.ToLower(name)
		if !httpguts.ValidHeaderFieldName(name) || lower == "host" || seen[lower] {
			return false // Host already has its own per-host override.
		}
		seen[lower] = true
		if kind == "masque-headers" && (lower == "capsule-protocol" || lower == "authorization") {
			return false
		}
		values := []any{raw}
		if kind == "multi-headers" {
			var ok bool
			values, ok = raw.([]any)
			if !ok || len(values) == 0 {
				return false
			}
		}
		for _, item := range values {
			text, ok := item.(string)
			if !ok || !httpguts.ValidHeaderFieldValue(text) {
				return false
			}
		}
	}
	return true
}
