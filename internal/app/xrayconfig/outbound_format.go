package xrayconfig

import (
	"encoding/json"
	"strings"

	"github.com/rebeccapanel/rebecca/internal/app/jsonvalue"
)

const defaultMuxConcurrency = 8

const (
	outboundFormatOK = iota
	outboundFormatMultipleEndpoints
	outboundFormatMuxUnsupported
)

func UsesFlatOutbounds(coreVersion string) bool {
	flat, _ := xrayVersionAtLeast(coreVersion, 26, 11, 10)
	return flat
}

func nestedOutboundKey(protocol string) string {
	switch protocol {
	case "vmess", "vless":
		return "vnext"
	case "trojan", "shadowsocks", "socks", "http":
		return "servers"
	default:
		return ""
	}
}

func OutboundServerSettings(outbound map[string]any) map[string]any {
	settings := mapValue(outbound["settings"])
	key := nestedOutboundKey(strings.ToLower(strings.TrimSpace(jsonvalue.String(outbound["protocol"]))))
	if key == "" {
		return settings
	}
	if items := listOfMaps(settings[key]); len(items) > 0 {
		return items[0]
	}
	return settings
}

func OutboundUserSettings(outbound map[string]any) map[string]any {
	server := OutboundServerSettings(outbound)
	if users := listOfMaps(server["users"]); len(users) > 0 {
		return users[0]
	}
	return server
}

func flattenOutboundSettings(protocol string, settings map[string]any) bool {
	key := nestedOutboundKey(protocol)
	if key == "" {
		return true
	}
	if _, nested := settings[key]; !nested {
		return true
	}
	if _, flat := settings["address"]; flat {
		delete(settings, key)
		return true
	}
	servers := listOfMaps(settings[key])
	if len(servers) != 1 {
		return false
	}
	users := listOfMaps(servers[0]["users"])
	if len(users) > 1 {
		return false
	}
	if len(users) == 1 {
		for field, value := range users[0] {
			settings[field] = value
		}
	}
	for field, value := range servers[0] {
		if field != "users" {
			settings[field] = value
		}
	}
	delete(settings, key)
	return true
}

func muxToMultiplex(mux map[string]any) map[string]any {
	concurrency, xudp := 0, 0
	if value, err := parseConfigInt32(mux["concurrency"]); err == nil {
		concurrency = int(value)
	}
	if value, err := parseConfigInt32(mux["xudpConcurrency"]); err == nil {
		xudp = int(value)
	}
	if concurrency == 0 {
		concurrency = defaultMuxConcurrency
	}
	multiplex := map[string]any{}
	if concurrency > 0 {
		multiplex["maxInnerConns"] = concurrency
	}
	if xudp > 0 {
		multiplex["xudpMaxInnerConns"] = xudp
	}
	if len(multiplex) == 0 {
		return nil
	}
	if concurrency < 0 {
		multiplex["maxInnerConns"] = 0
	}
	if xudp == 0 && mux["xudpConcurrency"] != nil {
		multiplex["xudpMaxInnerConns"] = 0
	}
	for _, field := range []string{"maxReuseTimes", "xudpMaxReuseTimes"} {
		if value, err := parseConfigInt32(mux[field]); err == nil && value >= 0 {
			multiplex[field] = value
		}
	}
	if udp443 := strings.TrimSpace(jsonvalue.String(mux["xudpProxyUDP443"])); udp443 != "" {
		multiplex["xudpProxyUDP443"] = udp443
	}
	return multiplex
}

func multiplexToMux(multiplex map[string]any) map[string]any {
	concurrency, xudp := 0, 0
	if value, err := parseConfigInt32(multiplex["maxInnerConns"]); err == nil {
		concurrency = int(value)
	}
	if value, err := parseConfigInt32(multiplex["xudpMaxInnerConns"]); err == nil {
		xudp = int(value)
	}
	if concurrency <= 0 && xudp <= 0 {
		return nil
	}
	if concurrency <= 0 {
		concurrency = -1
	}
	mux := map[string]any{"enabled": true, "concurrency": concurrency, "xudpConcurrency": xudp}
	for _, field := range []string{"maxReuseTimes", "xudpMaxReuseTimes"} {
		if value, err := parseConfigInt32(multiplex[field]); err == nil && value >= 0 {
			mux[field] = value
		}
	}
	if udp443 := strings.TrimSpace(jsonvalue.String(multiplex["xudpProxyUDP443"])); udp443 != "" {
		mux["xudpProxyUDP443"] = udp443
	}
	return mux
}

