package user

import (
	"maps"
	"strings"

	"github.com/rebeccapanel/rebecca/internal/app/jsonvalue"
	"github.com/rebeccapanel/rebecca/internal/app/xrayconfig"
)

// A host can retain overrides from a previous inbound. Validate only the
// security and transport groups this outbound actually consumes. Unknown
// keys must still reach the allowlist check.
func outboundHostSettings(outbound, settings map[string]any) map[string]any {
	stream := mapValue(outbound["streamSettings"])
	network := normalizeNetwork(jsonvalue.FirstNonEmpty(stream["method"], stream["network"]))
	group, _ := hostClientTransport(stream, network)
	security := jsonvalue.String(stream["security"]) + "Settings"
	var filtered map[string]any
	for key := range settings {
		if key == group || key == security || !strings.HasSuffix(key, "Settings") || hostClientSettingFields["client_settings"][key] == "" {
			continue
		}
		if filtered == nil {
			filtered = maps.Clone(settings)
		}
		delete(filtered, key)
	}
	if filtered != nil {
		settings = filtered
	}
	return storedHostClientSettings(settings)
}

func applyHostClientSettings(outbound map[string]any, settings map[string]any) {
	applyHostClientSettingsForDialect(outbound, settings, true)
}

func applyHostClientSettingsForDialect(outbound map[string]any, settings map[string]any, current bool) {
	stream := mapValue(outbound["streamSettings"])
	network := normalizeNetwork(jsonvalue.FirstNonEmpty(stream["method"], stream["network"]))
	group, key := hostClientTransport(stream, network)
	for name, value := range settings {
		switch name {
		case "tlsSettings", "realitySettings":
			if name == jsonvalue.String(stream["security"])+"Settings" {
				stream[name] = mergeSingBoxObjects(mapValue(stream[name]), mapValue(value))
			}
		case "sockopt":
			stream[name] = mergeSingBoxObjects(mapValue(stream[name]), mapValue(value))
		case "targetStrategy":
			outbound[name] = value
		case "remoteDNS":
			if outbound["protocol"] == "masque" {
				protocol := mapValue(outbound["settings"])
				protocol[name] = value
				outbound["settings"] = protocol
			}
		case "mux":
			applyHostMux(outbound, mapValue(value))
		case "vmessSecurity":
			if outbound["protocol"] == "vmess" && value != "" {
				xrayconfig.OutboundUserSettings(outbound)["security"] = value
			}
		case "visionUDP443":
			if v2rayOutboundUsesVision(outbound) {
				flow := "xtls-rprx-vision"
				if jsonvalue.Bool(value) {
					flow += "-udp443"
				}
				xrayconfig.OutboundUserSettings(outbound)["flow"] = flow
			}
		case group:
			transport := mapValue(stream[key])
			override := maps.Clone(mapValue(value))
			// ed is a helper for the path query, never a transport field.
			delete(override, "ed")
			if name == "xhttpSettings" {
				stream[key] = mergeHostXHTTPSettings(transport, override, current)
			} else if len(override) > 0 {
				stream[key] = mergeSingBoxObjects(transport, override)
			}
		}
	}
	if len(stream) > 0 {
		outbound["streamSettings"] = stream
	}
}

// Use the object Core will read, even if the configured network uses its alias.
func hostClientTransport(stream map[string]any, network string) (string, string) {
	switch network {
	case "tcp", "raw":
		if stream["rawSettings"] != nil || network == "raw" && stream["tcpSettings"] == nil {
			return "tcpSettings", "rawSettings"
		}
		return "tcpSettings", "tcpSettings"
	case "xhttp", "splithttp":
		if stream["xhttpSettings"] != nil || network == "xhttp" && stream["splithttpSettings"] == nil {
			return "xhttpSettings", "xhttpSettings"
		}
		return "xhttpSettings", "splithttpSettings"
	case "ws", "websocket":
		return "wsSettings", "wsSettings"
	case "mkcp", "kcp":
		return "kcpSettings", "kcpSettings"
	case "grpc", "gun":
		return "grpcSettings", "grpcSettings"
	case "httpupgrade", "masque":
		return network + "Settings", network + "Settings"
	default:
		return "", ""
	}
}

func mergeHostXHTTPSettings(transport, override map[string]any, current bool) map[string]any {
	result := maps.Clone(transport)
	if mode, ok := override["mode"]; ok {
		result["mode"] = mode
		delete(override, "mode")
	}
	if !current {
		for _, suffix := range []string{"Table", "Length"} {
			if value, ok := override["sessionID"+suffix]; ok {
				override["session"+suffix] = value
				delete(override, "sessionID"+suffix)
			}
		}
	}
	// Core keeps host, path and mode outside extra and reads all other
	// settings inside extra when present, including an explicit empty object.
	tuning := result
	extra, hasExtra := result["extra"].(map[string]any)
	if hasExtra {
		tuning = extra
	}
	if override["downloadSettings"] != nil {
		// Changing the download endpoint replaces its own transport and
		// security settings, rather than inheriting keys from another target.
		tuning = maps.Clone(tuning)
		delete(tuning, "downloadSettings")
	}
	merged := mergeSingBoxObjects(tuning, override)
	if hasExtra {
		result["extra"] = merged
		return result
	}
	return merged
}

func hostVisionUDPMux(settings map[string]any) bool {
	return jsonvalue.Int(settings["xudpMaxInnerConns"]) > 0 || jsonvalue.Int(settings["xudpConcurrency"]) > 0
}

func applyHostMux(outbound, settings map[string]any) {
	mux := mapValue(outbound["mux"])
	if !jsonvalue.Bool(mux["enabled"]) || (outbound["protocol"] != "vmess" && outbound["protocol"] != "vless") {
		return
	}
	vision := v2rayOutboundUsesVision(outbound)
	if vision && !hostVisionUDPMux(settings) {
		return
	}
	merged := mergeSingBoxObjects(mux, settings)
	// Preserve legacy zero (default 8), but map an explicit native TCP
	// zero to the old disabled sentinel until the flat outbound is built.
	if count, ok := settings["maxInnerConns"]; ok {
		merged["concurrency"] = count
		if jsonvalue.Int(count) == 0 {
			merged["concurrency"] = -1
		}
		delete(merged, "maxInnerConns")
	}
	if count, ok := settings["xudpMaxInnerConns"]; ok {
		merged["xudpConcurrency"] = count
		delete(merged, "xudpMaxInnerConns")
	}
	if vision {
		merged["concurrency"] = -1
	}
	if jsonvalue.Int(merged["concurrency"]) < 0 && jsonvalue.Int(merged["xudpConcurrency"]) <= 0 {
		delete(outbound, "mux")
		return
	}
	outbound["mux"] = merged
}
