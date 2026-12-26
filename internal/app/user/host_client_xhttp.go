package user

import (
	"encoding/base64"
	"fmt"
	"net/netip"
	"net/url"
	"strings"

	"github.com/rebeccapanel/rebecca/internal/app/jsonvalue"
	"github.com/rebeccapanel/rebecca/internal/app/xrayconfig"
)

// A separate download endpoint may have different routing and public TLS
// parameters. Only that endpoint can specify these extra fields.
var hostDownloadFields = map[string]map[string]string{
	"xhttpSettings": {"host": "host", "path": "string"},
	"tlsSettings": {
		"serverName": "string", "fingerprint": "fingerprint", "alpn": "alpn",
		"pinnedPeerCertSha256": "pins", "verifyPeerCertByName": "string",
	},
	"realitySettings": {
		"serverName": "string", "fingerprint": "reality-fingerprint", "publicKey": "public-key",
		"password": "public-key", "mldsa65Verify": "mldsa-verify",
	},
}

func validateHostXHTTPGroup(settings map[string]any, path string, download bool) error {
	mode, _ := settings["mode"].(string)
	if mode == "stream-one" && settings["downloadSettings"] != nil {
		return fmt.Errorf("%s.downloadSettings cannot be used in stream-one mode", path)
	}
	// Only the primary upload can inherit an omitted mode from the inbound.
	if strings.EqualFold(jsonvalue.String(settings["uplinkHTTPMethod"]), "GET") && (mode != "" || download) && mode != "packet-up" {
		return fmt.Errorf("%s.uplinkHTTPMethod GET requires packet-up mode", path)
	}
	table, hasTable := settings["sessionIDTable"].(string)
	if hasTable || settings["sessionIDLength"] != nil {
		low, high, valid := hostClientRange(settings["sessionIDLength"])
		if !valid || !xrayconfig.ValidXHTTPSessionID(table, low, high) {
			return fmt.Errorf("%s requires an ASCII sessionIDTable and positive sessionIDLength providing at least 2^31 possible IDs", path)
		}
	}
	return nil
}

func validateHostDownload(settings map[string]any, path string) error {
	if settings["address"] == nil || settings["port"] == nil || (settings["network"] == nil && settings["method"] == nil) {
		return fmt.Errorf("%s requires an address, port and XHTTP network", path)
	}
	if settings["xhttpSettings"] != nil && settings["splithttpSettings"] != nil {
		return fmt.Errorf("%s cannot specify both xhttpSettings and splithttpSettings", path)
	}
	security, _ := settings["security"].(string)
	if settings["tlsSettings"] != nil && security != "tls" || settings["realitySettings"] != nil && security != "reality" {
		return fmt.Errorf("%s security settings must match security", path)
	}
	if security == "reality" {
		reality := mapValue(settings["realitySettings"])
		if (reality["publicKey"] == nil) == (reality["password"] == nil) {
			return fmt.Errorf("%s.realitySettings requires one publicKey or password", path)
		}
	}
	return nil
}

func validHostDownloadField(kind, text string, isText bool) bool {
	if !isText {
		return false
	}
	switch kind {
	case "download-security":
		return hostClientEnum(text, "none", "tls", "reality")
	case "xhttp-network":
		return hostClientEnum(text, "xhttp", "splithttp")
	case "address":
		if strings.HasPrefix(text, "[") && strings.HasSuffix(text, "]") {
			addr, err := netip.ParseAddr(text[1 : len(text)-1])
			return err == nil && addr.Is6() && !addr.IsUnspecified()
		}
		if addr, err := netip.ParseAddr(text); err == nil {
			return !addr.IsUnspecified()
		}
		return text != "" && !strings.ContainsAny(text, " \t\r\n/\\[]?#:@")
	case "host":
		parsed, err := url.Parse("https://" + text)
		return err == nil && parsed.Host == text && parsed.User == nil
	case "pins":
		return text == "" || xrayconfig.ValidCertificatePins(text)
	case "fingerprint":
		return xrayconfig.ValidClientFingerprint(text)
	case "reality-fingerprint":
		return !strings.EqualFold(text, "unsafe") && !strings.EqualFold(text, "hellogolang") && xrayconfig.ValidClientFingerprint(text)
	case "public-key", "mldsa-verify":
		decoded, err := base64.RawURLEncoding.DecodeString(text)
		return err == nil && (kind == "public-key" && len(decoded) == 32 || kind == "mldsa-verify" && len(decoded) == 1952)
	default:
		return false
	}
}