func adaptOutboundFormat(outbound map[string]any, flat bool) int {
	protocol := strings.ToLower(strings.TrimSpace(jsonvalue.String(outbound["protocol"])))
	settings := mapValue(outbound["settings"])
	multiplexed := protocol == "vmess" || protocol == "vless"

	if !flat {
		if multiplex, ok := settings["multiplex"]; ok && multiplexed {
			if _, exists := outbound["mux"]; !exists {
				if mux := multiplexToMux(mapValue(multiplex)); mux != nil {
					outbound["mux"] = mux
				}
			}
			delete(settings, "multiplex")
		}
		if strings.EqualFold(protocol, "freedom") {
			if firewall, ok := settings["firewall"]; ok {
				if _, exists := settings["finalRules"]; !exists {
					settings["finalRules"] = firewall
				}
				delete(settings, "firewall")
			}
		}
		return outboundFormatOK
	}

	if !flattenOutboundSettings(protocol, settings) {
		return outboundFormatMultipleEndpoints
	}
	mux := mapValue(outbound["mux"])
	delete(outbound, "mux")
	if !jsonvalue.Bool(mux["enabled"]) {
		return outboundFormatOK
	}
	if !multiplexed {
		return outboundFormatMuxUnsupported
	}
	if _, exists := settings["multiplex"]; !exists {
		if multiplex := muxToMultiplex(mux); multiplex != nil {
			settings["multiplex"] = multiplex
			outbound["settings"] = settings
		}
	}
	return outboundFormatOK
}

func AdaptOutboundsJSON(raw string, coreVersion string) string {
	var outbounds []map[string]any
	if err := json.Unmarshal([]byte(raw), &outbounds); err != nil {
		return raw
	}
	for _, outbound := range outbounds {
		adaptOutboundFormat(outbound, UsesFlatOutbounds(coreVersion))
	}
	encoded, err := json.Marshal(outbounds)
	if err != nil {
		return raw
	}
	return string(encoded)
}

func AdaptConfigOutboundsJSON(raw string, coreVersion string) string {
	payload, err := jsonMapStrict([]byte(raw))
	if err != nil {
		return raw
	}
	for _, outbound := range listOfMaps(payload["outbounds"]) {
		adaptOutboundFormat(outbound, UsesFlatOutbounds(coreVersion))
	}
	encoded, err := json.Marshal(payload)
	if err != nil {
		return raw
	}
	return string(encoded)
}

func PortableClientOutbound(outbound map[string]any) {
	protocol := strings.ToLower(strings.TrimSpace(jsonvalue.String(outbound["protocol"])))
	if nestedOutboundKey(protocol) == "" {
		return
	}
	settings := mapValue(outbound["settings"])
	security := strings.ToLower(jsonvalue.String(mapValue(outbound["streamSettings"])["security"]))
	if (protocol == "vless" || protocol == "trojan") && (security == "" || security == "none") {
		if _, nested := unencryptedPublicDestinationShapes(protocol, settings); nested {
			return
		}
	}
	if !flattenOutboundSettings(protocol, settings) {
		return
	}
	mux := mapValue(outbound["mux"])
	if (protocol == "vless" || protocol == "vmess") && jsonvalue.Bool(mux["enabled"]) {
		if _, exists := settings["multiplex"]; !exists {
			if multiplex := muxToMultiplex(mux); multiplex != nil {
				settings["multiplex"] = multiplex
			}
		}
		delete(mux, "maxReuseTimes")
		delete(mux, "xudpMaxReuseTimes")
	}
}
