package user

import (
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/rebeccapanel/rebecca/internal/app/jsonvalue"
	"github.com/rebeccapanel/rebecca/internal/app/xrayconfig"
)

func inheritedShortID(inbound ResolvedInbound) string {
	if sid, ok := inbound["sid"].(string); ok {
		return sid
	}
	for _, key := range []string{"sids", "shortIds"} {
		if ids := xrayconfig.RealityShortIDs(map[string]any{"shortIds": inbound[key]}); len(ids) > 0 {
			return ids[0]
		}
	}
	return jsonvalue.String(inbound["shortId"])
}

func vlessClientEncryptionConfigured(inbound ResolvedInbound) bool {
	encryption := jsonvalue.String(inbound["encryption"])
	return encryption != "" && encryption != "none"
}

// Compute URI fields and metadata together, before selecting an output format.
// The metadata is private to this host, even for multiple hosts on one inbound.
func applyHostLinkSettings(effective ResolvedInbound, host Host) {
	settings := mapValue(effective["client_settings"])
	network := normalizeNetwork(jsonvalue.String(effective["network"]))
	group, _ := hostClientTransport(nil, network)
	transport := mapValue(settings[group])
	if effective["tls"] == "reality" {
		reality := mapValue(settings["realitySettings"])
		if sid, ok := reality["shortId"].(string); ok {
			if slices.Contains(shortIDsForHost(effective), sid) {
				effective["sid"] = sid
			} else {
				delete(reality, "shortId")
			}
		}
		if path, ok := reality["spiderX"]; ok {
			effective["spx"] = path
		}

	}
	if host.RandomUserAgent {
		applyRandomHostAgent(group, transport, effective)
		if len(transport) > 0 {
			settings[group] = transport
		}
	}
	switch group {
	case "wsSettings", "httpupgradeSettings":
		if ed, ok := transport["ed"]; ok {
			effective["path"] = hostEarlyDataPath(jsonvalue.String(effective["path"]), jsonvalue.Int(ed))
		}
		copyOptional(effective, "heartbeatPeriod", transport)
	case "kcpSettings":
		copyOptional(effective, "mtu", transport)
		copyOptional(effective, "tti", transport)
	case "tcpSettings":
		if effective["header_type"] != "http" {
			return
		}
		header := mapValue(transport["header"])
		request := mapValue(header["request"])
		if paths := stringList(request["path"]); len(paths) > 0 {
			effective["path"] = paths[0]
		} else if paths := stringList(effective["paths"]); len(paths) > 1 && hostOverrideList(host.Path, "") == "" {
			request["path"] = paths
			header["request"] = request
			transport["header"] = header
			settings[group] = transport
		}
	case "xhttpSettings":
		for key, value := range transport {
			if hostClientSettingFields[group][key] == "" {
				continue
			}
			switch key {
			case "headers", "h2Params":
				effective[key] = mergeHostFieldsFold(mapValue(effective[key]), mapValue(value))
			case "xmux":
				effective[key] = mergeSingBoxObjects(mapValue(effective[key]), mapValue(value))
			case "downloadSettings":
				effective[key] = SanitizeHostDownloadSettings(mapValue(value))
			default:
				effective[key] = value
			}
		}
	case "masqueSettings":
		if inherited := mapValue(effective["xmux"]); len(inherited) > 0 {
			transport["xmux"] = mergeSingBoxObjects(inherited, mapValue(transport["xmux"]))
			settings[group] = transport
		}
	}
}

func mergeHostFieldsFold(base, override map[string]any) map[string]any {
	result := make(map[string]any, max(len(base), len(override)))
	for name, value := range base {
		if !hasHostHeader(override, name) {
			result[name] = value
		}
	}
	for name, value := range override {
		result[name] = value
	}
	return result
}

func hasHostHeader(headers map[string]any, name string) bool {
	for k := range headers {
		if strings.EqualFold(name, k) {
			return true
		}
	}
	return false
}

// Core consumes ed from the path query. Preserve other parameters, including
// repeated keys and their original escaping and order.
func hostEarlyDataPath(path string, ed int) string {
	if path == "" {
		path = "/"
	}
	base, fragment, hasFragment := strings.Cut(path, "#")
	base, query, _ := strings.Cut(base, "?")
	var parts []string
	for _, part := range strings.Split(query, "&") {
		name, _, _ := strings.Cut(part, "=")
		if key, _ := url.QueryUnescape(name); part != "" && key != "ed" {
			parts = append(parts, part)
		}
	}
	if ed > 0 {
		parts = append(parts, "ed="+strconv.Itoa(ed))
	}
	if len(parts) > 0 {
		base += "?" + strings.Join(parts, "&")
	}
	if hasFragment {
		base += "#" + fragment
	}
	return base
}

// Xray's HTTP transports expand browser presets, but have no Android or
// iOS preset. RAW/HTTP writes the configured header values literally.
func hostAgentOptions(group string, inbound ResolvedInbound) []string {
	const android = "Mozilla/5.0 (Linux; Android 10; K) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/153.0.0.0 Mobile Safari/537.36"
	const ios = "Mozilla/5.0 (iPhone; CPU iPhone OS 18_6 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.6 Mobile/15E148 Safari/604.1"
	switch group {
	case "grpcSettings":
		// grpc/dial.go only expands these three browser names.
		return []string{"chrome", "firefox", "edge"}
	case "wsSettings", "httpupgradeSettings", "masqueSettings", "xhttpSettings":
		return []string{"chrome", "firefox", "edge", "safari", android, ios}
	case "tcpSettings":
		if inbound["header_type"] == "http" {
			return []string{
				"Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/153.0.0.0 Safari/537.36",
				"Mozilla/5.0 (X11; Linux x86_64; rv:153.0) Gecko/20100101 Firefox/153.0",
				"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/153.0.0.0 Safari/537.36 Edg/153.0.0.0",
				"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/26.0 Safari/605.1.15",
				android, ios,
			}
		}
	}
	return nil
}

func applyRandomHostAgent(group string, transport map[string]any, inbound ResolvedInbound) {
	agents := hostAgentOptions(group, inbound)
	if len(agents) == 0 {
		return
	}
	pick := func() string { return agents[randomHostOptionIndex(len(agents))] }
	switch group {
	case "grpcSettings":
		if _, ok := transport["user_agent"]; !ok {
			transport["user_agent"] = pick()
		}
	case "wsSettings", "httpupgradeSettings", "masqueSettings", "xhttpSettings":
		headers := mapValue(transport["headers"])
		if hasHostHeader(headers, "User-Agent") || hasHostHeader(mapValue(inbound["headers"]), "User-Agent") {
			return
		}
		headers["User-Agent"] = pick()
		transport["headers"] = headers
	case "tcpSettings":
		header := mapValue(transport["header"])
		request := mapValue(header["request"])
		headers := mapValue(request["headers"])
		if hasHostHeader(headers, "User-Agent") {
			return
		}
		headers["User-Agent"] = []string{pick()}
		request["headers"] = headers
		header["request"] = request
		transport["header"] = header
	}
}