// Xray unmarshals this group directly into net/http.HTTP2Config. Timeouts
// are numeric nanoseconds. Do not pass server fields or function callbacks.
func validateHostH2Params(value any, path string) error {
	params, ok := value.(map[string]any)
	if !ok {
		return fmt.Errorf("%s must be an object", path)
	}
	seen := map[string]bool{}
	for key, v := range params {
		name := strings.ToLower(key)
		if !validHostH2Param(name, v) || seen[name] {
			return fmt.Errorf("invalid %s.%s", path, key)
		}
		seen[name] = true
	}
	return nil
}

func validHostH2Param(name string, v any) bool {
	switch name {
	case "strictmaxconcurrentrequests":
		_, valid := v.(bool)
		return valid
	case "maxdecoderheadertablesize", "maxencoderheadertablesize", "maxreceivebufferperstream":
		return hostClientInteger(v, 0, 4<<20-1)
	case "maxreadframesize":
		return hostClientInteger(v, 0, 0) || hostClientInteger(v, 16<<10, 16<<20)
	case "maxreceivebufferperconnection":
		return hostClientInteger(v, 0, 0) || hostClientInteger(v, 64<<10, 4<<20-1)
	case "sendpingtimeout", "pingtimeout", "writebytetimeout":
		return hostClientInteger(v, 0, 1<<53-1)
	}
	return false
}

func filterHostH2Params(in map[string]any) map[string]any {
	filtered := make(map[string]any)
	for key, value := range in {
		if validHostH2Param(strings.ToLower(key), value) {
			filtered[key] = value
		}
	}
	return filtered
}

// SanitizeHostDownloadSettings selects only client fields from an inherited
// stream. A missing destination or the wrong transport cannot be dialed.
func SanitizeHostDownloadSettings(in map[string]any) map[string]any {
	if len(in) == 0 {
		return nil
	}
	stream := cloneJSONMap(in)
	if method, exists := stream["method"]; exists {
		stream["network"] = method
		delete(stream, "method")
	}
	if stream["xhttpSettings"] != nil {
		delete(stream, "splithttpSettings")
	}
	if stream["security"] != "tls" {
		delete(stream, "tlsSettings")
	}
	if stream["security"] != "reality" {
		delete(stream, "realitySettings")
	}
	if reality := mapValue(stream["realitySettings"]); reality["password"] != nil {
		reality["publicKey"] = reality["password"]
		delete(reality, "password")
	}
	result := sanitizeHostDownloadGroup("downloadSettings", stream)
	if validateHostDownload(result, "downloadSettings") != nil {
		return nil
	}
	return result
}

// These fields must follow the download receiver. They are read from inherited
// settings only and cannot be supplied in the host's manual client_settings.
var inheritedDownloadXHTTPFields = map[string]string{
	"xPaddingObfsMode": "bool", "xPaddingKey": "string", "xPaddingHeader": "string",
	"xPaddingPlacement": "string", "xPaddingMethod": "string",
	"sessionIDPlacement": "string", "sessionIDKey": "string",
	"seqPlacement": "string", "seqKey": "string",
	"uplinkDataPlacement": "string", "uplinkDataKey": "string",
}

func sanitizeHostDownloadGroup(group string, in map[string]any) map[string]any {
	result := make(map[string]any)
	if group == "xhttpSettings" {
		if extra, ok := in["extra"].(map[string]any); ok {
			for _, name := range []string{"mode", "host", "path"} {
				delete(extra, name)
				jsonvalue.CopyOptional(extra, name, in)
			}
			in = extra
		}
	}
	for key, value := range in {
		kind := hostClientSettingFields[group][key]
		if kind == "" {
			kind = hostDownloadFields[group][key]
		}
		if kind == "" && group == "xhttpSettings" {
			kind = inheritedDownloadXHTTPFields[key]
		}
		switch {
		case kind == "" || kind == "downloadSettings":
			continue
		case hostClientSettingFields[kind] != nil:
			if nested := sanitizeHostDownloadGroup(kind, mapValue(value)); len(nested) > 0 {
				result[key] = nested
			}
		case kind == "headers":
			headers := mapValue(value)
			for name, item := range headers {
				if !validHostClientHeaders(map[string]any{name: item}, kind) {
					delete(headers, name)
				}
			}
			if len(headers) > 0 {
				result[key] = headers
			}
		case kind == "h2Params":
			if filtered := filterHostH2Params(mapValue(value)); len(filtered) > 0 {
				result[key] = filtered
			}
		case validHostClientField(kind, value):
			result[key] = value
		}
	}
	return result
}
